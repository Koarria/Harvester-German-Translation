"""Differential/safety tests for the native candidate. Only synthetic media.
The fixture test executable is NOT shipped. The production EXE uses embedded locked XML.
"""
import contextlib
import hashlib
import json
import pathlib
import struct
import subprocess
import sys
import tempfile
import xml.etree.ElementTree as ET
from unittest import mock

ROOT = pathlib.Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / "ScummVM-v1.1.1/source/tools/developer"))
import scummvm_converter as ref
from runtime.harvester_iso import scan_iso

DRIVER = pathlib.Path(sys.argv[1]).resolve()
S = 2048
NAMES = ref.DISC_IMAGES
MODES = ref.MODES
RELEASE = "HARVESTER_GOG_DEUTSCH_VIDEO_V1"
ORIG_RULES = "9b4262f270ab65e1e3dd346f6809ad52b95b135c1aca89bd9008b72f87d5cb1c"
COUNT = 0

def h(b):
    return hashlib.sha256(b).hexdigest()

def bh32(n):
    return struct.pack("<I", n) + struct.pack(">I", n)

def rec(name, pos, size, isdir):
    if isinstance(name, str):
        name = (name if isdir else name + ";1").encode("ascii")
    n = 33 + len(name) + (len(name) % 2 == 0)
    b = bytearray(n)
    b[0] = n
    b[2:10] = bh32(pos)
    b[10:18] = bh32(size)
    b[25] = 2 if isdir else 0
    b[28:32] = b"\1\0\0\1"
    b[32] = len(name)
    b[33:33+len(name)] = name
    return bytes(b)

def pack(records):
    out = bytearray()
    for r in records:
        if len(out) % S + len(r) > S:
            out.extend(bytes((-len(out)) % S))
        out.extend(r)
    out.extend(bytes((-len(out)) % S))
    return bytes(out)

def build_iso(path, data):
    """Minimal real ISO9660 PVD and directory records, including nested extents."""
    dirs = {""}
    for key, value in data.items():
        p = pathlib.PurePosixPath(key)
        if value is None:
            dirs.add(key)
        dirs.update(str(parent) for parent in p.parents if str(parent) != ".")
    files = {k:v for k,v in data.items() if v is not None}
    def parent(name):
        return name.rpartition("/")[0]
    def children(d):
        return sorted([k for k in dirs if k and parent(k)==d] +
                      [k for k in files if parent(k)==d])
    def records(d, places):
        own = places[d]
        par = places[parent(d)]
        return [rec(b"\0",*own,True),rec(b"\1",*par,True)] + [
            rec(k.rsplit("/",1)[-1],*places[k],k in dirs) for k in children(d)]
    all_names = dirs | set(files)
    provisional = {k:(0,0) for k in all_names}
    places = {}
    lba = 20
    for d in sorted(dirs):
        size = len(pack(records(d, provisional)))
        places[d] = (lba,size)
        lba += size//S
    for k,b in sorted(files.items()):
        places[k] = (lba,len(b))
        lba += (len(b)+S-1)//S
    out = bytearray(lba*S)
    pvd = memoryview(out)[16*S:17*S]
    pvd[:7] = b"\x01CD001\x01"
    pvd[80:88] = bh32(lba)
    pvd[120:124] = b"\1\0\0\1"
    pvd[124:128] = b"\1\0\0\1"
    pvd[128:132] = b"\0\x08\x08\0"
    root = rec(b"\0",*places[""],True)
    pvd[156:156+len(root)] = root
    del pvd
    out[17*S:17*S+7] = b"\xffCD001\x01"
    for d in sorted(dirs):
        pos,size = places[d]
        r = pack(records(d, places))
        assert len(r)==size
        out[pos*S:pos*S+size] = r
    for k,b in files.items():
        pos,size = places[k]
        out[pos*S:pos*S+size] = b
    path.parent.mkdir(parents=True,exist_ok=True)
    path.write_bytes(out)
    parsed=scan_iso(path)
    assert set(parsed)==all_names-{""}
    assert sum(not e.is_dir for e in parsed.values())==len(files)

def xml_bytes(root):
    return ET.tostring(root, encoding="utf-8", xml_declaration=True)

def write_json(path, obj):
    path.write_text(json.dumps(obj, ensure_ascii=False),encoding="utf-8")

def snapshot(p):
    return {str(x.relative_to(p)).replace("\\","/"): None if x.is_dir() else h(x.read_bytes())
            for x in p.rglob("*")}

def compare_outputs(a,b):
    sa,sb=snapshot(a),snapshot(b)
    assert set(sa)==set(sb), (set(sa)^set(sb))
    for k,v in sa.items():
        if k=="ScummVM_Deutsch_Pruefbericht.json":
            assert json.loads((a/k).read_text(encoding="utf-8"))==json.loads((b/k).read_text(encoding="utf-8")), k
        elif k=="SCUMMVM_DEUTSCH_HINWEISE.txt":
            assert (a/k).read_text(encoding="utf-8")== (b/k).read_text(encoding="utf-8"),k
        else:
            assert v==sb[k], k

@contextlib.contextmanager
def mutate(path, new):
    old=path.read_bytes()
    try:
        path.write_bytes(new)
        yield
    finally:
        path.write_bytes(old)

def passed(label):
    global COUNT
    COUNT+=1
    print("PASS",label,flush=True)

class Fixture:
    def __init__(self, base):
        self.base=base
        self.english=base/"Relocated English GOG"
        self.german=base/"Relocated Harvester GOG Deutsch"
        self.out=base/"Native output"
        self.pyout=base/"Reference output"
        self.payload=base/"reference-root"/"payload"
        for p in (self.english,self.german,self.out,self.pyout,self.payload):
            p.mkdir(parents=True)
        self.exe=b"synthetic-detection-exe"*300
        (self.english/"HARVEST.EXE").write_bytes(self.exe)
        native=b"synthetic translated bitmap"
        xname=b"GRAPHIC/FOO.BM"
        xheader=b"XFLE"+xname.ljust(128,b"\0")+struct.pack("<IIII",148,len(native),0,len(native))
        assert len(xheader)==148
        self.disc_films=(range(0,33),range(33,66),range(0,32))
        self.basefiles=[]
        self.rules=ET.Element("HarvesterPatch")
        self.manifest=ET.Element("HarvesterVideoManifest",ready="internal_rc",release_ready="false")
        self.qa={"release":RELEASE,"films":66,"variant_render_jobs":132,"iso_fst_positions":196,"qa":[]}
        self.rendered={}
        self.original={}
        for i in range(66):
            f="F%03d"%i
            self.original[f]=("original-"+f).encode()
            for mode in MODES[1:]:
                v=("locally-rendered-"+mode+"-"+f).encode()
                self.rendered[(mode,f)]=v
                self.qa["qa"].append(dict(film=f,mode=mode,source_sha256=h(self.original[f]),rendered_sha256=h(v)))
        self.counts=[]
        for i,name in enumerate(NAMES):
            ix,dat=ref.SCUMMVM_ARCHIVE_PAIRS[i]
            rsp=("Deutscher Dialog %d"%i).encode("utf-8")
            blobs={ix:xheader if i==0 else b"index",dat:xheader+native if i==0 else b"archive","DIALOG.RSP":rsp}
            if i==0:
                blobs.update({"FOLDER%02d"%j:None for j in range(22)})
                blobs["EMPTY.BIN"]=b""
            self.basefiles.append(blobs)
            count=sum(v is not None for v in blobs.values())+len(self.disc_films[i])
            self.counts.append(count)
            rule=ET.SubElement(self.rules,"Image",name=name,count=str(count))
            ET.SubElement(rule,"Replace",path="DIALOG.RSP",asset=h(rsp)+".bin")
            if i==0: ET.SubElement(rule,"Bitmap",path="GRAPHIC/FOO.BM",asset=h(native)+".bin")
            for mode in MODES:
                data=blobs.copy()
                for j in self.disc_films[i]:
                    film="F%03d"%j
                    key="GRAPHIC/FST/"+film+".FST"
                    data[key]=self.original[film] if mode=="ohne" else self.rendered[(mode,film)]
                    if mode!="ohne":
                        ET.SubElement(self.manifest,"Fst",mode=mode,cd=name,path=key,film_id=film,
                            source_sha256=h(self.original[film]),target_sha256=h(data[key]))
                build_iso(self.iso(mode,i),data)
        assert len(self.manifest)==196 and len(self.qa["qa"])==132
        self.rules_path=self.payload/"Regeln.xml"; self.rules_path.write_bytes(xml_bytes(self.rules))
        self.manifest_path=self.payload/"VideoManifest.xml"; self.manifest_path.write_bytes(xml_bytes(self.manifest))
        self.config=base/"config.json"
        self.conf=dict(exe_size=len(self.exe),exe_sha=h(self.exe),exe_md5=hashlib.md5(self.exe[:5000]).hexdigest(),
                       counts=self.counts,rules_sha=h(self.rules_path.read_bytes()),manifest_sha=h(self.manifest_path.read_bytes()),
                       rules=str(self.rules_path),manifest=str(self.manifest_path))
        write_json(self.config,self.conf)
        self.qa_path=self.german/"VideoUntertitel/LOKALE_RENDER_QA.json"
        write_json(self.qa_path,self.qa)
        self.archive=self.german/"VideoUntertitel/ALTER_FIX2_STARTER.txt"
        self.archive.write_bytes(b"synthetic archived starter")
        self.proof_path=self.german/"Deutsch_Pruefnachweis.xml"
        self.proof=ET.Element("HarvesterDeutschInstallation", regeln_sha256=self.conf["rules_sha"],
                              video_untertitel_release=RELEASE,original="old English path",ziel="old German path")
        for mode in MODES[1:]:
            for i,name in enumerate(NAMES): self.add_proof(self.iso(mode,i))
        self.add_proof(self.qa_path)
        self.add_proof(self.archive); self.add_proof(self.archive)
        self.proof_path.write_bytes(xml_bytes(self.proof))
    def iso(self,mode,i):
        return self.german/NAMES[i] if mode=="ohne" else self.german/"VideoUntertitel"/mode/NAMES[i]
    def add_proof(self,p):
        ET.SubElement(self.proof,"Datei",pfad=p.relative_to(self.german).as_posix(),sha256=h(p.read_bytes()))
    def candidate(self,mode,copy=True,expected=True,label="",parent=None,english=None,german=None,config=None):
        output=parent or self.out
        old=snapshot(output)
        result=subprocess.run([str(DRIVER),str(config or self.config),str(english or self.english),str(german or self.german),
                               str(output),mode,"copy" if copy else "dry"],capture_output=True,encoding="utf-8",errors="replace")
        if expected:
            assert result.returncode==0,(label,result.returncode,result.stdout,result.stderr)
            if not copy: assert snapshot(output)==old,label
            return json.loads(result.stdout)
        assert result.returncode!=0,(label,result.stdout)
        assert snapshot(output)==old,("unexpected output changes",label)
        print("  rejected:",label,"|",result.stderr.strip(),flush=True)
        passed(label)
    def reference(self,mode,copy):
        p=ET.fromstring(self.proof_path.read_bytes()); p.set("regeln_sha256",ORIG_RULES)
        with mutate(self.proof_path,xml_bytes(p)), contextlib.ExitStack() as stack:
            for name,val in dict(ROOT=self.payload.parent,ORIGINAL_EXE_SIZE=len(self.exe),ORIGINAL_EXE_SHA=h(self.exe),
                                 SCUMMVM_EXE_MD5_5000=hashlib.md5(self.exe[:5000]).hexdigest(),ISO_FILE_COUNTS=tuple(self.counts),
                                 VIDEO_MANIFEST_SHA256=self.conf["manifest_sha"],read_rules=lambda:self.rules).items():
                stack.enter_context(mock.patch.object(ref,name,val))
            return ref.convert(self.english,self.german,self.pyout,mode,copy)
    def bad_proof(self,label,edit):
        p=ET.fromstring(self.proof_path.read_bytes()); edit(p)
        with mutate(self.proof_path,xml_bytes(p)): self.candidate("11px",expected=False,label=label)
    def update_proof(self,p,path):
        rel=path.relative_to(self.german).as_posix()
        for row in p:
            if row.get("pfad")==rel: row.set("sha256",h(path.read_bytes()))

def main():
    with tempfile.TemporaryDirectory(prefix="harvester-csharp-qa-") as tmp:
        f=Fixture(pathlib.Path(tmp))
        baseline_en=snapshot(f.english); baseline_de=snapshot(f.german)
        for mode in MODES:
            dry=f.candidate(mode,copy=False,label="preflight "+mode)
            assert dry==f.reference(mode,False)
            passed("read-only preflight parity "+mode)
            expected=f.reference(mode,True)
            actual=f.candidate(mode,label="conversion "+mode)
            assert actual==expected
            compare_outputs(f.pyout/(ref.TARGET_PREFIX+" "+mode),f.out/(ref.TARGET_PREFIX+" "+mode))
            passed("byte-identical game data and semantic report "+mode)
        assert snapshot(f.english)==baseline_en and snapshot(f.german)==baseline_de
        passed("all source files unchanged, relocated installations, 22 directories and empty file")
        f.candidate("11px",expected=False,label="existing destination preserved")
        # Remove ONLY test outputs created by this synthetic fixture.
        import shutil
        for path in f.out.iterdir(): shutil.rmtree(path)
        f.candidate("12px",expected=False,label="unknown mode")
        bad=f.german/"inside"; bad.mkdir()
        f.candidate("ohne",expected=False,label="nested output",parent=bad)
        bad.rmdir()
        with mutate(f.english/"HARVEST.EXE",b"x"*len(f.exe)):
            f.candidate("ohne",expected=False,label="wrong original EXE SHA")
        c=f.conf.copy(); c["exe_md5"]="0"*32
        alt=f.base/"alt.json"; write_json(alt,c)
        f.candidate("ohne",expected=False,label="wrong detection MD5",config=alt)
        c=f.conf.copy(); c["counts"]=[1,2,3]; write_json(alt,c)
        f.candidate("ohne",expected=False,label="wrong file count",config=alt)
        c=f.conf.copy(); c["manifest_sha"]="0"*64; write_json(alt,c)
        f.candidate("ohne",expected=False,label="wrong embedded manifest SHA",config=alt)
        c=f.conf.copy(); c["rules_sha"]="0"*64; write_json(alt,c)
        f.candidate("ohne",expected=False,label="wrong embedded rules SHA",config=alt)
        iso=f.iso("ohne",0)
        raw=iso.read_bytes()
        with mutate(iso,raw[:-1]): f.candidate("ohne",expected=False,label="truncated ISO")
        data=bytearray(raw); data[16*S+84]^=1
        with mutate(iso,data): f.candidate("ohne",expected=False,label="mismatched both-endian ISO volume")
        entries=scan_iso(iso)
        for key,label in (("DIALOG.RSP","wrong translated loose resource"),("HARVEST.DAT","mismatched native index/header")):
            data=bytearray(raw); data[entries[key].offset]^=1
            with mutate(iso,data): f.candidate("ohne",expected=False,label=label)
        data=bytearray(raw); data[entries["HARVEST.DAT"].offset+148]^=1
        with mutate(iso,data): f.candidate("ohne",expected=False,label="wrong translated native bitmap")
        # Modify a known directory name record without changing counts.
        for value,label in ((b"../X", "unsafe ISO name"),(b"CON.", "Windows reserved ISO name")):
            data=bytearray(raw)
            at=entries["FOLDER00"].record
            n=data[at+32]
            data[at+33:at+33+n]=value.ljust(n,b"X" if value==b"../X" else b".")
            with mutate(iso,data): f.candidate("ohne",expected=False,label=label)
        data=bytearray(raw); at=entries["FOLDER00"].record
        data[at+2:at+10]=data[16*S+158:16*S+166]
        data[at+10:at+18]=data[16*S+166:16*S+174]
        with mutate(iso,data): f.candidate("ohne",expected=False,label="recursive ISO directory")
        iso2=f.iso("ohne",1); raw2=iso2.read_bytes(); e=scan_iso(iso2)["SOUND.DAT"]
        data=bytearray(raw2); at=e.record
        data[at+33:at+42]=b"OTHER.DAT"
        with mutate(iso2,data): f.candidate("ohne",expected=False,label="incomplete archive pair at unchanged count")
        # These proofs must be rejected even when other data remains unchanged.
        f.bad_proof("missing source path metadata",lambda p:p.attrib.pop("original"))
        f.bad_proof("missing selected ISO proof",lambda p:p.remove(next(x for x in p if x.get("pfad")=="VideoUntertitel/11px/HARVEST.DAT")))
        f.bad_proof("unrelated duplicate proof row",lambda p:p.append(ET.fromstring(ET.tostring(p[0]))))
        f.bad_proof("third archived launcher row",lambda p:p.append(ET.fromstring(ET.tostring(p[-1]))))
        f.bad_proof("conflicting archived launcher hashes",lambda p:p[-1].set("sha256","0"*64))
        f.bad_proof("unsafe proof path",lambda p:p[0].set("pfad","../escape"))
        with mutate(f.archive,b"tampered archived launcher"):
            f.candidate("11px",expected=False,label="archived launcher bytes changed")
        with mutate(f.qa_path,b"{}"):
            f.candidate("11px",expected=False,label="render QA changed without proof")
        video_iso=f.iso("11px",1); rawv=video_iso.read_bytes(); v=scan_iso(video_iso)["GRAPHIC/FST/F033.FST"]
        changed=bytearray(rawv); changed[v.offset]^=1
        with mutate(video_iso,changed):
            f.candidate("11px",expected=False,label="selected video ISO changed without proof")
            # Deliberately reattest the modified video in BOTH the QA and install proof.
            # The pinned production manifest must still prevent acceptance.
            q=json.loads(f.qa_path.read_text(encoding="utf-8"))
            row=next(x for x in q["qa"] if x["film"]=="F033" and x["mode"]=="11px")
            row["rendered_sha256"]=h(changed[v.offset:v.offset+v.size])
            with mutate(f.qa_path,json.dumps(q).encode()):
                p=ET.fromstring(f.proof_path.read_bytes())
                f.update_proof(p,f.qa_path); f.update_proof(p,video_iso)
                with mutate(f.proof_path,xml_bytes(p)):
                    f.candidate("11px",expected=False,label="locally reattested video rejected by pinned target hash")
        # Missing or duplicate QA records with the proof recomputed.
        for label,edit in (("missing QA record",lambda q:q["qa"].pop()),
                           ("duplicate QA film/mode",lambda q:q["qa"].__setitem__(1,q["qa"][0]))):
            q=json.loads(f.qa_path.read_text(encoding="utf-8")); edit(q)
            with mutate(f.qa_path,json.dumps(q).encode()):
                p=ET.fromstring(f.proof_path.read_bytes()); f.update_proof(p,f.qa_path)
                with mutate(f.proof_path,xml_bytes(p)):
                    f.candidate("11px",expected=False,label=label)
        assert snapshot(f.english)==baseline_en and snapshot(f.german)==baseline_de
        assert list(f.out.iterdir())==[]
        passed("negative tests left no output and preserved sources")
    print("NATIVE CANDIDATE TESTS PASS:",COUNT,flush=True)

if __name__=="__main__":
    main()
