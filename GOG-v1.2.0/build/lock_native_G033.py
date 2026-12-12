from pathlib import Path
import hashlib, re, sys
root=Path(sys.argv[1])
digest=sys.argv[2]
assert re.fullmatch(r"[a-f0-9]{64}", digest) and digest != "0"*64
assert hashlib.sha256((root/"payload/Harvester_Deutsch_Patcher.exe").read_bytes()).hexdigest()==digest
for rel, prefix, quote in [("installer.py","CORE_EXE_HASH = ","'"),("tools/developer/delta_core_shadow_installer.py","CORE_SHA256 = ",'"')]:
    p=root/rel
    text=p.read_text(encoding="utf-8")
    old=prefix+quote+"0"*64+quote
    if text.count(old)!=1: raise ValueError("Native placeholder mismatch: "+rel)
    p.write_text(text.replace(old,prefix+quote+digest+quote,1),encoding="utf-8")
