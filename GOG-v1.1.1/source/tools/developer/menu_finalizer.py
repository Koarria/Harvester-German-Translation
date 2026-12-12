"""Final menu patch for a fresh, already verified German GOG installation.
No external runtime; use the existing Python installer. This module is a local
integration candidate. The original core, delta and film renderer are unchanged.
"""
from __future__ import annotations

from dataclasses import dataclass
import hashlib
import base64
import zlib
import json
import os
from pathlib import Path, PureWindowsPath
import shutil
import struct
import xml.etree.ElementTree as ET

SECTOR = 2048
CDS = ("HARVEST.DAT", "HARVEST3.DAT", "HARVEST4.DAT")
ISO_PATHS = CDS + tuple("VideoUntertitel/"+c for c in CDS)
MENU_PATHS = ("MENU.INI", "cloud_saves/MENU.INI")
PROOF = "Deutsch_Pruefnachweis.xml"
WORK = "Menue-Abschluss"


def require(ok, message):
    if not ok:
        raise ValueError(message)


def digest(b):
    return hashlib.sha256(b).hexdigest()


def file_hash(path, pos=0, size=None):
    with Path(path).open("rb") as f:
        f.seek(pos)
        h = hashlib.sha256()
        while size is None or size:
            b = f.read(2*1024*1024 if size is None else min(size, 2*1024*1024))
            if not b:
                require(size is None, "Datei vorzeitig beendet")
                break
            h.update(b)
            if size is not None:
                size -= len(b)
        return h.hexdigest()


def checked_file(root, name):
    # Only caller-defined relative paths, no links, junctions or hardlinks.
    raw = PureWindowsPath(name)
    require(not raw.drive and not raw.root and not any(p in ("", ".", "..") for p in raw.parts), "Unsicherer Dateipfad")
    p = root
    for part in raw.parts:
        p = p / part
        require(not p.is_symlink() and not getattr(p,"is_junction",lambda:False)(), "Verknuepfung im Spielordner")
    require(p.is_file() and p.stat().st_nlink == 1, "Datei fehlt oder ist hart verlinkt: "+name)
    return p


def check(b, n, sha):
    require(len(b)==n and digest(b)==sha, "Ressourcengroesse oder SHA-256 stimmt nicht")


def apply(b, edits):
    out = bytearray(b)
    last = 0
    for pos, old, new in edits:
        a, z = bytes.fromhex(old), bytes.fromhex(new)
        require(len(a)==len(z)>0 and last<=pos<=len(out)-len(a) and out[pos:pos+len(a)]==a, "Patchsignatur falsch")
        out[pos:pos+len(a)] = z
        last = pos+len(a)
    return bytes(out)


def patch_exe(b, recipe):
    for r in recipe["gog_exe"]:
        check(b,r["size"],r["source_sha256"])
        b=apply(b,r["edits"])
        check(b,r["size"],r["target_sha256"])
    return b


def patch_font(b, r):
    check(b,r["source_size"],r["source_sha256"])
    w,h,g=1041,18,10
    require(len(b)==1108+w*h and struct.unpack_from("<II",b,0x448)==(w,h) and struct.unpack_from("<H",b,0x42+2*223)==(0,) and struct.unpack_from("<H",b,0x242+2*223)==(0,), "Unbekanntes Schriftformat")
    glyph=bytes.fromhex(r["glyph_hex"])
    require(len(glyph)==g*h,"Ungueltige Glyphe")
    header=bytearray(b[:1108])
    struct.pack_into("<H",header,0x42+2*223,w)
    struct.pack_into("<H",header,0x242+2*223,g)
    struct.pack_into("<I",header,0x448,w+g)
    out=bytes(header)+b"".join(b[1108+y*w:1108+(y+1)*w]+glyph[y*g:(y+1)*g] for y in range(h))
    check(out,r["target_size"],r["target_sha256"])
    return out


def patch_menu(b, recipe):
    check(b,825,recipe["menu_sha256"])
    old,new=b"other=Thema\r\n",b"other=Oder:\r\n"
    require(b.count(old)==1 and b.count(new)==0 and b.count(b"Exit=Schlie\xdfen\r\n")==1,"Unbekannte MENU.INI")
    return b.replace(old,new,1)


def exact(f,pos,size):
    require(pos>=0 and 0<=size<=4*1024*1024,"Ungueltiger Lesebereich")
    f.seek(pos)
    b=f.read(size)
    require(len(b)==size,"Unvollstaendige ISO-Ressource")
    return b


def both32(b,pos):
    a=struct.unpack_from("<I",b,pos)[0]
    require(a==struct.unpack_from(">I",b,pos+4)[0],"ISO-Byte-Reihenfolge widerspruechlich")
    return a


def write_both(f,pos,value):
    f.seek(pos)
    f.write(struct.pack("<I",value)+struct.pack(">I",value))


@dataclass(frozen=True)
class Extent:
    record: int
    pos: int
    size: int
    directory: bool


def scan(f):
    length=f.seek(0,os.SEEK_END)
    pvd=exact(f,16*SECTOR,SECTOR)
    require(pvd[:7]==b"\x01CD001\x01" and both32(pvd,80)*SECTOR==length,"Unbekanntes ISO9660-Abbild")
    seen=set();entries={}
    def descend(pos,size,prefix,depth):
        require(depth<16 and size>0 and 0<=pos<=length-size and (pos,size) not in seen,"Ungueltiges ISO-Verzeichnis")
        seen.add((pos,size));c=0
        while c<size:
            n=exact(f,pos+c,1)[0]
            if n==0:
                c=(c//SECTOR+1)*SECTOR;continue
            require(n>=34 and c+n<=size and c%SECTOR+n<=SECTOR,"Ungueltiger ISO-Verzeichniseintrag")
            at=pos+c;r=exact(f,at,n);c+=n
            require(0<r[32]<=len(r)-33 and not r[25]&128,"Ungueltiger ISO-Eintrag")
            raw=r[33:33+r[32]]
            if raw in (b"\x00",b"\x01"):
                continue
            require(all(32<=x<127 for x in raw),"Ungueltiger ISO-Dateiname")
            name=raw.decode("ascii").split(";",1)[0].rstrip(".").upper()
            require(name not in ("",".","..") and not any(x in name for x in "/\\"),"Unsicherer ISO-Dateiname")
            k=prefix+name;off=both32(r,2)*SECTOR;sz=both32(r,10);directory=bool(r[25]&2)
            require(k not in entries and 0<=off<=length-sz,"Doppelter/ungueltiger ISO-Eintrag")
            entries[k]=Extent(at,off,sz,directory)
            if directory:descend(off,sz,k+"/",depth+1)
    descend(both32(pvd,158)*SECTOR,both32(pvd,166),"",0)
    return entries


def read_entry(f,es,k):
    e=es[k];require(not e.directory,"Ungueltige ISO-Ressource")
    return exact(f,e.pos,e.size)


def locate_bitmap(f,es,r):
    idx=read_entry(f,es,"INDEX.001");inner=es["HARVEST.DAT"]
    require(not inner.directory and len(idx)>0 and len(idx)%148==0,"Unbekannter XFILE-Index")
    for k,e in es.items():
        if k!="HARVEST.DAT" and e.size:
            require(inner.pos+inner.size<=e.pos or e.pos+e.size<=inner.pos,"Ueberlappender XFILE-Container")
    cursor=0;found=None
    for i in range(0,len(idx),148):
        rec=idx[i:i+148];off,size,flags,declared=struct.unpack_from("<IIII",rec,132)
        require(rec[:4]==b"XFLE" and off==cursor+148 and off+size<=inner.size and exact(f,inner.pos+cursor,148)==rec,"XFILE-Index oder Header falsch")
        name=rec[4:132].split(b"\0",1)[0].decode("cp1252",errors="replace").replace("\\","/").upper()
        if name==r["path"]:
            require(found is None and size==r["size"] and flags==0 and declared==size,"Unbekannte Speicherbitmap")
            found=inner.pos+off
        cursor=off+size
    require(cursor==inner.size and found is not None,"XFILE unvollstaendig")
    return found


def patch_bitmap(b,r):
    check(b,r["size"],r["source_sha256"])
    require(struct.unpack_from("<III",b)==(640,480,0),"Unbekanntes Bitmap-Format")
    for pos,old,new in r["edits"]:
        a,z=bytes.fromhex(old),bytes.fromhex(new)
        require(len(a)==len(z)>0,"Bitmap-Patchgrenze")
        for i,(x,y) in enumerate(zip(a,z)):
            row,col=divmod(pos+i-12,640)
            require(460<=row<476 and 5<=col<315 and x in (1,15) and y in (1,15),"Unzulaessige Pixelaenderung")
    out=apply(b,r["edits"]);check(out,r["size"],r["target_sha256"]);return out


def patch_iso(src,dest,recipe,expected):
    """Prepare a new ISO; compare every non-target extent and all other native bytes."""
    require(file_hash(src)==expected and not dest.exists(),"ISO-Quelle falsch oder Ziel vorhanden")
    with src.open("rb") as a:
        before=scan(a)
        changes={r["path"]:patch_font(read_entry(a,before,r["path"]),r) for r in recipe["fonts"]}
        for name in ("dialog_font","protected_red_font"):
            r=recipe[name];check(read_entry(a,before,r["path"]),r["gog_size"],r["gog_sha256"])
        if src.name=="HARVEST.DAT":
            changes["MENU.INI"]=patch_menu(read_entry(a,before,"MENU.INI"),recipe)
        r=recipe["save_bitmap"];pos=locate_bitmap(a,before,r);bitmap=patch_bitmap(exact(a,pos,r["size"]),r)
        with dest.open("xb") as out:
            a.seek(0);shutil.copyfileobj(a,out,2*1024*1024)
        require(file_hash(dest)==expected,"ISO-Kopie stimmt nicht")
        with dest.open("r+b") as f:
            f.seek(pos);f.write(bitmap)
            end=f.seek(0,os.SEEK_END)
            for k,b in changes.items():
                e=before[k]
                require(end%SECTOR==0,"ISO nicht sektorausrichtet")
                f.seek(end);f.write(b);f.write(bytes((-len(b))%SECTOR))
                write_both(f,e.record+2,end//SECTOR);write_both(f,e.record+10,len(b));end+=len(b)+(-len(b))%SECTOR
            write_both(f,16*SECTOR+80,end//SECTOR);f.flush();os.fsync(f.fileno())
            after=scan(f)
            require(set(after)==set(before),"ISO-Inventar geaendert")
            for k,e in before.items():
                ne=after[k]
                if k in changes:
                    require(ne.record==e.record and not ne.directory and read_entry(f,after,k)==changes[k],"ISO-Ziel falsch")
                else:
                    require(ne==e,"Unbeteiligter ISO-Eintrag geaendert")
                    if e.directory:continue
                    if k=="HARVEST.DAT":
                        left=pos-e.pos;right=left+len(bitmap)
                        require(0<=left<=right<=e.size and file_hash(src,e.pos,left)==file_hash(dest,e.pos,left) and file_hash(src,e.pos+right,e.size-right)==file_hash(dest,e.pos+right,e.size-right),"Unbeteiligte XFILE-Daten geaendert")
                        require(locate_bitmap(f,after,r)==pos and exact(f,pos,len(bitmap))==bitmap,"Speicherbitmap-Ziel falsch")
                    else:
                        require(file_hash(src,e.pos,e.size)==file_hash(dest,ne.pos,ne.size),"Unbeteiligte ISO-Datei geaendert")
    require(file_hash(src)==expected,"ISO-Quelle geaendert")
    return file_hash(dest)


def write_new(path,b):
    with path.open("xb") as f:
        f.write(b);f.flush();os.fsync(f.fileno())


def finalize(target,work,recipe,expected,verify_proof,log=print,commit_replace=os.replace):
    """Prepare all replacements in an installer-owned fresh work directory.

    Call ONLY after the old native core and video phase passed, with the old
    incomplete-install marker still present. A caller must reject a stale
    WORK folder before resume. Normal exceptions roll back; a hard process
    termination is fail-closed and needs a fresh target/review of backups.
    """
    target=Path(target);work=Path(work)
    require(target.is_dir() and not target.is_symlink() and work.is_dir() and not work.is_symlink() and work.parent==target,"Unsicherer Installationsordner")
    tx=work/WORK
    require(not tx.exists() and not tx.is_symlink(),"Unvollstaendiger Menue-Abschluss; nichts ueberschrieben")
    names=("HARVEST.EXE",)+ISO_PATHS+MENU_PATHS
    paths={n:checked_file(target,n) for n in names+(PROOF,)}
    proof_hash=verify_proof();require(proof_hash==expected[PROOF]==file_hash(paths[PROOF]),"Pruefnachweis stimmt nicht")
    root=ET.parse(paths[PROOF]).getroot()
    require(root.tag=="HarvesterDeutschInstallation","Unbekannter Pruefnachweis")
    entries={}
    for node in root:
        n=PureWindowsPath(node.attrib["pfad"]).as_posix().casefold()
        require(n not in entries,"Doppelter Pruefnachweis")
        entries[n]=node
    old={n:file_hash(paths[n]) for n in names}
    for n,h in old.items():
        require(entries[n.casefold()].attrib["sha256"]==h and (n not in expected or expected[n]==h),"Vorheriger Dateinachweis falsch: "+n)
    require(paths["MENU.INI"].read_bytes()==paths["cloud_saves/MENU.INI"].read_bytes(),"Menue-Dateien unterscheiden sich")
    require(shutil.disk_usage(target).free>=sum(paths[n].stat().st_size for n in ISO_PATHS)+16*1024*1024,"Zu wenig Speicher fuer sicheren Menue-Abschluss")
    tx.mkdir();prepared={};backup={};new={};committed=[];moved=[]
    try:
        for i,n in enumerate(names):
            p=tx/(f"{i:02d}.new");prepared[n]=p;backup[n]=tx/(f"{i:02d}.old")
            if n in ISO_PATHS:
                new[n]=patch_iso(paths[n],p,recipe,old[n]);log("Menue-Ressourcen geprueft: "+n)
            else:
                b=paths[n].read_bytes();require(digest(b)==old[n],"Quelldatei geaendert")
                b=patch_exe(b,recipe) if n=="HARVEST.EXE" else patch_menu(b,recipe)
                write_new(p,b);new[n]=file_hash(p)
        for n,h in new.items():entries[n.casefold()].set("sha256",h)
        prepared[PROOF]=tx/"proof.new";backup[PROOF]=tx/"proof.old";old[PROOF]=proof_hash
        write_new(prepared[PROOF],ET.tostring(root,encoding="utf-8",xml_declaration=True));new[PROOF]=file_hash(prepared[PROOF])
        # Do not commit any files until every prepared output has been verified.
        for n in names+(PROOF,):require(file_hash(paths[n])==old[n] and file_hash(prepared[n])==new[n],"Datei vor Uebernahme geaendert")
        write_new(tx/"Transaktion.json",json.dumps({"schema":"harvester-menu-transaction-v1","before":old,"after":new},indent=2).encode())
        for n in names+(PROOF,):
            commit_replace(paths[n],backup[n]);moved.append(n)
            commit_replace(prepared[n],paths[n]);committed.append(n)
        for n,h in new.items():require(file_hash(paths[n])==h,"Endpruefung fehlgeschlagen: "+n)
        require(verify_proof()==new[PROOF],"Finaler Pruefnachweis stimmt nicht")
    except BaseException:
        # Only restore installer-owned files of this exact transaction.
        # If rollback itself fails, keep all backups and the incomplete marker.
        try:
            for n in reversed(moved):
                require(file_hash(backup[n])==old[n],"Sicherung stimmt nicht")
                if paths[n].exists():require(n in committed and file_hash(paths[n])==new[n],"Fremde Datei im Ziel; Sicherung bleibt erhalten")
                os.replace(backup[n],paths[n]);require(file_hash(paths[n])==old[n],"Rueckbau fehlgeschlagen")
            shutil.rmtree(tx)
        except BaseException as rollback_error:
            raise RuntimeError("Menue-Abschluss fehlgeschlagen; Sicherungen erhalten: "+str(tx)) from rollback_error
        raise
    # The outer installer must retain the incomplete marker until it finishes.
    # Keep the transaction backups in its own work directory for now; remove
    # with the ordinary workdir cleanup only after completing the installation.
    return {"schema":"harvester-menu-patch-v1","files_sha256":new,"previous_sha256":old,"protected_video_resources_unchanged":True}


def load_recipe():
    from menu_recipe import PACKED
    b=zlib.decompress(base64.b64decode(PACKED,validate=True))
    require(digest(b)=="25976df0b42a0fa6ebe87f86ea37243c87a36b072351bd1f3c877d39d82da23b","Menue-Patchmanifest falsch")
    return json.loads(b)
