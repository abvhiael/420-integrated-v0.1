#!/usr/bin/env python3
"""Read-only exact Git tree scan, Go/Python AST and PostgreSQL schema inventory."""
import argparse
import ast
import collections
import hashlib
import json
import pathlib
import posixpath
import re
import subprocess
import tempfile

ROOT = "420Compliance"
OWN = ("services/complianceauth/", "compliance/")
PIN_FILE = "docs/compliance/qualification/C08.5-candidate-inputs.json"
DIRECT = re.compile(r"420[\s_-]*compliance|complianceauth|DOOBR_COMPLIANCE_CONFIGURATION|BNB_COMPLIANCE_AUTHORITY|/api/v1/doobr/(?:decision|regional-approval)|420compliance-doobr-[\w-]+", re.I)
GENERIC = re.compile(r"compliance", re.I)
JS_IMPORT = re.compile(r"""(?:\bfrom\s*|\bimport\s*\(\s*|\bimport\s*|\brequire\s*\(\s*)["']([^"'\r\n]+)["']""")
SOL_IMPORT = re.compile(r"""(?m)^\s*import\b[^;\n]*?["']([^"'\r\n]+)["']""")
ALIAS = {"420compliance":ROOT,"complianceauth":ROOT,"doobr":"DOOBr","420bnb":"420BnB","420travel":"420Travel","420location":"420Location","420search":"420Search","420notifications":"420Notifications","420identity":"420Identity","420id":"420Identity","420verify":"420Verify","420registry":"420Registry","420wallet":"420Wallet","420pay":"420Pay","420governance":"420Governance","420oracle":"420Oracle","maps":"Maps"}
PREFIXES = {"services/complianceauth":ROOT,"compliance":ROOT,"doobr":"DOOBr","web/doobr":"DOOBr","web/doobr-private":"DOOBr","services/420bnb":"420BnB","web/bnb":"420BnB","genesis/svc3/travelapp":"420Travel","cmd/420travel":"420Travel","web/travel":"420Travel","sdk/travel420":"420Travel","location":"420Location","search":"420Search","notifications":"420Notifications","services/420id":"420Identity","cmd/420id":"420Identity","verify":"420Verify","wallet":"420Wallet","pay":"420Pay","web/maps":"Maps"}
NONRUNTIME = {"docs","qualification",".qualification","evidence","artifacts","historical","testvectors","tests","scripts",".github","tools"}
SOURCE_EXT = {".go",".py",".js",".mjs",".cjs",".ts",".tsx",".jsx",".sol",".json",".jsonc",".yaml",".yml",".toml",".sql",".sh",".html",".vue",".svelte",".rs",".java",".kt",".cs",".cpp",".c",".h",".swift",".dart",".xml",".gradle",".ini",".conf",".env"}
def digest(b): return hashlib.sha256(b).hexdigest()
def git(repo,*args):return subprocess.check_output(["git","-C",str(repo),*args])
def normalize(s):return re.sub(r"[\s_-]+","",s).casefold()
def owned(p):return p.startswith(OWN)
def component(p):
    for prefix,name in sorted(PREFIXES.items(),key=lambda x:-len(x[0])):
        if p==prefix or p.startswith(prefix+"/"):return name
    seg=p.split("/")
    if len(seg)<2 or seg[0] in NONRUNTIME or seg[0] in {"config","deployments"}:return None
    if seg[0] in {"services","sdk","packages","clients","cmd","web","mobile","genesis"} and len(seg)>2:return "/".join(seg[:2])
    return seg[0]
def kind(p):
    parts=p.split("/")
    if owned(p):return "owned-test" if p.endswith("_test.go") else "owned"
    if parts[0] in NONRUNTIME:return "support-or-evidence"
    if any(x in {"tests","test","fixtures","testdata","__tests__"} for x in parts) or p.endswith(("_test.go",".test.js",".spec.ts",".spec.mjs")):return "test"
    return "source-or-config" if pathlib.PurePosixPath(p).suffix.lower() in SOURCE_EXT else "other-text"
def tree(repo,sha):
    rows=[]
    for item in git(repo,"ls-tree","-r","-z","--full-tree",sha).split(b"\0"):
        if not item:continue
        meta,path=item.split(b"\t",1);mode,typ,oid=meta.decode("ascii").split()
        rows.append({"path":path.decode("utf-8","strict"),"mode":mode,"type":typ,"git_oid":oid})
    if len(rows)!=len({x["path"] for x in rows}):raise ValueError("duplicate tree path")
    return sorted(rows,key=lambda x:x["path"])
class Blobs:
    def __init__(self,repo):
        self.p=subprocess.Popen(["git","-C",str(repo),"cat-file","--batch"],stdin=subprocess.PIPE,stdout=subprocess.PIPE)
    def get(self,oid):
        self.p.stdin.write(oid.encode("ascii")+b"\n");self.p.stdin.flush()
        head=self.p.stdout.readline().decode("ascii").split()
        if len(head)!=3 or head[:2]!=[oid,"blob"]:raise ValueError("missing/non-blob object "+oid)
        n=int(head[2]);b=self.p.stdout.read(n)
        if len(b)!=n or self.p.stdout.read(1)!=b"\n":raise ValueError("short Git object "+oid)
        h=hashlib.sha1();h.update(b"blob "+str(n).encode()+b"\0");h.update(b)
        if h.hexdigest()!=oid:raise ValueError("Git object integrity failure "+oid)
        return b
    def close(self):
        self.p.stdin.close();self.p.stdout.close()
        if self.p.wait()!=0:raise RuntimeError("cat-file failed")
def is_text(b):
    if b"\0" in b:return False
    try:b.decode("utf-8");return True
    except UnicodeDecodeError:return False
def first_line(s,m):return s.count("\n",0,m.start())+1
def path_target(ref,paths,dirs):
    base=posixpath.normpath(ref)
    if base.startswith("../") or base.startswith("/") or base==".":return None
    for k in (base,base+".py",base+".go",base+".js",base+".mjs",base+".cjs",base+".ts",base+".tsx",base+".sol",base+"/index.js",base+"/index.ts",base+"/__init__.py"):
        if k in paths:return k
    if base in dirs:return base+"/_package"
    return None
def python_imports(s,p):
    try:t=ast.parse(s,filename=p)
    except (SyntaxError,ValueError) as e:return [],str(e)
    refs=[]
    for x in ast.walk(t):
        if isinstance(x,ast.Import):refs.extend((a.name.replace(".","/"),x.lineno) for a in x.names)
        if isinstance(x,ast.ImportFrom):
            name=(x.module or "").replace(".","/")
            if x.level:
                d=posixpath.dirname(p)
                for _ in range(x.level-1):d=posixpath.dirname(d)
                name=posixpath.join(d,name)
            if name:refs.append((name,x.lineno))
            refs.extend((posixpath.join(name,a.name),x.lineno) for a in x.names if a.name!="*")
    return refs,None
def declared_deps(value):
    if isinstance(value,dict):
        for k,v in value.items():
            if k in {"depends_on","dependencies","requires_services","consumes_services"} and isinstance(v,list):
                for x in v:
                    if isinstance(x,str):yield x
            if isinstance(v,(dict,list)):yield from declared_deps(v)
    elif isinstance(value,list):
        for x in value:yield from declared_deps(x)
def closure(edges,seed=ROOT):
    reverse=collections.defaultdict(set)
    for src,dst in edges:
        if src!=dst:reverse[dst].add(src)
    levels={seed:0};parent={};q=collections.deque([seed])
    while q:
        dst=q.popleft()
        for src in sorted(reverse[dst]):
            if src not in levels:
                levels[src]=levels[dst]+1;parent[src]=dst;q.append(src)
    return [{"component":x,"distance":levels[x],"via":parent.get(x)} for x in sorted(levels,key=lambda x:(levels[x],x)) if x!=seed]
def schema_ast(s,strict=False):
    from pglast.parser import parse_sql_json
    try:
        parsed=json.loads(parse_sql_json(s));stmts=[]
        for entry in parsed["stmts"]:
            node=entry["stmt"];tag=next(iter(node))
            if tag.startswith(("Create","Alter","Drop","Grant","Comment","Index","View","CompositeType","Define","Rename","Truncate")):stmts.append({"node":tag,"ast":node[tag]})
        return {"status":"PARSED","ddl":stmts,"statement_count":len(parsed["stmts"])}
    except Exception as e:
        if strict:raise ValueError("physical migration PostgreSQL AST parse failed") from e
        return {"status":"UNPARSED_FRAGMENT_OR_INVALID","error_type":type(e).__name__}
def scan(repo,sha,helper,pin_path=PIN_FILE,expected_pins=None):
    if not re.fullmatch(r"[0-9a-f]{40}",sha):raise ValueError("full immutable commit SHA required")
    if git(repo,"rev-parse",sha+"^{commit}").decode().strip()!=sha:raise ValueError("commit mismatch")
    tree_id=git(repo,"rev-parse",sha+"^{tree}").decode().strip()
    rows=tree(repo,sha);paths={x["path"] for x in rows};dirs=set()
    for p in paths:
        d=posixpath.dirname(p)
        while d:dirs.add(d);d=posixpath.dirname(d)
    pins=json.loads(git(repo,"show",sha+":"+pin_path))["source_sha256"]
    if expected_pins is not None and len(pins)!=expected_pins:raise ValueError("historical pin count mismatch")
    module=re.search(rb"(?m)^module\s+(\S+)",git(repo,"show",sha+":go.mod")).group(1).decode()
    matches=[];schemas=[];edges=[];parse_issues=[];unknown=[];counts=collections.Counter()
    def edge(src,dst,p,line,basis,grade):
        if src and dst and src!=dst:edges.append({"consumer":src,"dependency":dst,"path":p,"line":line,"basis":basis,"grade":grade})
    def resolve(ref,p,line,basis,grade):
        tgt=path_target(ref,paths,dirs)
        if tgt:edge(component(p),component(tgt),p,line,basis,grade)
    with tempfile.TemporaryDirectory() as td:
        goinput=pathlib.Path(td)/"go-in.jsonl";gooutput=pathlib.Path(td)/"go-out.jsonl";bs=Blobs(repo)
        try:
            with goinput.open("w",encoding="utf-8") as out:
                for row in rows:
                    p=row["path"];k=kind(p);row["classification"]=k
                    if row["type"]=="commit":
                        row["scan_status"]="GITLINK_EXTERNAL_TREE";unknown.append({"path":p,"reason":"external Git submodule; not part of committed superproject tree"});counts["gitlinks"]+=1;continue
                    if row["type"]!="blob":raise ValueError("unexpected tree entry")
                    b=bs.get(row["git_oid"]);row["bytes"]=len(b);row["sha256"]=digest(b);counts["blobs"]+=1;counts["bytes"]+=len(b)
                    if row["mode"]=="120000":
                        row["scan_status"]="SYMLINK_TEXT_NOT_FOLLOWED";counts["symlinks"]+=1
                    elif b.startswith(b"version https://git-lfs.github.com/spec/v1\n"):
                        row["scan_status"]="LFS_POINTER_ONLY";unknown.append({"path":p,"reason":"LFS content external to Git tree"});counts["lfs_pointers"]+=1
                    elif not is_text(b):
                        row["scan_status"]="BINARY_HASHED";counts["binary"]+=1
                        n=b.lower().count(b"compliance")
                        if n:matches.append({"path":p,"classification":"binary-marker","grade":"opaque","count":n})
                        continue
                    else:row["scan_status"]="TEXT_SCANNED";counts["text"]+=1
                    s=b.decode("utf-8");comp=component(p)
                    direct=list(DIRECT.finditer(s));generic=list(GENERIC.finditer(s))
                    if generic or direct:
                        matches.append({"path":p,"classification":k,"component":comp,"direct_markers":len(direct),"generic_markers":len(generic),"first_direct_line":first_line(s,direct[0]) if direct else None,"first_generic_line":first_line(s,generic[0]) if generic else None})
                        if direct and k=="source-or-config":edge(comp,ROOT,p,first_line(s,direct[0]),"canonical literal reference; review runtime binding","candidate")
                    if k=="source-or-config":
                        for marker,dst in (("DOOBR_COMPLIANCE_CONFIGURATION",ROOT),("BNB_COMPLIANCE_AUTHORITY",ROOT)):
                            m=re.search(r"\b"+marker+r"\b",s)
                            if m:edge(comp,dst,p,first_line(s,m),"explicit configured authority key","declared")
                        if p=="location/doobrpresence/reader.go":
                            m=re.search(r"doobr-public-presence/v2",s)
                            if m:edge(comp,"DOOBr",p,first_line(s,m),"signed public projection schema consumer","declared")
                    if p.endswith(".go"):out.write(json.dumps({"Path":p,"Source":s,"Owned":owned(p)},ensure_ascii=False)+"\n")
                    if k in {"source-or-config","owned"}:
                        if p.endswith(".py"):
                            refs,err=python_imports(s,p)
                            if err:parse_issues.append({"path":p,"language":"python","error":err})
                            for ref,line in refs:
                                resolve(ref,p,line,"Python AST import","static")
                                if comp and "/" in p:resolve(posixpath.join(posixpath.dirname(p),ref),p,line,"Python AST local import candidate","candidate")
                        if p.endswith((".js",".mjs",".cjs",".ts",".tsx",".jsx",".sol")):
                            rex=SOL_IMPORT if p.endswith(".sol") else JS_IMPORT
                            for m in rex.finditer(s):
                                ref=m.group(1)
                                if ref.startswith("."):resolve(posixpath.join(posixpath.dirname(p),ref),p,first_line(s,m),"literal module import; not language-AST verified","candidate")
                                elif ref.startswith(module+"/"):resolve(ref[len(module)+1:],p,first_line(s,m),"literal module import","candidate")
                        if p.endswith(".json"):
                            try:doc=json.loads(s)
                            except ValueError:doc=None
                            if doc is not None:
                                for dep in declared_deps(doc):
                                    dst=ALIAS.get(normalize(dep))
                                    if dst:edge(comp,dst,p,None,"structured declared service dependency","declared")
                    if owned(p) and p.endswith(".sql"):schemas.append({"path":p,"line":1,"source_sha256":digest(b),"kind":"migration",**schema_ast(s,True)})
            with goinput.open("rb") as inp,gooutput.open("wb") as out:subprocess.run([str(helper)],stdin=inp,stdout=out,check=True)
            gofiles=[]
            with gooutput.open(encoding="utf-8") as inp:
                for line in inp:
                    g=json.loads(line);p=g["path"];k=kind(p)
                    if g.get("parse_error"):
                        if g["owned"]:raise ValueError("owned Go AST parse failed: "+p+": "+g["parse_error"])
                        parse_issues.append({"path":p,"language":"go-imports","error":g["parse_error"]});continue
                    if k in {"source-or-config","owned"}:
                        for i in g["imports"]:
                            ref=i["path"]
                            if ref.startswith(module+"/"):resolve(ref[len(module)+1:],p,i["line"],"Go AST module import","static")
                    if g["owned"]:
                        for item in g.pop("sql_literals",[]):
                            sql=item["sql"]
                            schemas.append({"path":p,"line":item["line"],"source_sha256":digest(sql.encode()),"kind":"go_ast_string","test":p.endswith("_test.go"),**schema_ast(sql)})
                        gofiles.append(g)
        finally:bs.close()
    by_path={x["path"]:x for x in rows};pinrows=[]
    for p,expected in sorted(pins.items()):
        actual=by_path.get(p,{}).get("sha256")
        pinrows.append({"path":p,"historic_sha256":expected,"current_sha256":actual,"status":"MISSING" if actual is None else "UNCHANGED" if actual==expected else "CHANGED"})
    owned_go={x["path"] for x in rows if owned(x["path"]) and x["path"].endswith(".go")}
    if {x["path"] for x in gofiles}!=owned_go:raise ValueError("owned AST coverage mismatch")
    if counts["blobs"]+counts["gitlinks"]!=len(rows):raise ValueError("tree coverage mismatch")
    if len([x for x in schemas if x["kind"]=="migration"])!=len([p for p in paths if owned(p) and p.endswith(".sql")]):raise ValueError("SQL migration coverage mismatch")
    edges=sorted({json.dumps(e,sort_keys=True):e for e in edges}.values(),key=lambda e:(e["consumer"],e["dependency"],e["path"],e["line"] or 0,e["basis"]))
    definite=[(e["consumer"],e["dependency"]) for e in edges if e["grade"] in {"static","declared"}];possible=[(e["consumer"],e["dependency"]) for e in edges]
    return {"schema":"420compliance-comp-r01-exact-inventory/v1","target_commit":sha,"target_tree":tree_id,"module":module,
      "coverage":{"tracked_entries":len(rows),**dict(counts),"owned_go":len(gofiles),"owned_production_go":sum(not x["path"].endswith("_test.go") for x in gofiles),"owned_test_go":sum(x["path"].endswith("_test.go") for x in gofiles),"functions":sum(len(x["functions"]) for x in gofiles),"types":sum(len(x["types"]) for x in gofiles),"interfaces":sum(t["kind"]=="interface" for x in gofiles for t in x["types"]),"structs":sum(t["kind"]=="struct" for x in gofiles for t in x["types"]),"physical_migrations":sum(x["kind"]=="migration" for x in schemas),"embedded_sql_unparsed":sum(x["status"]!="PARSED" for x in schemas),"historical_pins":dict(collections.Counter(x["status"] for x in pinrows))},
      "files":rows,"historical_pins":pinrows,"go_ast":gofiles,"sql_ast":schemas,"dependency_edges":edges,"reverse_static_and_declared":closure(definite),"reverse_including_candidates":closure(possible),"compliance_reference_hits":matches,"external_objects":unknown,"nonowned_parse_issues":parse_issues,
      "scope_limits":["All committed superproject blobs are read and SHA-256 hashed; symlinks are not followed, external Gitlinks and LFS objects separately recorded.","Go and Python imports use ASTs; JS/Solidity literal imports are candidates, not semantic proof.","Closure exhaustive over recorded graph, not arbitrary dynamic runtime dependencies or external deployments.","Generic compliance mentions and candidate edges require adjudication; no legal or operational authority conferred.","PostgreSQL physical migrations grammar parsed; non-standalone dynamic SQL strings explicitly unparsed."]}
def main():
    p=argparse.ArgumentParser();p.add_argument("--repo",type=pathlib.Path,default=pathlib.Path("."))
    p.add_argument("--target",required=True);p.add_argument("--helper",required=True,type=pathlib.Path)
    p.add_argument("--out",required=True,type=pathlib.Path);p.add_argument("--expected-pins",type=int,default=561);p.add_argument("--expect-baseline",action="store_true")
    a=p.parse_args();report=scan(a.repo,a.target,a.helper.resolve(),expected_pins=a.expected_pins)
    a.out.parent.mkdir(parents=True,exist_ok=True);a.out.write_text(json.dumps(report,indent=2,sort_keys=True,ensure_ascii=False)+"\n",encoding="utf-8")
    if a.expect_baseline:
        if report["coverage"]["historical_pins"]!={"UNCHANGED":477,"CHANGED":84}:raise SystemExit("historical SHA-256 delta differs from previous blob reconciliation; inspect evidence")
        if report["coverage"]["owned_production_go"]!=76 or report["coverage"]["owned_test_go"]!=82:raise SystemExit("owned Go inventory differs from baseline")
    print(json.dumps({"commit":report["target_commit"],"tree":report["target_tree"],"coverage":report["coverage"],"direct_and_transitive":report["reverse_static_and_declared"],"candidate_count":len(report["reverse_including_candidates"])},sort_keys=True))
if __name__=="__main__":main()
