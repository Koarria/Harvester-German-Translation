import copy, json, os, struct, tempfile, unittest, zipfile
from pathlib import Path
import xml.etree.ElementTree as ET
import menu_finalizer as m


def make_iso(files):
    root={}
    for key,data in files.items():
        parts=key.split('/');p=root
        for s in parts[:-1]:p=p.setdefault(s,{})
        p[parts[-1]]=data
    order=[];next_sector=20
    def allocate(name,node):
        nonlocal next_sector
        at=next_sector;size=2048 if isinstance(node,dict) else len(node)
        next_sector+=(size+2047)//2048
        index=len(order);order.append(None)
        children=[]
        if isinstance(node,dict):
            children=[allocate(k,v) for k,v in sorted(node.items())]
        e=(name,at,size,isinstance(node,dict),node,children)
        order[index]=e;return e
    top=allocate('',root)
    out=bytearray(next_sector*2048)
    def both(buf,at,v):struct.pack_into('<I',buf,at,v);struct.pack_into('>I',buf,at+4,v)
    def record(e,name):
        n=33+len(name);n+=(n%2);b=bytearray(n);b[0]=n;b[32]=len(name);b[33:33+len(name)]=name
        both(b,2,e[1]);both(b,10,e[2]);b[25]=2 if e[3] else 0;b[28]=b[31]=1;return b
    pvd=bytearray(2048);pvd[:7]=b'\x01CD001\x01';both(pvd,80,next_sector);r=record(top,b'\0');pvd[156:156+len(r)]=r;out[16*2048:17*2048]=pvd;out[17*2048:17*2048+7]=b'\xffCD001\x01'
    for name,at,size,directory,node,children in order:
        pos=at*2048
        if directory:
            for e in children:
                r=record(e,e[0].encode()+ (b'' if e[3] else b';1'));out[pos:pos+len(r)]=r;pos+=len(r)
        else:out[pos:pos+size]=node
    return bytes(out)


def xfile(blobs):
    index=bytearray();inner=bytearray()
    for name,b in blobs.items():
        r=bytearray(148);r[:4]=b'XFLE';r[4:4+len(name)]=name.encode();struct.pack_into('<IIII',r,132,len(inner)+148,len(b),0,len(b));index+=r;inner+=r+b
    return bytes(index),bytes(inner)


def fixture_menu():
    b=b'[menu]\r\nExit=Schlie\xdfen\r\nother=Thema\r\n';return b+b' '*(825-len(b))


class TestFinalizer(unittest.TestCase):
    def setUp(self):
        self.tmp=tempfile.TemporaryDirectory();self.root=Path(self.tmp.name)
        self.target=self.root/'German';self.target.mkdir();self.work=self.target/'_DELTA_VIDEO_ARBEITSVERZEICHNIS';self.work.mkdir()
        self.q=m.load_recipe();ref=os.getenv('HARVESTER_REFERENCE');menus=os.getenv('HARVESTER_MENU_ZIP')
        if ref and menus:
            self.ref=Path(ref)
            with zipfile.ZipFile(menus) as z:self.bitmap=z.read('SAVEGAME.BM');self.load=z.read('LOADGAME.BM')
            self.exe=(self.ref/'GOG_DE.exe').read_bytes()
            self.fonts={r['path']:(self.ref/(r['path'].split('/')[-1]+'.de')).read_bytes() for r in self.q['fonts']+[self.q['dialog_font'],self.q['protected_red_font']]}
        else:
            # Always exercise real transaction and ISO code in CI without game files.
            self.exe=b'synthetic exe A'
            mid=self.exe[:-1]+b'B';end=self.exe[:-1]+b'C';at=len(self.exe)-1
            self.q['gog_exe']=[{'size':len(a),'source_sha256':m.digest(a),'target_sha256':m.digest(b),'edits':[[at,a[-1:].hex(),b[-1:].hex()]]} for a,b in ((self.exe,mid),(mid,end))]
            self.fonts={}
            for i,r in enumerate(self.q['fonts']):
                b=bytearray(1108+1041*18);struct.pack_into('<II',b,0x448,1041,18);b[1108:]=bytes([i+1])*(1041*18);b=bytes(b)
                r['source_size']=len(b);r['source_sha256']=m.digest(b);glyph=bytes.fromhex(r['glyph_hex']);h=bytearray(b[:1108]);struct.pack_into('<H',h,0x42+2*223,1041);struct.pack_into('<H',h,0x242+2*223,10);struct.pack_into('<I',h,0x448,1051);z=bytes(h)+b''.join(b[1108+y*1041:1108+(y+1)*1041]+glyph[y*10:(y+1)*10] for y in range(18));r['target_size']=len(z);r['target_sha256']=m.digest(z);self.fonts[r['path']]=b
            for key in ('dialog_font','protected_red_font'):
                r=self.q[key];b=(key+' protected').encode();r['gog_size']=len(b);r['gog_sha256']=m.digest(b);self.fonts[r['path']]=b
            self.bitmap=struct.pack('<III',640,480,0)+bytes([1])*(640*480);self.load=b'protected load bitmap';r=self.q['save_bitmap'];p=12+465*640+100;z=self.bitmap[:p]+b'\x0f'+self.bitmap[p+1:];r['source_sha256']=m.digest(self.bitmap);r['target_sha256']=m.digest(z);r['edits']=[[p,'01','0f']]
        self.menu=fixture_menu();self.q['menu_sha256']=m.digest(self.menu)
        self.names=('HARVEST.EXE',)+m.ISO_PATHS+m.MENU_PATHS+('cloud_saves/USER.SAV','VideoUntertitel/LOKALE_RENDER_QA.json')
        ix,inner=xfile({self.q['save_bitmap']['path']:self.bitmap,'1:/GRAPHIC/OTHER/LOADGAME.BM':self.load,'1:/KEEP':b'protected resource'})
        self.put('HARVEST.EXE',self.exe)
        for n in m.MENU_PATHS:self.put(n,self.menu)
        self.put('cloud_saves/USER.SAV',b'protected save')
        self.put('VideoUntertitel/LOKALE_RENDER_QA.json',b'protected rendered video proof')
        for n in m.ISO_PATHS:
            fs=dict(self.fonts);fs.update({'INDEX.001':ix,'HARVEST.DAT':inner,'GRAPHIC/FST/C001.FST':b'protected film '+n.encode(),'DIALOGUE.IDX':b'protected IDX'})
            if n.endswith('/HARVEST.DAT') or n=='HARVEST.DAT':fs['MENU.INI']=self.menu
            self.put(n,make_iso(fs))
        proof=ET.Element('HarvesterDeutschInstallation',original='synthetic',ziel='synthetic',regeln_sha256='a'*64,video_untertitel_release='HARVESTER_GOG_DEUTSCH_VIDEO_V4')
        for n in self.names:ET.SubElement(proof,'Datei',pfad=n,sha256=m.file_hash(self.target/n))
        self.put(m.PROOF,ET.tostring(proof,encoding='utf-8',xml_declaration=True))
        self.expected={n:m.file_hash(self.target/n) for n in self.names+(m.PROOF,)}

    def tearDown(self):self.tmp.cleanup()
    def put(self,n,b):p=self.target/n;p.parent.mkdir(parents=True,exist_ok=True);p.write_bytes(b)
    def verify(self):
        p=self.target/m.PROOF;root=ET.parse(p).getroot()
        for n in root:self.assertEqual(m.file_hash(self.target/n.attrib['pfad']),n.attrib['sha256'])
        return m.file_hash(p)
    def run_patch(self,replace=os.replace):return m.finalize(self.target,self.work,self.q,self.expected,self.verify,lambda s:None,replace)
    def unchanged(self):self.assertEqual({n:m.file_hash(self.target/n) for n in self.expected},self.expected)
    def test_exact_exe_and_fonts(self):
        z=m.patch_exe((self.target/'HARVEST.EXE').read_bytes(),self.q);self.assertEqual(m.digest(z),self.q['gog_exe'][-1]['target_sha256'])
        for r in self.q['fonts']:
            b=self.fonts[r['path']];out=m.patch_font(b,r);self.assertEqual(m.digest(out),r['target_sha256']);self.assertEqual(len(out)-len(b),180)
        self.assertEqual(m.digest(m.patch_bitmap(self.bitmap,self.q['save_bitmap'])),self.q['save_bitmap']['target_sha256'])
    def test_success_and_protected_content(self):
        result=self.run_patch();self.assertEqual(self.verify(),result['files_sha256'][m.PROOF]);self.assertEqual(len(result['files_sha256']),10)
        self.assertEqual(m.file_hash(self.target/'cloud_saves/USER.SAV'),self.expected['cloud_saves/USER.SAV']);self.assertEqual(m.file_hash(self.target/'VideoUntertitel/LOKALE_RENDER_QA.json'),self.expected['VideoUntertitel/LOKALE_RENDER_QA.json'])
        for n in m.ISO_PATHS:
            with (self.target/n).open('rb') as f:
                es=m.scan(f);self.assertEqual(m.read_entry(f,es,'GRAPHIC/FST/C001.FST'),b'protected film '+n.encode());self.assertEqual(m.read_entry(f,es,'DIALOGUE.IDX'),b'protected IDX')
                for r in self.q['fonts']:self.assertEqual(m.digest(m.read_entry(f,es,r['path'])),r['target_sha256'])
                for r in (self.q['dialog_font'],self.q['protected_red_font']):self.assertEqual(m.digest(m.read_entry(f,es,r['path'])),r['gog_sha256'])
                r=self.q['save_bitmap'];self.assertEqual(m.digest(m.exact(f,m.locate_bitmap(f,es,r),r['size'])),r['target_sha256'])
                if 'MENU.INI' in es:self.assertIn(b'other=Oder:',m.read_entry(f,es,'MENU.INI'))
        self.assertIn(b'other=Oder:',(self.target/'cloud_saves/MENU.INI').read_bytes())
    def test_commit_rollback(self):
        for fail in (1,2,7,12,19,20):
            with self.subTest(fail=fail):
                count=0
                def replace(a,b):
                    nonlocal count
                    count+=1
                    if count==fail:raise OSError('synthetic commit failure')
                    os.replace(a,b)
                with self.assertRaises(OSError):self.run_patch(replace)
                self.unchanged();self.assertFalse((self.work/m.WORK).exists())
    def test_wrong_expected_hash(self):
        self.expected['HARVEST3.DAT']='f'*64
        with self.assertRaises(ValueError):self.run_patch()
        self.assertFalse((self.work/m.WORK).exists())
    def test_stale_transaction_refused(self):
        tx=self.work/m.WORK;tx.mkdir();(tx/'keep').write_bytes(b'protected old transaction')
        with self.assertRaises(ValueError):self.run_patch()
        self.assertEqual((tx/'keep').read_bytes(),b'protected old transaction');self.unchanged()
    def test_bad_font_refused(self):
        bad=bytearray(self.fonts[self.q['fonts'][0]['path']]);bad[-1]^=1
        with self.assertRaises(ValueError):m.patch_font(bytes(bad),self.q['fonts'][0])
    def test_bad_menu_refused(self):
        with self.assertRaises(ValueError):m.patch_menu(self.menu[:-1]+b'!',self.q)
    def test_bad_bitmap_refused(self):
        with self.assertRaises(ValueError):m.patch_bitmap(self.bitmap[:-1]+bytes([self.bitmap[-1]^1]),self.q['save_bitmap'])

if __name__=='__main__':unittest.main(verbosity=2)
