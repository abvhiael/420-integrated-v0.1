#!/usr/bin/env python3
import hashlib
import json
import os
import pathlib
import subprocess
import tempfile
import unittest
import inventory

HELPER=pathlib.Path(os.environ["COMP_INVENTORY_HELPER"]).resolve()
class InventoryTests(unittest.TestCase):
    def test_exact_tree_ast_sql_and_reverse_closure(self):
        with tempfile.TemporaryDirectory() as tmp:
            repo=pathlib.Path(tmp)
            def run(*args):return subprocess.check_output(["git","-C",tmp,*args]).decode().strip()
            def write(p,s):
                f=repo/p;f.parent.mkdir(parents=True,exist_ok=True);f.write_text(s,encoding="utf-8")
            run("init","-q");run("config","user.email","fixture@example.invalid");run("config","user.name","Fixture")
            write("go.mod","module example.test/fixture\n\ngo 1.23\n")
            source='package complianceauth\n type Request struct { ID string '+chr(96)+'json:"id"'+chr(96)+' }\n type Authority interface { Approve(Request) error }\n func (r Request) Valid() bool { return r.ID!="" }\n const schema = "CREATE TABLE example (id text PRIMARY KEY);"\n const route="/api/v1/evaluate"\n'
            write("services/complianceauth/a.go",source)
            write("services/complianceauth/a_test.go","package complianceauth\nfunc TestFixture() {}\n")
            write("services/complianceauth/migrations/001.sql","CREATE TABLE other (id bigint PRIMARY KEY);")
            write("doobr/runtime.go",'package doobr\nimport _ "example.test/fixture/services/complianceauth"\n')
            write("location/reader.go",'package location\nimport _ "example.test/fixture/doobr"\n')
            write("search/reader.py","import location.reader\n")
            write("location/reader.py","pass\n")
            write("hz/eligibility.js","const compliance = x => x;\n")
            write("docs/example.md","420Compliance informational reference\n")
            write("services/420bnb/provider.py",'KEY="BNB_COMPLIANCE_AUTHORITY"\n')
            write(inventory.PIN_FILE,json.dumps({"source_sha256":{"services/complianceauth/a.go":hashlib.sha256(source.encode()).hexdigest(),"go.mod":"0"*64}}))
            run("add",".");run("commit","-qm","fixture");sha=run("rev-parse","HEAD")
            write("doobr/runtime.go","not valid Go")
            write("untracked.py","420Compliance")
            a=inventory.scan(repo,sha,HELPER,expected_pins=2)
            b=inventory.scan(repo,sha,HELPER,expected_pins=2)
            self.assertEqual(a,b)
            self.assertEqual(a["coverage"]["historical_pins"],{"UNCHANGED":1,"CHANGED":1})
            self.assertEqual(a["coverage"]["owned_go"],2)
            self.assertEqual(a["coverage"]["physical_migrations"],1)
            self.assertEqual(a["coverage"]["interfaces"],1)
            self.assertEqual(a["coverage"]["structs"],1)
            types=a["go_ast"][0]["types"]
            self.assertEqual(next(t for t in types if t["kind"]=="interface")["members"][0]["names"],["Approve"])
            self.assertEqual(next(t for t in types if t["kind"]=="struct")["fields"][0]["tag"],'json:"id"')
            self.assertTrue(any(x["status"]=="PARSED" and x["kind"]=="go_ast_string" for x in a["sql_ast"]))
            self.assertEqual({x["component"]:x["distance"] for x in a["reverse_static_and_declared"]},{"DOOBr":1,"420BnB":1,"420Location":2,"420Search":3})
            self.assertFalse(any(x["path"]=="untracked.py" for x in a["files"]))
            self.assertFalse(any(x["component"]=="hz" for x in a["reverse_including_candidates"]))
            self.assertTrue(any(x["path"]=="hz/eligibility.js" for x in a["compliance_reference_hits"]))
            self.assertTrue(all(x.get("sha256") for x in a["files"] if x["type"]=="blob"))
            with self.assertRaises(ValueError):inventory.scan(repo,"HEAD",HELPER)
    def test_invalid_sql_fails_physical_migration(self):
        with self.assertRaises(ValueError):inventory.schema_ast("CREATE TABLE ;",True)
        self.assertEqual(inventory.schema_ast("CREATE TABLE ;")["status"],"UNPARSED_FRAGMENT_OR_INVALID")
    def test_closure_cycle_and_separation(self):
        self.assertEqual(inventory.closure([("a",inventory.ROOT),("b","a"),("a","b")]),[{"component":"a","distance":1,"via":inventory.ROOT},{"component":"b","distance":2,"via":"a"}])
if __name__=="__main__":unittest.main()
