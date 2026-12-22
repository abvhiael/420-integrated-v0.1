"""Create minimal deterministic DOOBr container context, no repository secrets."""
import os
import pathlib
import shutil
import sys
import hashlib

def stage(destination,wheels,apks):
    root=pathlib.Path(__file__).resolve().parents[2]
    out=pathlib.Path(destination)
    if out.exists():raise ValueError("use a fresh build context")
    out.mkdir(mode=0o700,parents=True)
    shutil.copyfile(root/"doobr/ops/Dockerfile",out/"Dockerfile")
    shutil.copyfile(root/"doobr/ops/requirements.lock",out/"requirements.lock")
    for p in sorted((root/"doobr").rglob("*")):
        relative=p.relative_to(root)
        if p.is_symlink():raise ValueError("unexpected symlink")
        if not p.is_file() or any(x in relative.parts for x in ("tests","__pycache__","ops","staging")):continue
        if p.suffix not in (".py",".sql"):continue
        target=out/relative;target.parent.mkdir(parents=True,exist_ok=True);shutil.copyfile(p,target)
    for name in ("index.html","client.mjs","styles.css"):
        relative=pathlib.Path("web/doobr-private")/name
        target=out/relative;target.parent.mkdir(parents=True,exist_ok=True);shutil.copyfile(root/relative,target)
    (out/"wheels").mkdir()
    for p in sorted(pathlib.Path(wheels).iterdir()):
        if p.is_file() and p.suffix==".whl" and not p.is_symlink():shutil.copyfile(p,out/"wheels"/p.name)
    assert len(list((out/"wheels").iterdir()))>=3
    pins=(root/"doobr/ops/base-image.lock").read_text().splitlines()
    names={pin.split(">=",1)[0] for pin in pins[1:]}
    files=list(pathlib.Path(apks).iterdir())
    import re
    resolved=[]
    for p in files:
        matches=[name for name in names if re.fullmatch(re.escape(name)+r"-[0-9][0-9A-Za-z._+~-]*\.apk",p.name)]
        if len(matches)!=1 or not p.is_file() or p.is_symlink():
            raise ValueError("unexpected APK input")
        resolved.append(matches[0])
    if len(resolved)!=len(names) or set(resolved)!=names:
        raise ValueError("APK inputs do not match required patched package set")
    (out/"apks").mkdir()
    for p in sorted(files):shutil.copyfile(p,out/"apks"/p.name)
    for p in out.rglob("*"):os.utime(p,(0,0))
    os.utime(out,(0,0))
    print("DOOBr package staged",len([p for p in out.rglob("*") if p.is_file()]))

if __name__=="__main__":stage(sys.argv[1],sys.argv[2],sys.argv[3])
