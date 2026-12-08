"""Fail-closed G033 local source/resource audit; no GOG or network access."""
from pathlib import Path
import hashlib,json,sys,zipfile,xml.etree.ElementTree as ET
root=Path(sys.argv[1]).resolve()
lock=root/"build/RESOURCE_LOCKS_G033.json"
doc=json.loads(lock.read_text(encoding="utf-8"))
files=doc["files"]
real={p.relative_to(root).as_posix() for p in root.rglob("*") if p.is_file() or p.is_symlink()}
expected=set(files)|{"build/RESOURCE_LOCKS_G033.json"}
if real!=expected: raise ValueError("G033 file inventory differs: "+str(sorted(real^expected)[:10]))
for rel,ref in files.items():
    p=root/rel
    if p.is_symlink() or not p.is_file() or p.stat().st_size!=ref["bytes"] or hashlib.sha256(p.read_bytes()).hexdigest()!=ref["sha256"]:
        raise ValueError("G033 file lock mismatch: "+rel)
p=root/"resources/delta/Harvester_G033_Delta_PRIVAT.zip"
with zipfile.ZipFile(p) as z:
    names=z.namelist()
    if len(names)!=37 or len(set(names))!=37 or z.testzip() is not None:raise ValueError("Invalid G033 delta ZIP")
    rules=z.read("Regeln.xml")
    if rules!=(root/"source/payload/Regeln.xml").read_bytes():raise ValueError("Delta rules differ")
    meta=json.loads(z.read("bundle.json"))
    if meta["summary"]["iso_uses"]!=85 or meta["summary"]["distinct_variants"]!=35 or meta["summary"]["distinct_target_assets"]!=33:raise ValueError("G033 wrong delta counts")
    if set(names)!={"Regeln.xml","bundle.json"}|{v["member"] for v in meta["variants"]}:raise ValueError("G033 unexpected delta members")
    for v in meta["variants"]:
        if hashlib.sha256(z.read(v["member"])).hexdigest()!=v["packed_sha256"]:raise ValueError("G033 damaged delta")
    tree=ET.fromstring(rules)
    if any(n.get("path").upper().endswith("DIALOGUE.IDX") for n in tree.findall("Loose")):raise ValueError("Loose IDX forbidden")
if (root/"source/payload/Daten").exists() or (root/"source/payload/Harvester_Deutsch_Patcher.exe").exists() or (root/".github").exists():raise ValueError("Forbidden full assets, old core binary, or public workflows")
print("G033 internal source/resource lock PASS:",len(files),"files")
