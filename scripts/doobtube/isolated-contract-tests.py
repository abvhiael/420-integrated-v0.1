# Copy only the selected upstream test roots and recursive imports, never the full Foundry suite.
import pathlib,re,shutil,sys
src=pathlib.Path("contracts").resolve()
dst=pathlib.Path(sys.argv[1]).resolve()
seen=set()
def copy(p):
    p=p.resolve()
    rel=p.relative_to(src)
    if p in seen:return
    seen.add(p)
    q=dst/rel
    q.parent.mkdir(parents=True,exist_ok=True)
    shutil.copyfile(p,q)
    for m in re.finditer(r'import\s+(?:[^;]*?\sfrom\s+)?["\x27]([^"\x27]+)["\x27]\s*;',p.read_text()):
        copy(p.parent/m.group(1))
for name in ["EntryPoint420","SmartAccountSignature420","RegistryIdentityNames420","MediaPhase1PayCompute420"]:
    copy(src/"test"/(name+".t.sol"))
(dst/"foundry.toml").write_text('[profile.default]\nsrc="src"\ntest="test"\nsolc_version="0.8.24"\nevm_version="cancun"\noptimizer=true\noptimizer_runs=200\nvia_ir=true\n')
print("Selected test closure:",len(seen),"files")
