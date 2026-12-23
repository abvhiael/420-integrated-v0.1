"""SS-01 exact-source artwork verification and allowlisted publication."""
import argparse
import hashlib
import io
import json
import re
import shutil
from pathlib import Path
from PIL import Image

ROOT = Path(__file__).resolve().parents[1]
WEB = ROOT / "web"
MANIFEST = WEB / "asset-manifest.json"
STATIC = ("index.html", "foundation.html", "_headers", "core/identity.mjs", "core/design-system.mjs", "core/preview.mjs", "styles/design-system.css", "core/routes.mjs", "core/shell.mjs", "core/shell-components.mjs", "styles/shell.css", "account.html", "core/account.mjs", "styles/account.css", "signals.html", "core/signals.mjs", "styles/signals.css", "social.html", "core/social.mjs", "core/feed.mjs", "core/rich.mjs", "core/messages.mjs", "core/notifications.mjs", "core/rewards.mjs", "core/sponsored.mjs", "core/studio.mjs", "core/communities.mjs", "core/safety.mjs", "core/ecosystem.mjs", "core/native-recovery.mjs")
DIRS = {"badges","brand","composer","discovery","feed","navigation","textures","toolbar"}
def require(ok, message):
    if not ok:
        raise ValueError(message)
def qualify(web=WEB):
    m = json.loads((web / "asset-manifest.json").read_text())
    require(m["schema"] == "smoke-signals-artwork-v1", "schema")
    entries = m["assets"]
    require(len(entries) == 67, "approved inventory count")
    names = set()
    digests = set()
    total = 0
    publish = []
    sums = []
    for e in entries:
        n = e["path"]
        require(re.fullmatch(r"[a-z-]+/[a-z0-9-]+\.png", n) and n.split("/")[0] in DIRS and n not in names, "invalid/duplicate path: "+n)
        names.add(n)
        p = web / "assets" / n
        require(p.is_file() and not p.is_symlink() and not p.parent.is_symlink(), "not a regular asset: "+n)
        data = p.read_bytes()
        digest = hashlib.sha256(data).hexdigest()
        require(digest == e["sha256"] and digest not in digests and len(data)==e["bytes"], "hash/size mismatch: "+n)
        digests.add(digest)
        require(data.startswith(b"\x89PNG\r\n\x1a\n"), "signature: "+n)
        with Image.open(io.BytesIO(data)) as im:
            require(im.format=="PNG" and im.mode==e["mode"]=="RGBA" and im.size==(e["width"],e["height"]) and max(im.size)<=2048 and getattr(im,"n_frames",1)==1, "format/size: "+n)
            im.verify()
        with Image.open(io.BytesIO(data)) as im:
            im.load()
            lo,hi=im.getchannel("A").getextrema()
            require(lo==0 and hi>=240,"missing transparency/content: "+n)
        sums.append(digest+"  assets/"+n)
        require(type(e["publish"]) is bool,"invalid publication flag")
        if e["publish"]:
            total+=len(data)
            publish.append(n)
    excluded={x["path"] for x in m["excluded"]}
    require(excluded=={d+"/a" for d in DIRS},"placeholder inventory")
    actual={p.relative_to(web/"assets").as_posix() for p in (web/"assets").rglob("*") if p.is_file() or p.is_symlink()}
    require(names<=actual and actual<=names|excluded,"unreviewed or missing artwork")
    for n in actual&excluded:
        p=web/"assets"/n
        require(not p.is_symlink() and p.read_bytes()==b"\n","unexpected placeholder contents")
    require((web/"ASSET-SHA256SUMS").read_text()=="\n".join(sums)+"\n","checksum inventory mismatch")
    primary=m["primaryLogo"]
    require(primary=="brand/smoke-signals-logo.png" and primary in publish,"official logo not published")
    require(set(publish)==names-{"brand/compact-wordmark.png","brand/header-lockup.png","brand/wordmark.png"},"publication policy changed")
    require(total<=m["publicationBudgetBytes"]==3500000,"publication budget exceeded")
    return m,publish,total
def build(web,out):
    m,publish,total=qualify(web)
    out=Path(out).resolve()
    require(not out.exists() and not out.is_relative_to(web.resolve()),"output must be a new directory outside web source")
    out.mkdir(parents=True)
    for n in STATIC+tuple("assets/"+n for n in publish):
        src=web/n
        require(src.is_file() and not src.is_symlink(),"missing publication input: "+n)
        dst=out/n
        dst.parent.mkdir(parents=True,exist_ok=True)
        shutil.copyfile(src,dst)
    require({p.relative_to(out).as_posix() for p in out.rglob("*") if p.is_file()}==set(STATIC)|{"assets/"+n for n in publish},"publication mismatch")
    return {"verified":len(m["assets"]),"published":len(publish),"publishedAssetBytes":total,"excludedPlaceholders":len(m["excluded"])}
if __name__=="__main__":
    parser=argparse.ArgumentParser()
    parser.add_argument("--build",type=Path,required=True)
    args=parser.parse_args()
    print(json.dumps(build(WEB,args.build),sort_keys=True))
