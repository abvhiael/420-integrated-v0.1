#!/usr/bin/env python3
"""Exact-checkout source inventory. No execution of application code."""
import argparse
import ast
import hashlib
import json
import pathlib
import importlib.util
import posixpath
import subprocess
import sys
from html.parser import HTMLParser

ROOT = pathlib.Path(__file__).resolve().parents[2]
def git(*args):
    return subprocess.check_output(["git", "-C", str(ROOT), *args])
def py_inventory(source):
    tree = ast.parse(source)
    symbols, imports, routes, identifiers, endpoints = [], [], [], {}, []
    class Visit(ast.NodeVisitor):
        def __init__(self):
            self.scope = []
        def symbol(self, node, kind):
            symbols.append({"name": ".".join(self.scope + [node.name]), "kind": kind, "line": node.lineno})
            self.scope.append(node.name)
            self.generic_visit(node)
            self.scope.pop()
        def visit_ClassDef(self, node): self.symbol(node, "class")
        def visit_FunctionDef(self, node): self.symbol(node, "function")
        def visit_AsyncFunctionDef(self, node): self.symbol(node, "async_function")
        def visit_Import(self, node):
            imports.extend({"module": a.name, "line": node.lineno} for a in node.names)
        def visit_ImportFrom(self, node):
            imports.append({"module": "." * node.level + (node.module or ""), "names": [a.name for a in node.names], "line": node.lineno})
        def visit_Name(self, node):
            identifiers[node.id] = identifiers.get(node.id, 0) + 1
        def visit_Attribute(self, node):
            identifiers[node.attr] = identifiers.get(node.attr, 0) + 1
            self.generic_visit(node)
        def visit_If(self, node):
            path, method = None, None
            for c in ast.walk(node.test):
                if not isinstance(c, ast.Compare) or len(c.comparators) != 1:
                    continue
                v = c.comparators[0]
                if not isinstance(c.left, ast.Attribute) or not isinstance(v, ast.Constant) or not isinstance(v.value, str):
                    continue
                if c.left.attr == "path" and v.value.startswith("/v1/"):
                    path = v.value
                if c.left.attr == "method" and v.value in {"GET","POST","PUT","PATCH","DELETE"}:
                    method = v.value
            if path and method:
                endpoints.append({"path": path, "method": method, "line": node.lineno})
            self.generic_visit(node)
        def visit_Constant(self, node):
            if isinstance(node.value, str) and node.value.startswith("/v1/"):
                routes.append({"path": node.value, "line": node.lineno})
    Visit().visit(tree)
    return {"symbols": symbols, "imports": imports, "route_literals": routes, "endpoints": endpoints, "identifiers": identifiers}

class HTML(HTMLParser):
    def __init__(self):
        super().__init__()
        self.references = []
    def handle_starttag(self, tag, attrs):
        for key, value in attrs:
            if key in ("src", "href", "data-route", "data-view") and value:
                self.references.append({"tag": tag, "attribute": key, "value": value, "line": self.getpos()[0]})

def main():
    p = argparse.ArgumentParser()
    p.add_argument("--expected-sha", required=True)
    p.add_argument("--acorn", required=True, help="Path to pinned Acorn 8.15.0 entry point")
    p.add_argument("--output", required=True, type=pathlib.Path)
    a = p.parse_args()
    head = git("rev-parse", "HEAD").decode().strip()
    if head != a.expected_sha or git("status", "--porcelain", "--untracked-files=no"):
        raise SystemExit("Exact clean checkout required")
    tracked = [x.decode() for x in git("ls-files", "-z").split(b"\0") if x]
    items, reverse, edges, parse_errors = [], [], [], []
    app = [x for x in tracked if x.startswith("doobtube/")]
    if not app:
        raise SystemExit("DoobTube checkout missing")
    def analyze(path, data):
        ext = pathlib.PurePosixPath(path).suffix
        if ext == ".py":
            return py_inventory(data.decode())
        if ext in (".js", ".mjs", ".cjs"):
            return json.loads(subprocess.check_output(["node", str(ROOT / "scripts/doobtube/inventory-js.cjs"), a.acorn, path], input=data))
        if ext == ".html":
            h = HTML(); h.feed(data.decode()); return {"references": h.references}
        return {}
    for path in app:
        data = (ROOT / path).read_bytes()
        items.append({"path": path, "bytes": len(data), "sha256": hashlib.sha256(data).hexdigest(), **analyze(path,data)})
    module_files = {}
    for path in app:
        if path.endswith(".py"):
            mod = path[:-3].replace("/", ".")
            if mod.endswith(".__init__"):
                mod = mod[:-9]
            module_files[mod] = path
    for item in items:
        path = item["path"]
        for imp in item.get("imports", []):
            mod = imp["module"]
            target = None
            if path.endswith(".py"):
                if mod.startswith("."):
                    package = path.rsplit("/", 1)[0].replace("/", ".")
                    mod = importlib.util.resolve_name(mod, package)
                target = module_files.get(mod)
                if target is None:
                    for name in imp.get("names", []):
                        candidate = module_files.get(mod+"."+name)
                        if candidate:
                            edges.append({"from":path,"to":candidate,"line":imp["line"],"kind":"python_import"})
                kind = "python_import" if target else ("stdlib" if mod.split(".")[0] in sys.stdlib_module_names else "external_or_unresolved")
            else:
                if mod.startswith("."):
                    base = posixpath.normpath(posixpath.join(posixpath.dirname(path),mod))
                    target = next((x for x in (base,base+".js",base+".mjs",base+"/index.js") if x in app),None)
                kind = "javascript_import" if target else ("node_builtin" if mod.startswith("node:") else "external_or_unresolved")
            edges.append({"from":path,"to":target or mod,"line":imp["line"],"kind":kind})
    reverse_internal = {}
    for edge in edges:
        if edge["to"] in app:
            reverse_internal.setdefault(edge["to"],[]).append({"from":edge["from"],"line":edge["line"]})
    # Git grep is a candidate selector, not a claim of a parsed dependency.
    result = subprocess.run(["git","-C",str(ROOT),"grep","-I","-l","-z","-i","-e","doobtube","--","*.py","*.js","*.mjs","*.cjs","*.go","*.json","*.yml","*.yaml",":(exclude)qualification/**",":(exclude)docs/**"],capture_output=True)
    if result.returncode not in (0,1):
        raise RuntimeError(result.stderr.decode())
    for path in (x.decode() for x in result.stdout.split(b"\0") if x):
        if path.startswith("doobtube/"): continue
        data = (ROOT/path).read_bytes()
        ext = pathlib.PurePosixPath(path).suffix
        if ext in (".py",".js",".mjs",".cjs"):
            try:
                parsed = analyze(path,data)
            except (SyntaxError, UnicodeDecodeError, subprocess.CalledProcessError) as exc:
                parse_errors.append({"path":path,"error":type(exc).__name__})
                reverse.append({"path":path,"classification":"UNPARSED_REFERENCE_REQUIRES_REVIEW"})
                continue
            matches = [x for x in parsed.get("imports",[]) if "doobtube" in json.dumps(x).lower()]
            reverse.append({"path":path,"classification":"AST_IMPORT" if matches else "TEXT_REFERENCE","imports":matches})
        else:
            reverse.append({"path":path,"classification":"TEXT_REFERENCE_REQUIRES_INTERFACE_REVIEW"})
    payload = {"schema":"doobtube-source-inventory-v1","source_sha":head,"files":items,"reverse_references":reverse,"internal_and_external_import_edges":edges,"internal_reverse_edges":reverse_internal,"external_parse_errors":parse_errors,
               "limitations":["Text references are not proven runtime dependencies.","Dynamic calls and reachability require independent runtime review.","Go/configuration candidates are not claimed as AST-validated."]}
    a.output.write_text(json.dumps(payload,indent=2,sort_keys=True)+"\n")
    print(f"Inventoried {len(items)} tracked application files and {len(reverse)} reverse-reference candidates")
if __name__ == "__main__":
    main()
