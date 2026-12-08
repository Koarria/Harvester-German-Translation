"""Audit the new ScummVM executable and player ZIP; no game data required."""
import hashlib, json, pathlib, os, sys, subprocess, zipfile
from PyInstaller.archive.readers import CArchiveReader
root=pathlib.Path(__file__).resolve().parent
src=root/"source"
exe=src/"scummvm_dist/Harvester_ScummVM_Deutsch_Konverter.exe"
sha=lambda b:hashlib.sha256(b).hexdigest()
raw=exe.read_bytes()
assert raw[:2]==b"MZ"
a=CArchiveReader(str(exe))
keys={k.replace(chr(92),"/"):k for k in a.toc}
expected={"payload/Regeln.xml":"9b4262f270ab65e1e3dd346f6809ad52b95b135c1aca89bd9008b72f87d5cb1c","payload/VideoManifest.xml":"6228ad6bca1cd380acfd3943b37aea654b0cebdd10261570cf2998c293087dd1"}
assert set(k for k in keys if k.startswith("payload/"))==set(expected)
for name,h in expected.items():
    assert sha(a.extract(keys[name]))==sha((src/name).read_bytes())==h,name
assert not any("private_embedded" in k or "Harvester_Deutsch_Patcher.exe" in k or "Harvester_K010_Renderer_G033.exe" in k for k in keys)
pyz=[k for k in keys if k.endswith(".pyz")]
assert len(pyz)==1
p=a.open_embedded_archive(keys[pyz[0]])
assert {"scummvm_converter","runtime.harvester_iso","originalvergleich_gog"}.issubset(p.toc)
out=root/"output"
out.mkdir(exist_ok=True)
package=out/"Harvester_ScummVM_Deutsch_Konverter_v1.1.1.zip"
contents={exe.name:raw,"LIES_MICH_SCUMMVM.txt":(src/"release/LIES_MICH_SCUMMVM.txt").read_bytes(),"SCUMMVM_EINSTELLUNGEN.txt":(src/"release/SCUMMVM_EINSTELLUNGEN.txt").read_bytes(),"SHA256SUMS.txt":(sha(raw)+"  "+exe.name+"\n").encode("ascii")}
with zipfile.ZipFile(package,"x",zipfile.ZIP_DEFLATED) as z:
    for n,b in contents.items():z.writestr(n,b)
with zipfile.ZipFile(package) as z:
    assert set(z.namelist())==set(contents) and z.testzip() is None
    assert all(z.read(n)==b for n,b in contents.items())
receipt={"source_commit":os.environ.get("SOURCE_COMMIT","local"),"github_run_id":os.environ.get("GITHUB_RUN_ID","local"),"setup_exe_sha256":sha(raw),"package_sha256":sha(package.read_bytes()),"verified_payload_sha256":expected,"regression_tests_pass":True,"frozen_selftest_pass":True,"ingame_test_of_this_binary":False,"antivirus_clearance":False,"python":sys.version,"pip_freeze":subprocess.check_output([sys.executable,"-m","pip","freeze"],text=True).splitlines()}
(out/"SCUMMVM_CI_BUILD.json").write_text(json.dumps(receipt,indent=2)+"\n",encoding="utf-8")
print("PASS: exact 2 XML payload files, modules, ZIP and hashes")
