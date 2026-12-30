"""Generate an application-scoped CycloneDX dependency inventory from resolved inputs.

Run against the exact checked-out source. Go list and pip freeze must come
from the directly relevant package closure / isolated runtime environment.
"""
import argparse,json,platform
from pathlib import Path
from urllib.parse import quote
def main():
    p=argparse.ArgumentParser();p.add_argument("--source",required=True);p.add_argument("--go-modules",required=True);p.add_argument("--python-freeze",required=True);p.add_argument("--out",required=True);p.add_argument("--go-version-file",required=True);a=p.parse_args()
    components={}
    def add(kind,name,version,purl):
        if not version:return
        ref=f"{kind}:{name}@{version}"
        components[ref]={"type":"library","name":name,"version":version,"bom-ref":ref,"purl":purl}
    for line in Path(a.go_modules).read_text().splitlines():
        parts=line.split()
        if len(parts)==2:
            name,version=parts;add("go",name,version,"pkg:golang/"+quote(name,safe="/")+"@"+quote(version,safe=""))
    for line in Path(a.python_freeze).read_text().splitlines():
        if "==" not in line:raise ValueError("non-pinned Python dependency")
        name,version=line.split("==",1);add("python",name,version,"pkg:pypi/"+quote(name.lower().replace("_","-"))+"@"+quote(version,safe=""))
    web=json.loads(Path("doobtube/web/package.json").read_text())
    if any(web.get(k) for k in ("dependencies","optionalDependencies","peerDependencies","devDependencies")):raise ValueError("resolve JavaScript dependency graph before generating SBOM")
    add("javascript",web["name"],web["version"],"pkg:npm/"+quote(web["name"],safe="/")+"@"+web["version"])
    doc={"bomFormat":"CycloneDX","specVersion":"1.5","version":1,"metadata":{"component":{"type":"application","name":"DoobTube","version":a.source,"bom-ref":"doobtube:"+a.source},"properties":[{"name":"source.commit","value":a.source},{"name":"scope","value":"DoobTube app, directly scoped Go package dependencies, Python runtime and browser package; excludes unmaterialized OCI/OS deployment inventory"},{"name":"python.version","value":platform.python_version()},{"name":"go.version","value":Path(a.go_version_file).read_text().strip()}]},"components":[components[k] for k in sorted(components)]}
    Path(a.out).write_text(json.dumps(doc,indent=2)+"\n")
if __name__=="__main__":main()
