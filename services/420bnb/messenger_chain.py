"""Read one finalized EVM snapshot. Never unlock accounts or submit server-signed transactions."""
import hashlib
import re
import json
from urllib.request import Request, build_opener, ProxyHandler
from communication_transport import need, NoRedirect, encode
from communication_binding import unique


def word(value):
    if type(value) is int:
        need(0 <= value < 2**256)
        return f"{value:064x}"
    need(isinstance(value, str) and re.fullmatch(r"0x(?:[0-9a-f]{40}|[0-9a-f]{64})", value))
    return value[2:].zfill(64)


def addr(value):
    need(len(value) == 42 and int(word(value), 16))
    return value


GRAPH = {
    "authorization": {"capabilityRegistry": "capabilities"},
    "endpoints": {"authorization": "authorization"},
    "blocks": {"authorization": "authorization"},
    "conversations": {"authorization": "authorization", "endpoints": "endpoints", "blocks": "blocks"},
    "envelopes": {"authorization": "authorization", "conversations": "conversations", "blocks": "blocks"},
    "receipts": {"authorization": "authorization", "conversations": "conversations", "envelopes": "envelopes"},
    "router": {"endpoints": "endpoints", "blocks": "blocks", "conversations": "conversations"},
}


class Chain:
    def __init__(self, config):
        self.config = config
        self.url = config["rpc"]
        need(self.url.startswith("https://"))
        self.contracts = dict(config["contracts"])
        self.http = build_opener(ProxyHandler({}), NoRedirect())
        need(int(self.rpc("eth_chainId"), 16) == config["chain_id"])
        anchor = config["checkpoint"]
        for height, expected in [(0, config["genesis_hash"]), (anchor["height"], anchor["hash"])]:
            need(self.rpc("eth_getBlockByNumber", hex(height), False)["hash"] == "0x"+expected)
        block = self.rpc("eth_getBlockByNumber", "finalized", False)
        self.checkpoint = block["hash"]
        word(self.checkpoint)
        need(int(block["number"],16) >= anchor["height"])
        self.pin = {"blockHash": self.checkpoint, "requireCanonical": True}
        need(set(self.contracts) == set(GRAPH) | {"capabilities","protocol"})
        need(len(set(self.contracts.values())) == len(self.contracts))
        for name, address in self.contracts.items():
            code = bytes.fromhex(self.rpc("eth_getCode", addr(address), self.pin)[2:])
            need(code and hashlib.sha256(code).hexdigest() == config["code_sha256"][name])
        service = self.keccak(b"420/service/messenger/v1")
        for at in (self.pin, "latest"):
            need(self.read("protocol","resolveActive(bytes32)",service,at=at) == [int(self.contracts["router"],16),config["service_version"]])
        for name, links in GRAPH.items():
            for getter, target in links.items():
                need(self.read(name, getter+"()") == [int(self.contracts[target],16)])

    def rpc(self, method, *args):
        data = encode(dict(jsonrpc="2.0", id=1, method=method, params=args))
        with self.http.open(Request(self.url, data, {"Content-Type":"application/json"}), timeout=4) as r:
            result = json.loads(r.read(1048576), object_pairs_hook=unique)
        need(result["id"] == 1 and result["jsonrpc"] == "2.0" and "error" not in result)
        return result["result"]

    @staticmethod
    def keccak(raw):
        from Crypto.Hash import keccak
        return "0x"+keccak.new(digest_bits=256,data=raw).hexdigest()

    def transaction(self, name, signature, *args):
        return {"to":self.contracts[name] if name in self.contracts else addr(name), "data":self.keccak(signature.encode())[:10]+"".join(map(word,args))}

    def read(self, name, signature, *args, at=None):
        tx = self.transaction(name, signature, *args)
        raw = self.rpc("eth_call", tx, at or self.pin)
        need(re.fullmatch(r"0x(?:[0-9a-f]{64})+", raw))
        return [int(raw[i:i+64],16) for i in range(2,len(raw),64)]

    def signer(self, message, signature):
        need(re.fullmatch(r"0x[0-9a-f]{130}", signature))
        hashed = self.keccak(b"\x19Ethereum Signed Message:\n"+str(len(message)).encode()+message)
        v = int(signature[-2:],16)
        need(v in (27,28))
        data = hashed+word(v)+signature[2:-2]
        raw = self.rpc("eth_call", {"to":"0x"+"0"*39+"1","data":data}, self.pin)
        need(re.fullmatch("0x0{24}[0-9a-f]{40}",raw))
        return addr("0x"+raw[-40:])

    def resolve_participants(self, subjects):
        from messenger_directory import participants
        return participants(subjects, self.config["chain_id"])

    def verify_account(self, account):
        """Prove CREATE2 provenance using the original owner, even after recovery."""
        factory = self.config["factory"]
        source = addr(factory["address"])
        topic = self.keccak(b"AccountCreated(address,address,address,bytes32)")
        query = dict(address=source, topics=[topic, "0x"+word(addr(account))],
                     fromBlock=hex(factory["height"]), toBlock="finalized")
        event, = self.rpc("eth_getLogs", query)
        need(event["address"] == source and event["removed"] is False)
        need(event["topics"][:2] == query["topics"])
        owner, recovery = event["topics"][2:]
        need(all(re.fullmatch("0x0{24}[a-f0-9]{40}", x) for x in (owner,recovery)))
        need(re.fullmatch("0x[a-f0-9]{64}",event["data"]))
        for at in (self.pin, "latest"):
            code = bytes.fromhex(self.rpc("eth_getCode",source,at)[2:])
            need(code and hashlib.sha256(code).hexdigest() == factory["sha256"])
            need(self.read(source,"getAddress(address,address,bytes32)",owner,recovery,
                           event["data"],at=at) == [int(account,16)])
            need(bytes.fromhex(self.rpc("eth_getCode",account,at)[2:]))
            for address in (source,account):
                need(self.read(address,"capabilityRegistry()",at=at)==[int(self.contracts["capabilities"],16)])
                need(self.read(address,"entryPoint()",at=at)==[int(addr(factory["entry_point"]),16)])

    def controller(self, principal, account, executor):
        for address in {account, executor}:
            self.verify_account(address)
        for at in (self.pin,"latest"):
            need(self.read(executor,"owner()",at=at)==[int(addr(principal),16)])
        return executor

    def authorize(self, principal, account, action):
        if principal == account:
            return
        action_id = self.keccak(("420/MESSENGER/ACTION/"+action+"/V1").encode())
        for at in (self.pin,"latest"):
            need(self.read("authorization","isAuthorized(address,address,bytes32)",
                           principal, account, action_id, at=at) == [1])

    def displaced(self, conversation, sender, row):
        """Only a different finalized commitment can displace pending ciphertext."""
        sequence=row["sequence"]
        actual,=self.read("envelopes","committedId(bytes32,address,uint64)",conversation,sender,sequence)
        expected,=self.read("envelopes","canonicalId(bytes32,address,uint64,bytes32)",
                            conversation,sender,sequence,"0x"+row["digest"])
        need(actual and expected)
        return actual!=expected

    def commitment(self, conversation, sender, row):
        sequence = row["sequence"]
        fingerprint = "0x"+row["digest"]
        mid, = self.read("envelopes","canonicalId(bytes32,address,uint64,bytes32)",
                         conversation,sender,sequence,fingerprint)
        ref = hashlib.sha256(encode([getattr(self,"storage_domain","bnb-storage/v1"),row["context"],row["actor"],row["client_id"]])).hexdigest()
        fields = self.read("envelopes","envelope(bytes32)",mid)
        need(fields[:5] == [conversation,int(sender,16),sequence,int(fingerprint,16),int(ref,16)]
             and len(fields)==7 and fields[5]>0 and fields[6]==1)
        return dict(canonical_id="0x"+word(mid), checkpoint=self.checkpoint,
                    sequence=sequence, digest=row["digest"])
