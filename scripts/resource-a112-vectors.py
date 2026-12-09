"""Generate independent ABI vectors with Foundry cast for Go qualification."""
import json
import subprocess
from pathlib import Path

def cast(*args):
    return subprocess.check_output(["cast", *args], text=True).strip()

def hashabi(signature, *args):
    return cast("keccak", cast("abi-encode", signature, *map(str,args)))

a = "0x" + "11"*20
r = "0x" + "22"*20
i = "0x" + "33"*32
service = cast("keccak", "420/RESOURCE/SERVICE/STORE/V1")
component = cast("keccak", "420/RESOURCE/COMPONENT/V1")
action = cast("keccak", "420/RESOURCE/ACTION/SETTLE/V1")
scope = hashabi("f(string,bytes32)", "420/RESOURCE/SESSION/SCOPE/V1", i)
vectors = {
    "offer": hashabi("f(bytes32,bytes32,bytes32,bytes32,uint128,uint128,bytes32,uint64)", cast("keccak", "420/RESOURCE/OFFER/IDENTITY/V1"), i,i,service,2,3,i,1234),
    "receipt": hashabi("f(string,uint256,address,bytes32,uint128,bytes32)", "420/RESOURCE/RECEIPT/V1",42001,r,i,3,i),
    "session": hashabi("f(string,uint256,address,address,bytes32,uint256)", "420/RESOURCE/SESSION/V1",42001,r,a,i,7),
    "grant": cast("calldata","createGrant(bytes32,address,bytes32,bytes32,bytes32,uint256,uint256,uint64,uint64,uint64)",i,a,component,action,scope,"42","0","0","0","0"),
    "maxSpend": str(((1<<128)-1)**2)
}
fixture = Path("sdk/storage420/testdata/a112-generated.json")
if json.loads(fixture.read_text()) != vectors:
    raise SystemExit("Committed ABI vectors differ from Foundry output")
