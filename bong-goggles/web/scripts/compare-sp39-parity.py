#!/usr/bin/env python3
"""Compare every emitted fixture result without dropping, sorting or normalizing array values."""
import hashlib
import json
import sys
from collections import Counter
from pathlib import Path

def load(path):
    def no_duplicates(pairs):
        d = {}
        for k, v in pairs:
            if k in d:
                raise ValueError(f"duplicate JSON key: {k}")
            d[k] = v
        return d
    return json.loads(Path(path).read_text(), object_pairs_hook=no_duplicates,
                      parse_constant=lambda s: (_ for _ in ()).throw(ValueError(s)))

def canonical(value):
    return json.dumps(value, sort_keys=True, separators=(",", ":"), ensure_ascii=True,
                      allow_nan=False).encode()

def difference(a, b, path=""):
    if type(a) is not type(b):
        return f"{path}: type {type(a).__name__} != {type(b).__name__}"
    if isinstance(a, dict):
        if a.keys() != b.keys():
            return f"{path}: fields {sorted(a.keys()-b.keys())} / {sorted(b.keys()-a.keys())}"
        for k in sorted(a):
            if canonical(a[k]) != canonical(b[k]):
                return difference(a[k], b[k], path+"/"+k)
    elif isinstance(a, list):
        if len(a) != len(b):
            return f"{path}: array length {len(a)} != {len(b)}"
        for i, (x, y) in enumerate(zip(a,b)):
            if canonical(x) != canonical(y):
                return difference(x,y,path+"/"+str(i))
    else:
        return f"{path}: {a!r} != {b!r}"
    return f"{path}: unequal"

def main():
    if len(sys.argv) != 5:
        raise SystemExit("usage: compare-sp39-parity.py FIXTURE_DIR JS_JSON GO_JSON REPORT_JSON")
    root, js_path, go_path, report_path = map(Path, sys.argv[1:])
    f = load(root/"spades-v1-parity-vectors.json")
    corpus_names = ["spades-v1-vectors.json","spades-v1-deal-vectors.json",
        "spades-v1-bidding-vectors.json","spades-v1-trick-vectors.json",
        "spades-v1-score-vectors.json","spades-v1-nil-vectors.json",
        "spades-v1-match-vectors.json"]
    if f["corpora"] != corpus_names or f["ruleset"] != "partnership-spades-bonggoggles-v1" or f["revision"] != "1.0.0":
        raise ValueError("unexpected fixture contract")
    r,d,b,t,s,n,m = [load(root/name) for name in corpus_names]
    expected = {"deck/inventory", "exhaustive/ordinary", "exhaustive/nil"}
    def add(prefix, count):
        for i in range(count):
            key = f"{prefix}/{i}"
            if key in expected:
                raise ValueError(f"duplicate expected key {key}")
            expected.add(key)
    add("deck/ordered",len(d["ordered"]))
    add("deck/seed",len(d["seeded"]))
    add("deck/entropy",len(d["rejection"]))
    for i, row in enumerate(d["seeded"]):
        add(f"deck/rotation/{i}",len(row["rotations"]))
    for i,row in enumerate(b["cases"]):
        add(f"bid/{i}",len(row["steps"]))
    add("legal",len(r["legalPlay"]))
    add("winner",len(r["trick"]))
    for i,row in enumerate(t["cases"]):
        add(f"trick/{i}",len(row["steps"]))
    add("score",len(r["scoring"])+len(s["examples"])+len(n["examples"]))
    for i,rows in enumerate([s["sequence"]]+[x["rows"] for x in n["sequences"]]):
        add(f"settle/{i}",len(rows))
    add("match-winner",len(r["match"]))
    for i,fixture in enumerate([m,f["additionalMatch"]]):
        rows=fixture["rows"]
        if not rows or rows[-1]["phase"]!="match-complete" or any(x["phase"]!="hand-complete" for x in rows[:-1]):
            raise ValueError("not a complete match fixture")
        add(f"match/{i}",57*len(rows))
    for x in f["invalid"]:
        key="invalid/"+x["id"]
        if key in expected or x["expected"]!="rejected":
            raise ValueError("invalid rejection fixture")
        expected.add(key)
    js, go = load(js_path),load(go_path)
    for name,data in [("JavaScript",js),("Go",go)]:
        if not isinstance(data,dict) or data.keys()!=expected:
            raise ValueError(f"{name} missing {sorted(expected-data.keys())[:20]}, unexpected {sorted(data.keys()-expected)[:20]}")
    mismatches=[]
    for key in sorted(expected):
        if canonical(js[key]) != canonical(go[key]):
            mismatches.append({"record":key,"difference":difference(js[key],go[key])})
    counts=Counter(key.split("/")[0] for key in expected)
    for name,count in [("ordinary",s["ordinaryExhaustiveCount"]),("nil",n["exhaustiveCount"])]:
        for data in (js,go):
            value=data["exhaustive/"+name]
            if value["count"]!=count or len(value["sha256"])!=64 or any(c not in "0123456789abcdef" for c in value["sha256"]):
                raise ValueError("invalid exhaustive evidence")
    for case in f["invalid"]:
        key="invalid/"+case["id"]
        if js[key]!=case["expected"] or go[key]!=case["expected"]:
            raise ValueError(f"negative fixture not rejected: {key}")
    report={"ruleset":f["ruleset"],"revision":f["revision"],"status":"PASS" if not mismatches else "FAIL",
            "records":len(expected),"matched":len(expected)-len(mismatches),"categories":dict(sorted(counts.items())),
            "exhaustive":{name:{"javascript":js["exhaustive/"+name],"go":go["exhaustive/"+name]} for name in ("ordinary","nil")},
            "completeMatches":[{"seed":x["seed"],"hands":len(x["rows"]),"finalScores":x["rows"][-1]["scores"],"winnerTeam":x["rows"][-1]["winnerTeam"]} for x in (m,f["additionalMatch"])],
            "fixtureSHA256":{name:hashlib.sha256((root/name).read_bytes()).hexdigest() for name in corpus_names+["spades-v1-parity-vectors.json"]},
            "javascriptCanonicalSHA256":hashlib.sha256(canonical(js)).hexdigest(),"goCanonicalSHA256":hashlib.sha256(canonical(go)).hexdigest(),
            "mismatches":mismatches[:100]}
    report_path.write_text(json.dumps(report,indent=2)+"\n")
    print(json.dumps({k:v for k,v in report.items() if k!="fixtureSHA256"},indent=2))
    if mismatches:
        raise SystemExit(1)
if __name__=="__main__":
    main()
