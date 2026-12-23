"""Build and atomically select a digest-verified SmokeSignals release.

Operator owns the release root; secrets and DB backups are never packaged.
The caller stops/starts the supervised process around a pointer change.
"""
import argparse, gzip, hashlib, json, os, pathlib, re, shutil, subprocess, sys, tarfile, tempfile

MAX_PACKAGE=128*1024*1024
SOURCE=re.compile(r"[0-9a-f]{40}")
DIGEST=re.compile(r"[0-9a-f]{64}")
RELEASE_ID=re.compile(r"[0-9a-f]{40}-[0-9a-f]{64}")
SCHEMA="smokesignals-pretestnet-release-v1"

def digest(data):return hashlib.sha256(data).hexdigest()
def file_hash(path):
    with path.open("rb") as stream:return hashlib.file_digest(stream,"sha256").hexdigest()
def run(*cmd,cwd=None):return subprocess.check_output(cmd,cwd=cwd,text=True).strip()
def valid_path(name):
    return (name in {"bin/smoke-signals","publication.json","release.json","operator/runtime_grants.sql"} or
        name.startswith("dist/") and all(re.fullmatch(r"[A-Za-z0-9_.-]+",part) and part not in {".",".."} for part in name.split("/")))
def required(condition,message):
    if not condition:raise ValueError(message)
def verify_tree(root):
    required(root.is_dir() and not root.is_symlink(),"release directory invalid")
    manifest=root/"release.json";required(manifest.is_file() and not manifest.is_symlink(),"missing manifest")
    raw=manifest.read_bytes();m=json.loads(raw)
    required(m["schema"]==SCHEMA and SOURCE.fullmatch(m["source"]) and m["go"]=="go1.26.12","invalid release binding")
    names=set()
    for p in root.rglob("*"):
        required(not p.is_symlink(),"symlink in release")
        if p.is_dir():continue
        required(p.is_file(),"nonregular release file")
        name=p.relative_to(root).as_posix()
        required(valid_path(name),"invalid release path")
        if name=="release.json":continue
        required(name in m["files"],"unmanifested file")
        spec=m["files"][name]
        required(p.stat().st_size==spec["bytes"] and file_hash(p)==spec["sha256"],"file integrity failure: "+name)
        required(p.stat().st_mode&0o777==spec["mode"],"file mode mismatch: "+name)
        names.add(name)
    required(names==set(m["files"]) and {"bin/smoke-signals","dist/index.html","dist/account.html","dist/signals.html","dist/social.html","publication.json"}<=names,"incomplete release")
    return m,m["source"]+"-"+digest(raw)
def build(source,output):
    source=source.resolve();output=output.resolve()
    sha=run("git","rev-parse","HEAD",cwd=source)
    required(SOURCE.fullmatch(sha) and not run("git","status","--porcelain",cwd=source),"exact clean source required")
    required(not output.exists() and not output.is_relative_to(source),"new output outside source required")
    output.parent.mkdir(parents=True,exist_ok=True)
    with tempfile.TemporaryDirectory(prefix="ss18-build-") as tmp:
        root=pathlib.Path(tmp);(root/"bin").mkdir()
        binary=root/"bin/smoke-signals"
        # Historical worktrees must also be built with mandatory VCS stamping.
        # Automatic stamping may omit metadata; absence is not acceptable.
        env=dict(os.environ,GOTOOLCHAIN="go1.26.12")
        args=["go","build","-buildvcs=true","-trimpath"]
        if (source/"cmd/smoke-signals/release.go").is_file():args.extend(["-ldflags","-X main.releaseCommit="+sha])
        subprocess.check_call(args+["-o",str(binary),"./cmd/smoke-signals"],cwd=source,env=env,stdout=sys.stderr)
        meta=run("go","version","-m",str(binary))
        print(meta,file=sys.stderr)
        required("go1.26.12" in meta and "vcs.revision="+sha in meta and "vcs.modified=false" in meta,"binary build binding mismatch")
        result=run("python3",str(source/"smoke-signals/qualification/qualify_artwork.py"),"--build",str(root/"dist"),cwd=source)
        (root/"publication.json").write_text(json.dumps(json.loads(result),sort_keys=True)+"\n")
        grants=source/"smoke-signals/qualification/runtime_grants.sql"
        if grants.is_file():
            (root/"operator").mkdir();shutil.copyfile(grants,root/"operator/runtime_grants.sql")
        files={}
        for p in sorted(root.rglob("*")):
            if not p.is_file():continue
            name=p.relative_to(root).as_posix();required(valid_path(name),"invalid build path")
            mode=0o555 if name=="bin/smoke-signals" else 0o444
            p.chmod(mode);files[name]={"bytes":p.stat().st_size,"sha256":file_hash(p),"mode":mode}
        manifest={"schema":SCHEMA,"source":sha,"go":"go1.26.12","files":files}
        (root/"release.json").write_text(json.dumps(manifest,sort_keys=True,separators=(",",":"))+"\n");(root/"release.json").chmod(0o444)
        _,rid=verify_tree(root)
        with output.open("xb") as raw, gzip.GzipFile(fileobj=raw,mode="wb",filename="",mtime=0) as zipped, tarfile.open(fileobj=zipped,mode="w|") as tar:
            for p in sorted(x for x in root.rglob("*") if x.is_file()):
                info=tar.gettarinfo(str(p),arcname=p.relative_to(root).as_posix())
                info.uid=info.gid=0;info.uname=info.gname="";info.mtime=0
                with p.open("rb") as stream:tar.addfile(info,stream)
        required(output.stat().st_size<=MAX_PACKAGE,"package size limit")
        print(json.dumps({"source":sha,"release":rid,"sha256":file_hash(output),"bytes":output.stat().st_size,"files":len(files)},sort_keys=True))
def install(root,package,expected):
    required(DIGEST.fullmatch(expected) and package.is_file() and not package.is_symlink(),"approved digest and regular package required")
    required(package.stat().st_size<=MAX_PACKAGE and file_hash(package)==expected,"package digest mismatch")
    root=root.resolve();releases=root/"releases";releases.mkdir(parents=True,exist_ok=True)
    required(not releases.is_symlink(),"release root symlink")
    with tempfile.TemporaryDirectory(prefix=".install-",dir=releases) as tmp:
        stage=pathlib.Path(tmp);seen=set();total=0
        with tarfile.open(package,mode="r|gz") as tar:
            for member in tar:
                name=member.name
                required(member.isreg() and valid_path(name) and name not in seen and len(seen)<1000,"unsafe archive entry")
                seen.add(name);total+=member.size
                required(total<=MAX_PACKAGE and member.size>=0,"expanded package limit")
                path=stage/name;path.parent.mkdir(parents=True,exist_ok=True)
                with tar.extractfile(member) as stream,path.open("xb") as out:shutil.copyfileobj(stream,out)
                required(path.stat().st_size==member.size,"truncated entry")
                path.chmod(0o555 if name=="bin/smoke-signals" else 0o444)
        _,rid=verify_tree(stage)
        target=releases/rid
        required(not target.is_symlink(),"release target symlink")
        if target.exists():
            _,existing=verify_tree(target);required(existing==rid,"existing release mismatch")
        else:os.rename(stage,target)
    print(rid)
def checked(root,rid):
    required(RELEASE_ID.fullmatch(rid),"invalid release identifier")
    path=root/"releases"/rid;_,actual=verify_tree(path);required(actual==rid,"manifest identity mismatch")
    return path
def pointer(root,name):
    link=root/name
    if not link.is_symlink():
        required(not link.exists(),"non-symlink release pointer");return None
    target=os.readlink(link);prefix="releases/"
    required(target.startswith(prefix) and RELEASE_ID.fullmatch(target[len(prefix):]),"invalid release pointer")
    rid=target[len(prefix):];checked(root,rid);return rid
def replace_pointer(root,name,rid):
    checked(root,rid)
    # Unique temporary link, then atomic rename; no partial active target.
    with tempfile.TemporaryDirectory(prefix=".pointer-",dir=root) as tmp:
        link=pathlib.Path(tmp)/"link";os.symlink("releases/"+rid,link);os.replace(link,root/name)
    fd=os.open(root,os.O_DIRECTORY);os.fsync(fd);os.close(fd)
def activate(root,rid):
    root=root.resolve();checked(root,rid);old=pointer(root,"current")
    if old!=rid:
        if old is not None:replace_pointer(root,"previous",old)
        replace_pointer(root,"current",rid)
    print(rid)
def rollback(root):
    root=root.resolve();old=pointer(root,"previous");current=pointer(root,"current")
    required(old is not None and current is not None and old!=current,"no distinct previous release")
    activate(root,old)
def main():
    p=argparse.ArgumentParser();sub=p.add_subparsers(dest="command",required=True)
    b=sub.add_parser("build");b.add_argument("--source",type=pathlib.Path,required=True);b.add_argument("--output",type=pathlib.Path,required=True)
    i=sub.add_parser("install");i.add_argument("--root",type=pathlib.Path,required=True);i.add_argument("--package",type=pathlib.Path,required=True);i.add_argument("--sha256",required=True)
    a=sub.add_parser("activate");a.add_argument("--root",type=pathlib.Path,required=True);a.add_argument("--release",required=True)
    r=sub.add_parser("rollback");r.add_argument("--root",type=pathlib.Path,required=True)
    v=sub.add_parser("verify");v.add_argument("--root",type=pathlib.Path,required=True)
    args=p.parse_args()
    if args.command=="build":build(args.source,args.output)
    elif args.command=="install":install(args.root,args.package,args.sha256)
    elif args.command=="activate":activate(args.root,args.release)
    elif args.command=="rollback":rollback(args.root)
    else:
        rid=pointer(args.root.resolve(),"current");required(rid is not None,"no active release");print(rid)
if __name__=="__main__":main()
