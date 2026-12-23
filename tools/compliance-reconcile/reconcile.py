#!/usr/bin/env python3
"""Reconcile retained COMP-R01 exact inventory without repeating its 2.1 GB scan."""
import argparse, collections, hashlib, json, pathlib, posixpath, re, subprocess, zipfile
from pglast.parser import parse_sql_json

BASE="97dfe03002c40ac3faf180e5be8b48819d9ec51f"
TOOL="dda5b9e1d5aa631e3a202b1757c4d7fb6e4aabfa"
ARTIFACT_SHA="226692b0673f8702ed48c5f41cac042aa181c642abe553113a8434c605e3a06f"
ROOT="420Compliance"
TABLES=("compliance_author_heads","compliance_author_versions","compliance_review_heads","compliance_review_versions","compliance_auditor_access")
HEADS=("compliance_author_heads","compliance_review_heads")
FUNCTIONS=("c075_purge(text,text,text)","c075_hold(text,text,text,text,bigint,boolean)","c075_retire(text,text,bigint)")
TARGET_FILES=("c07_1_migrations.go","c07_1_storage_test.go","c07_2_durable_test.go","c07_5_privacy.go","c07_5_privacy_test.go")
ROLE_SAMPLES=('inventory_role','inventory"quoted')
def sha(b):return hashlib.sha256(b).hexdigest()
def git(*args):return subprocess.check_output(["git",*args])
def read(path):return git("show",BASE+":"+path)
def quote(s):return '"'+s.replace('"','""')+'"'
def parse(sql):
    p=json.loads(parse_sql_json(sql))
    if not p["stmts"]:raise ValueError("empty SQL")
    return [next(iter(x["stmt"])) for x in p["stmts"]]
def artifact(path):
    if sha(path.read_bytes())!=ARTIFACT_SHA:raise ValueError("original ZIP digest mismatch")
    with zipfile.ZipFile(path) as z:
        names=z.namelist()
        if len(names)!=len(set(names)) or any("/" in n or n in {".",".."} for n in names):raise ValueError("unexpected artifact path")
        checks={}
        for l in z.read("SHA256SUMS").decode().splitlines():
            h,p=l.split();p=p.removeprefix("./")
            if p in checks or sha(z.read(p))!=h:raise ValueError("member checksum mismatch: "+p)
            checks[p]=h
        if set(checks)!=set(names)-{"SHA256SUMS"}:raise ValueError("incomplete member checksums")
        a=json.loads(z.read("inventory.json"));summary=json.loads(z.read("summary.json"))
        if z.read("tool-sha.txt").decode().strip()!=TOOL or a["target_commit"]!=BASE or a["target_tree"]!=git("rev-parse",BASE+"^{tree}").decode().strip():raise ValueError("artifact provenance mismatch")
        if summary["coverage"]!=a["coverage"] or a["coverage"]["historical_pins"]!={"CHANGED":84,"UNCHANGED":477}:raise ValueError("baseline coverage mismatch")
        return a,checks
def invoke(helper,items):
    data="".join(json.dumps(x,ensure_ascii=False)+"\n" for x in items)
    return [json.loads(x) for x in subprocess.check_output([str(helper)],input=data.encode()).decode().splitlines()]
def variants(e,source):
    p=e["Path"];fn=e["Function"];line=e["Line"];parts=e["Parts"]
    exprs={x["Value"] for x in parts if x["Kind"]=="expression"}
    binding={}
    for x in exprs:
        if x=="q" and fn=="MigrateC071Database":
            values=TABLES
            if not all('"'+v+'"' in source for v in values) or "q:=pq.QuoteIdentifier(table)" not in source:raise ValueError("table allowlist source drift")
            binding[x]=[quote(v) for v in values]
        elif x=="pq.QuoteIdentifier(table)" and fn=="MigrateC071Database":
            values=HEADS if line==102 else TABLES
            if not all('"'+v+'"' in source for v in values):raise ValueError("trigger table source drift")
            binding[x]=[quote(v) for v in values]
        elif x=="q" and fn in {"BindC071RuntimeRole","BindC075PrivacyRole"}:
            if "q:=pq.QuoteIdentifier(role)" not in source:raise ValueError("role quoting source drift")
            binding[x]=[quote(v) for v in ROLE_SAMPLES]
        elif x=="fn" and fn=="BindC075PrivacyRole":
            if not all('"'+v+'"' in source for v in FUNCTIONS) or 'if fn==""{return ErrC075Denied}' not in source:raise ValueError("function allowlist source drift")
            binding[x]=list(FUNCTIONS)
        elif p.endswith("_test.go") and re.fullmatch(r"pq\.QuoteIdentifier\([A-Za-z_]\w*\)",x):
            binding[x]=[quote(v) for v in ROLE_SAMPLES]
        else:raise ValueError("unadjudicated dynamic expression "+p+":"+str(line)+": "+x)
    import itertools
    keys=sorted(binding)
    out=[]
    for values in itertools.product(*(binding[k] for k in keys)):
        v=dict(zip(keys,values))
        sql="".join(x["Value"] if x["Kind"]=="literal" else v[x["Value"]] for x in parts)
        out.append({"sql_sha256":sha(sql.encode()),"node_types":parse(sql),"substitutions":v})
    return out
def sql_reconcile(a,helper):
    sources={}
    for name in TARGET_FILES:
        p="services/complianceauth/"+name;s=read(p)
        expected=next(x["sha256"] for x in a["files"] if x["path"]==p)
        if sha(s)!=expected:raise ValueError("exact source mismatch "+p)
        sources[p]=s.decode()
    expressions=invoke(helper,({"Path":p,"Source":s} for p,s in sources.items()))
    results=[]
    for e in expressions:
        checked=variants(e,sources[e["Path"]])
        results.append({"path":e["Path"],"function":e["Function"],"line":e["Line"],"fragment_hashes":sorted({sha(s.encode()) for s in e["LiteralFragments"]}),"template":e["Parts"],"variants":checked,"status":"GRAMMAR_PARSED_COMPLETE_EXPRESSION"})
    originals=[]
    for x in a["sql_ast"]:
        if x["status"]=="PARSED":continue
        hits=[i for i,y in enumerate(results) if y["path"]==x["path"] and y["line"]==x["line"] and x["source_sha256"] in y["fragment_hashes"]]
        if not hits:raise ValueError("original SQL fragment unresolved "+str(x))
        originals.append({"path":x["path"],"line":x["line"],"source_sha256":x["source_sha256"],"expression_indices":hits,"status":"RESOLVED_BY_COMPLETE_EXPRESSION_GRAMMAR_PARSE"})
    if len(originals)!=20:raise ValueError("unexpected unparsed fragment count")
    return {"original_fragments":originals,"complete_expressions":results,"variant_count":sum(len(x["variants"]) for x in results),"scope":"PostgreSQL grammar, not execution or catalog semantic validation; runtime role values represented by quoted identifiers, enumerated source-defined table/function variants."}
def closure(edges,seeds):
    rev=collections.defaultdict(set)
    for src,dst in edges:
        if src!=dst:rev[dst].add(src)
    dist={x:0 for x in seeds};parent={};q=collections.deque(sorted(seeds))
    while q:
        dst=q.popleft()
        for src in sorted(rev[dst]):
            if src not in dist:dist[src]=dist[dst]+1;parent[src]=dst;q.append(src)
    return [{"node":x,"distance":dist[x],"via":parent.get(x)} for x in sorted(dist,key=lambda x:(dist[x],x))]
def dependency_reconcile(a,helper):
    # Do not conflate all packages within Location, Search, or internal.
    module=a["module"];rows=a["files"];paths={x["path"] for x in rows}
    gofiles=[x for x in rows if x["path"].endswith(".go") and x["classification"] in {"owned","source-or-config"} and x["scan_status"]=="TEXT_SCANNED"]
    def inputs():
        for x in gofiles:
            b=read(x["path"])
            if sha(b)!=x["sha256"]:raise ValueError("exact source mismatch "+x["path"])
            yield {"Path":x["path"],"Source":b.decode(),"Owned":False}
    parsed=invoke(helper,inputs());dirs={posixpath.dirname(x["path"]) for x in gofiles}
    if len(parsed)!=len(gofiles) or any(x.get("parse_error") for x in parsed):raise ValueError("Go import AST coverage failed")
    edges=[];proven=[]
    for x in parsed:
        src=posixpath.dirname(x["path"])
        for i in x["imports"]:
            ref=i["path"]
            if ref.startswith(module+"/"):
                dst=ref[len(module)+1:]
                if dst in dirs and src!=dst:
                    edges.append((src,dst));proven.append({"source":src,"target":dst,"path":x["path"],"line":i["line"],"basis":"Go AST import"})
    # Exact endpoint consumers have already been qualified at the repository level.
    for p,marker,src,dst in (
        ("doobr/canonical_composition.py","DOOBR_COMPLIANCE_CONFIGURATION","doobr",ROOT),
        ("services/420bnb/provider_adapters.py","BNB_COMPLIANCE_AUTHORITY","services/420bnb",ROOT),
        ("location/doobrpresence/reader.go","doobr-public-presence/v2","location/doobrpresence","doobr")):
        b=read(p);expected=next(x["sha256"] for x in rows if x["path"]==p)
        if sha(b)!=expected or marker.encode() not in b:raise ValueError("boundary source mismatch "+p)
        line=b[:b.index(marker.encode())].count(b"\n")+1
        edges.append((src,dst));proven.append({"source":src,"target":dst,"path":p,"line":line,"basis":"explicit service boundary"})
    edges.append(("services/complianceauth",ROOT))
    refined=closure(edges,[ROOT]);reachable={x["node"] for x in refined}
    # Retain conservative component-level paths as impact candidates, never call them actual data consumers.
    coarse={x["component"] for x in a["reverse_static_and_declared"]}|{ROOT}
    cand=[]
    for e in a["dependency_edges"]:
        if e["grade"]!="candidate":continue
        if e["dependency"]==ROOT:
            if e["consumer"] not in {"DOOBr","420BnB"}:raise ValueError("unreviewed direct reference "+str(e))
            status="SUPPORTING_REFERENCE_TO_CONFIRMED_COMPONENT"
        elif e["dependency"] not in coarse:status="OUTSIDE_REVERSE_REACHABLE_COMPONENT_GRAPH"
        else:raise ValueError("new reachable literal import requires adjudication "+str(e))
        if e["path"] not in paths:raise ValueError("candidate missing from exact tree")
        b=read(e["path"])
        expected=next(x["sha256"] for x in rows if x["path"]==e["path"])
        if sha(b)!=expected:raise ValueError("candidate source mismatch")
        lines=b.decode().splitlines()
        if not 1<=e["line"]<=len(lines):raise ValueError("candidate line missing")
        cand.append({**e,"disposition":status,"source_line_sha256":sha(lines[e["line"]-1].encode())})
    if len(cand)!=79:raise ValueError("candidate coverage mismatch")
    # Decision 2 is the owner-approved release-gated catalogue amendment, not a live authorization.
    manifest="config/genesis-application-decision-2.json";raw=read(manifest)
    if sha(raw)!=next(x["sha256"] for x in rows if x["path"]==manifest):raise ValueError("manifest mismatch")
    doc=json.loads(raw);design=[]
    for entry in doc["entries"]:
        if "420Compliance" not in entry.get("existing_authority",""):continue
        if entry["release_enabled"] or entry["contracts_required"]:raise ValueError("unexpected authority transition")
        design.append({"name":entry["name"],"authority":entry["existing_authority"],"readiness":entry["readiness"],"release_enabled":False,"classification":"CONFIGURED_REPOSITORY_BOUNDARY" if entry["name"] in {"420BnB","DOOBr"} else "DECLARED_RELEASE_GATED_REQUIREMENT_NOT_RUNTIME_VERIFIED"})
    if {x["name"] for x in design}!={"420Grow","420BnB","DOOBr","LIFTd","420Bet"}:raise ValueError("decision 2 inventory mismatch")
    generic=[]
    for hit in a["compliance_reference_hits"]:
        if hit.get("classification")!="source-or-config" or hit.get("component") in {"DOOBr","420BnB"}:continue
        dispositions={"config/genesis-application-decision-2.json":"OWNER_AUTHORIZED_RELEASE_GATED_DECLARATIONS","genesis/svc3/travelapp/handler.go":"INFORMATIONAL_DISCLAIMER_NOT_POLICY_AUTHORITY","hz/generate/src/award-prizes.js":"GENERIC_INJECTED_ELIGIBILITY_NO_CANONICAL_BINDING","reefer-review/web/cannabis-policy-update.html":"EDITORIAL_CONTENT_NOT_SERVICE_BINDING","rideshare/scripts/verify-foundation.mjs":"FOUNDATION_VERIFICATION_REFERENCE_NOT_RUNTIME_BINDING"}
        p=hit["path"]
        if p not in dispositions:raise ValueError("unadjudicated generic runtime hit "+p)
        generic.append({**hit,"disposition":dispositions[p]})
    return {"candidate_count":len(cand),"candidates":cand,"package_import_files":len(gofiles),"refined_reverse_closure":refined,"refined_reachable_edges":[x for x in proven if x["source"] in reachable and x["target"] in reachable],"conservative_component_impact":a["reverse_static_and_declared"],"decision_2":{"path":manifest,"status":doc["status"],"entries":design},"generic_runtime_hits":generic,"nonowned_parse_issues":[{**x,"disposition":"HISTORICAL_RELEASE_SCRIPT_OUTSIDE_COMPLIANCE_SOURCE; TEXT_SCAN_COMPLETE; NO_GO_PACKAGE_EDGE_INFERRED"} for x in a["nonowned_parse_issues"]],"scope":"Exact static package reachability plus explicitly configured service boundaries; coarse component graph retained as conservative impact only. Runtime deployment bindings and release-gated catalogue integrations require their own acceptance."}
def main():
    p=argparse.ArgumentParser();p.add_argument("--zip",required=True,type=pathlib.Path);p.add_argument("--ast",required=True,type=pathlib.Path);p.add_argument("--ddl",required=True,type=pathlib.Path);p.add_argument("--out",required=True,type=pathlib.Path);a=p.parse_args()
    report,checks=artifact(a.zip)
    sql=sql_reconcile(report,a.ddl.resolve());dep=dependency_reconcile(report,a.ast.resolve())
    result={"schema":"420compliance-comp-r01-reconciliation/v1","baseline":BASE,"original_qualified_tool":TOOL,"original_zip_sha256":ARTIFACT_SHA,"original_member_checksums":checks,"coverage":report["coverage"],"sql_reconciliation":sql,"dependency_reconciliation":dep,"acceptance":{"exact_repository_scan":"PASS","historical_pins":"PASS","owned_go_ast":"PASS","physical_sql_ast":"PASS","original_dynamic_fragments":"PASS_COMPLETE_EXPRESSION_GRAMMAR","dependency_candidates":"RECONCILED","release_authorized":False,"new_contract_authorized":False},"historical_evidence":"Retain C08.6 and COMP-R02 exceptions; no production or legal authority is certified."}
    a.out.write_text(json.dumps(result,indent=2,sort_keys=True)+"\n")
    print(json.dumps({"fragments":len(sql["original_fragments"]),"dynamic_expressions":len(sql["complete_expressions"]),"grammar_variants":sql["variant_count"],"candidate_count":dep["candidate_count"],"refined_closure":dep["refined_reverse_closure"],"decision_2":dep["decision_2"]},sort_keys=True))
if __name__=="__main__":main()
