import hashlib,json,os,pathlib,subprocess,zipfile,io,re
ROOT=pathlib.Path("qualification/hz-r18-final-archive")
SPECS=[{"run":52446943340,"id":18113557684,"job":162243371658,"sha":"7da348fc27c56f2c25ac2a8da319eead95e0b74c","result":"success","digest":"7ee3987d1613c654e8f6f9b3dd1b85e0ba58e51c6e578110f4192cdeb4a50048"},{"run":52446943340,"id":18111849938,"job":162243371254,"sha":"7da348fc27c56f2c25ac2a8da319eead95e0b74c","result":"success","digest":"4448a57d067588f660c84dc6498f6717f0cd1b83059d611c209883796450d19b"},{"run":52446943340,"id":18112604081,"job":162243371557,"sha":"7da348fc27c56f2c25ac2a8da319eead95e0b74c","result":"superseded-failure","digest":"be2f2361160e9e32615b20fc7de47d4f69d200ab966453708ee8688f1b9a6f6d"},{"run":52447548086,"id":18114630319,"job":162245391775,"sha":"7181901afa6d2d1cc532b8129158b4ff8c512e4d","result":"success","digest":"19ca03c8a3fb245d5d2a6a723a18dde2013dee412555dd82df74c7cb823521f0"}]
def sha(b): return hashlib.sha256(b).hexdigest()
def check(cond,msg):
    if not cond: raise RuntimeError(msg)
def validate(raw,s):
    check(sha(raw)==s["digest"],"original artifact digest mismatch")
    with zipfile.ZipFile(io.BytesIO(raw)) as z:
        check(z.testzip() is None,"invalid ZIP CRC")
        names={n.removeprefix("./"):n for n in z.namelist() if not n.endswith("/")}
        check(z.read(names["source-sha.txt"]).decode().strip()==s["sha"],"source mismatch")
        sums=z.read(names["SHA256SUMS"]).decode()
        seen={}
        for line in sums.splitlines():
            m=re.fullmatch(r"([0-9a-f]{64})\s+\*?(.+)",line)
            check(m is not None,"checksum manifest syntax")
            n=m[2].removeprefix("./")
            check(n in names and sha(z.read(names[n]))==m[1],"payload checksum "+n)
            seen[n]=m[1]
        # The artifact service may include additional files. The original whole-ZIP digest authenticates them; record their independently computed hashes separately.
        extras={n:sha(z.read(names[n])) for n in sorted(set(names)-set(seen)-{"SHA256SUMS"})}
        if extras: print("ADDITIONAL ZIP MEMBERS",s["id"],json.dumps(extras,sort_keys=True))
        seen.update(extras)
        return sums,seen
def remote(path):
    return subprocess.check_output(["git","show","origin/qualification/hz-r18-freeze:"+str(path)])
def archive():
    for s in SPECS:
        dest=ROOT/str(s["run"])/str(s["id"])
        dest.mkdir(parents=True,exist_ok=True)
        raw=subprocess.check_output(["gh","api",f'repos/{os.environ["GITHUB_REPOSITORY"]}/actions/artifacts/{s["id"]}/zip'])
        sums,members=validate(raw,s)
        chunks=[]
        if len(raw)<=24*1024*1024:
            files=[("original.zip",raw)]
        else:
            files=[(f"original.zip.part{i//(24*1024*1024):03d}",raw[i:i+24*1024*1024]) for i in range(0,len(raw),24*1024*1024)]
        for name,data in files:
            (dest/name).write_bytes(data);chunks.append({"path":name,"sha256":sha(data),"bytes":len(data)})
        (dest/"SHA256SUMS").write_text(sums)
        receipt={**s,"originalBytes":len(raw),"chunks":chunks,"payloadFiles":members,"originalDigestVerified":True,"payloadChecksumsVerified":True}
        (dest/"RECEIPT.json").write_text(json.dumps(receipt,indent=2)+"\n")
        print("ARCHIVED",s["id"],len(raw),len(chunks),len(members),"payload checksums")
def readback():
    for s in SPECS:
        dest=ROOT/str(s["run"])/str(s["id"])
        receipt=json.loads(remote(dest/"RECEIPT.json"))
        data=[]
        for c in receipt["chunks"]:
            raw=remote(dest/c["path"])
            check(len(raw)==c["bytes"] and sha(raw)==c["sha256"],"remote chunk mismatch")
            data.append(raw)
        sums,members=validate(b"".join(data),s)
        check(remote(dest/"SHA256SUMS").decode()==sums and receipt["payloadFiles"]==members,"remote manifest mismatch")
        print("INDEPENDENT READBACK VERIFIED",s["id"],s["digest"],len(members))
if __name__=="__main__":
    import sys
    {"archive":archive,"readback":readback}[sys.argv[1]]()
