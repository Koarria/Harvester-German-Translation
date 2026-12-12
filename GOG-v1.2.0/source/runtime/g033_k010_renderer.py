"""G033 internal renderer adapter for the existing runtime/render_jobs.py worker.
Not an installer. Exact historical K010 target hashes are mandatory.
"""
from pathlib import Path
import hashlib, json, os, re, subprocess, time
import xml.etree.ElementTree as ET

MANIFEST_SHA = "6228ad6bca1cd380acfd3943b37aea654b0cebdd10261570cf2998c293087dd1"
RENDERER_SHA = "8584aa2d15f0055575283b1729e8a46b7f99c21516964b21407ebee17a6d185a"
REFERENCE_MODES = ("10px", "11px")
MODES = ("11px",)
ENDINGS = {"C002A", "C002B", "C003", "C004"}
DISCS = ("HARVEST.DAT", "HARVEST3.DAT", "HARVEST4.DAT")

def hash_file(path):
    if path.is_symlink() or not path.is_file():
        raise ValueError(f"Missing/linked G033 input: {path}")
    with path.open("rb") as f:
        h = hashlib.sha256()
        for block in iter(lambda: f.read(2*1024*1024), b""):
            h.update(block)
    return h.hexdigest()

def exact(path, digest):
    if not re.fullmatch(r"[0-9a-f]{64}", digest) or hash_file(path) != digest:
        raise ValueError(f"G033 SHA-256 mismatch: {path.name}")

def records(payload):
    path = payload / "VideoManifest.xml"
    exact(path, MANIFEST_SHA)
    root = ET.parse(path).getroot()
    if (root.tag != "HarvesterVideoManifest" or root.get("ready") != "internal_rc"
            or root.get("release_ready") != "false"):
        raise ValueError("G033 internal manifest required")
    entries = [dict(e.attrib) for e in root.findall("Fst")]
    groups = {}
    locations = set()
    for r in entries:
        film, mode, cd, path = (r[x] for x in ("film_id", "mode", "cd", "path"))
        if (not re.fullmatch(r"[A-Z0-9_]+", film) or mode not in REFERENCE_MODES
                or cd not in DISCS or not re.fullmatch(r"GRAPHIC/FST/[A-Z0-9]+\.FST", path)):
            raise ValueError("Bad G033 film assignment")
        loc = (mode, cd, path)
        if loc in locations:
            raise ValueError("Duplicate G033 FST assignment")
        locations.add(loc)
        values = tuple(r[x] for x in ("source_sha256", "target_sha256", "subtitle_sha256",
                                      "mask_sha256", "plan_sha256", "audio_sha256", "frames", "cues"))
        if (film, mode) in groups and groups[film, mode] != values:
            raise ValueError("Conflicting G033 film references")
        groups[film, mode] = values
    if len(entries) != 196 or len(groups) != 132 or len({k[0] for k in groups}) != 66:
        raise ValueError("Incomplete G033 video matrix")
    if any(sum(r["mode"] == mode for r in entries) != 98 or
           sum(key[1] == mode for key in groups) != 66 for mode in REFERENCE_MODES):
        raise ValueError("Incomplete historical mode matrix")
    return entries, groups

def input_paths(payload, film, mode):
    subtitle = (payload / "subtitles" / "endings" / (film+"_DE.srt")
                if film in ENDINGS else
                payload / "subtitles" / mode / (film+"_de_"+mode+".srt"))
    return subtitle, payload / "masks" / mode / (film+".bin"), payload / "plans" / (film+".bin")

def preflight(payload):
    entries, groups = records(payload)
    exact(payload / "Harvester_K010_Renderer_G033.exe", RENDERER_SHA)
    # Full historical manifest is SHA-pinned; only active files are required at runtime.
    for (film, mode), ref in groups.items():
        if mode not in MODES:
            continue
        for path, digest in zip(input_paths(payload, film, mode), ref[2:5]):
            exact(path, digest)
    active = [r for r in entries if r["mode"] in MODES]
    if len(active) != 98 or len({r["film_id"] for r in active}) != 66:
        raise ValueError("Incomplete active installation matrix")
    return active

def render_k010_task(task):
    start = time.monotonic()
    film, src, payload, temp = task["film"], Path(task["source"]), Path(task["payload"]), Path(task["temp"])
    _, groups = records(payload)
    renderer = payload / "Harvester_K010_Renderer_G033.exe"
    exact(renderer, RENDERER_SHA)
    result = {}
    reused = True
    for mode in MODES:
        ssha, tsha, srth, mh, ph, audio, frames, cues = groups[film, mode]
        if ssha != task["source_sha256"] or int(frames) != task["frames"]:
            raise ValueError("G033 original task mismatch")
        exact(src, ssha)
        subtitle, mask, plan = input_paths(payload, film, mode)
        for path, digest in ((subtitle,srth),(mask,mh),(plan,ph)):
            exact(path,digest)
        output = temp / "output_fst" / mode / (film+".FST")
        proof = temp / "render_qa" / mode / (film+".json")
        output.parent.mkdir(parents=True,exist_ok=True)
        proof.parent.mkdir(parents=True,exist_ok=True)
        if output.is_symlink() or proof.is_symlink():
            raise ValueError("Linked G033 scratch output")
        if output.exists():
            # Never accept a cache just because a historical report exists.
            exact(output,tsha)
        else:
            reused = False
            pending = Path(str(output)+".pending")
            if pending.is_symlink():
                raise ValueError("Linked G033 renderer output")
            if pending.exists():
                if not pending.is_file():
                    raise ValueError("Invalid G033 renderer scratch file")
                if hash_file(pending) != tsha:
                    pending.unlink()
            if not pending.exists():
                subprocess.run([str(renderer),str(src),str(mask),str(plan),str(pending),
                                ssha,mh,ph,tsha,audio],check=True)
            exact(pending,tsha)
            os.replace(pending,output)
        exact(output,tsha)
        record={"source_sha256":ssha,"output_sha256":tsha,"frames":int(frames),
                "cues":int(cues),"verification":"G033_EXACT_K010_REFERENCE_SHA256",
                "subtitle_sha256":srth,"mask_sha256":mh,"plan_sha256":ph,"audio_sha256":audio}
        pending_proof=Path(str(proof)+".pending")
        if pending_proof.is_symlink() or (pending_proof.exists() and not pending_proof.is_file()):
            raise ValueError("Invalid G033 proof scratch file")
        if pending_proof.exists():
            pending_proof.unlink()
        with pending_proof.open("x",encoding="utf-8") as f:
            json.dump(record,f,sort_keys=True)
        os.replace(pending_proof,proof)
        result[mode]=record
    return {"film":film,"reports":result,"reused":reused,
            "seconds":time.monotonic()-start,"frames":task["frames"]}
