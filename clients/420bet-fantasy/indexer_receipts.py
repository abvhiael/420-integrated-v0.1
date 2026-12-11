"""Read-only reconciliation of Go 420Indexer evidence against canonical RPC.

All expected events and deployment identities must originate in trusted
release configuration and canonical contract reads, never browser input.
A credit is not a withdrawal. No transaction signing or settlement authority.
"""
import json
import re
from urllib.parse import urlsplit
from urllib.request import urlopen
from web3 import Web3
from eth_abi import encode

def require(ok, message):
    if not ok:
        raise ValueError(message)

def hx(x):
    return x.lower() if isinstance(x,str) else "0x"+bytes(x).hex()

def word(x, n=32):
    require(isinstance(x,str) and re.fullmatch(r"0x[0-9a-fA-F]{"+str(n*2)+r"}",x), "invalid hex identity")
    return x.lower()

def topic(signature):
    return hx(Web3.keccak(text=signature))

def encoded(types, values):
    return hx(encode(types,values))

def address_topic(address):
    return "0x"+word(address,20)[2:].rjust(64,"0")

def event(address, signature, indexed, types, values):
    return (word(address,20), tuple([topic(signature)]+[word(x) for x in indexed]), encoded(types,values))

class IndexerReceipts:
    def __init__(self,w3,indexer_url,chain_id,genesis_hash,code_hashes):
        self.w3=w3
        u=urlsplit(indexer_url)
        require(not u.username and not u.password and not u.query and not u.fragment and
                (u.scheme=="https" or (u.scheme=="http" and u.hostname in ("localhost","127.0.0.1","::1"))),
                "Indexer requires HTTPS or isolated loopback")
        self.url=indexer_url.rstrip("/")
        self.chain_id=chain_id
        self.genesis=word(genesis_hash)
        self.codes={word(a,20):word(h) for a,h in code_hashes.items()}
        require(bool(self.codes),"approved runtime identities required")

    def read(self,path):
        with urlopen(self.url+path,timeout=10) as response:
            return json.load(response)

    def data(self,path):
        response=self.read(path)
        require(response.get("canonicalAuthority") is False,"Indexer authority marker invalid")
        return response["data"]

    def block(self,n):
        rpc=self.w3.eth.get_block(n)
        idx=self.read("/v1/blocks/"+str(n))
        require(idx["chainId"]==self.chain_id and idx["number"]==n and
                word(idx["hash"])==hx(rpc.hash),"Indexer block identity mismatch")
        return rpc,idx

    def checkpoint(self):
        require(self.w3.eth.chain_id==self.chain_id,"wrong RPC chain")
        genesis,_=self.block(0)
        require(hx(genesis.hash)==self.genesis,"wrong genesis")
        finalized=self.w3.eth.get_block("finalized")
        health=self.read("/v1/health")
        require(health.get("canonicalAuthority") is False,"invalid Indexer health authority")
        h=health["health"]
        require(h["chainId"]==self.chain_id and h["finalizedHeight"]<=h["indexedHeight"],"Indexer chain/checkpoint mismatch")
        n=min(finalized.number,h["finalizedHeight"])
        b,i=self.block(n)
        require(i["finality"]=="FINALIZED","Indexer checkpoint not finalized")
        return n,hx(b.hash)

    def runtime(self,address,n):
        address=word(address,20)
        require(address in self.codes,"unapproved event emitter")
        code=self.w3.eth.get_code(Web3.to_checksum_address(address),block_identifier=n)
        require(bool(code) and hx(Web3.keccak(code))==self.codes[address],"runtime identity mismatch")

    def verify(self,tx_hash,expected,checkpoint=None):
        """Match exact event tuples; reject duplicated, missing or substituted logs.
        An expected list is built by owner adapters from immutable canonical state.
        """
        tx_hash=word(tx_hash)
        require(bool(expected),"expected canonical events required")
        cp=checkpoint or self.checkpoint()
        require(cp==self.checkpoint(),"checkpoint changed before reconciliation")
        n,hash_=cp
        r=self.w3.eth.get_transaction_receipt(tx_hash)
        b,idx=self.block(r.blockNumber)
        require(r.status==1 and r.blockNumber<=n and idx["finality"]=="FINALIZED" and
                hx(r.blockHash)==hx(b.hash) and hx(r.transactionHash)==tx_hash,"noncanonical or unsuccessful receipt")
        tx=self.w3.eth.get_transaction(tx_hash)
        require(hx(tx.hash)==tx_hash and hx(tx.blockHash)==hx(b.hash) and
                tx.transactionIndex==r.transactionIndex and hx(b.transactions[r.transactionIndex])==tx_hash,
                "transaction inclusion mismatch")
        i=self.data("/v1/receipts/"+tx_hash)
        loc=(self.chain_id,r.blockNumber,hx(b.hash),tx_hash,r.transactionIndex)
        def location(x):
            return (x["chainId"],x["blockNumber"],word(x["blockHash"]),word(x["transactionHash"]),x["transactionIndex"])
        require(location(i)==loc and i["status"]==1,"Indexer receipt mismatch")
        canonical={}
        for log in r.logs:
            require(hx(log.blockHash)==loc[2] and hx(log.transactionHash)==tx_hash and log.transactionIndex==loc[4] and
                    log.blockNumber==loc[1] and not log.get("removed",False),"invalid canonical log location")
            key=log.logIndex
            require(key not in canonical,"duplicate RPC log")
            canonical[key]=(hx(log.address),tuple(hx(t) for t in log.topics),hx(log.data))
        indexed={}
        for log in self.data("/v1/blocks/"+str(r.blockNumber)+"/logs"):
            require(log["chainId"]==self.chain_id and log["blockNumber"]==r.blockNumber and word(log["blockHash"])==loc[2],"mixed indexed block")
            if word(log["transactionHash"])!=tx_hash:
                require(log["transactionIndex"]!=loc[4],"conflicting transaction index")
                continue
            require(location(log)==loc and log["logIndex"] not in indexed,"duplicate or displaced indexed log")
            indexed[log["logIndex"]]=(word(log["address"],20),tuple(word(t) for t in log["topics"]),hx(log["data"]))
        require(indexed==canonical,"Indexer logs differ from canonical receipt")
        matched=[]
        for e in expected:
            self.runtime(e[0],r.blockNumber)
            indices=[k for k,v in canonical.items() if v==e]
            require(len(indices)==1 and indices[0] not in matched,"missing or duplicate expected event")
            matched.append(indices[0])
        require(cp==self.checkpoint(),"checkpoint changed during reconciliation")
        return {"chainId":self.chain_id,"genesisHash":self.genesis,"finalizedHeight":n,
                "finalizedHash":hash_,"transactionHash":tx_hash,"blockHash":loc[2],
                "logIndices":matched,"canonicalAuthority":False}

    def sports_settlement(self,vault,ticket_id,tx_hash):
        cp=self.checkpoint()
        self.runtime(vault.address,cp[0])
        t=vault.functions.get(bytes.fromhex(word(ticket_id)[2:])).call(block_identifier=cp[0])
        outcome,payout,evidence,finalized_at,executor=vault.functions.settlementReceipt(bytes.fromhex(ticket_id[2:])).call(block_identifier=cp[0])
        require(2<=outcome<=7 and t[11]==outcome and finalized_at>0,"ticket not terminal")
        require(0<=payout<=t[7],"payout exceeds frozen gross")
        expected=[event(vault.address,"TicketSettlementRecorded(bytes32,bytes32,uint8,uint256,bytes32,address)",
                        [ticket_id,hx(t[1]),hx(evidence)],["uint8","uint256","address"],[outcome,payout,executor]),
                  event(vault.address,"TicketFinalized(bytes32,uint8,uint256)",[ticket_id],["uint8","uint256"],[outcome,payout])]
        result=self.verify(tx_hash,expected,cp)
        require(self.w3.eth.get_block(self.w3.eth.get_transaction_receipt(tx_hash).blockNumber).timestamp==finalized_at,"settlement timestamp mismatch")
        return dict(result,ticket=ticket_id,beneficiary=t[0],stake=t[6],credit=payout,outcome=outcome,withdrawalVerified=False)

    def fantasy_settlement(self,engine,pool_id,tx_hash):
        cp=self.checkpoint()
        self.runtime(engine.address,cp[0])
        p=engine.functions.poolOf(bytes.fromhex(word(pool_id)[2:])).call(block_identifier=cp[0])
        require(p[0]==4 and p[8]==p[9]+p[10],"pool not settled or gross allocation mismatch")
        e=event(engine.address,"PoolSettled(bytes32,bytes32,uint256,uint256)",[pool_id],
                ["bytes32","uint256","uint256"],[p[11],p[9],p[10]])
        return dict(self.verify(tx_hash,[e],cp),pool=pool_id,gross=p[8],prize=p[9],fee=p[10],withdrawalVerified=False)

    def fantasy_credit(self,engine,rankings,pool_id,entry,tx_hash):
        cp=self.checkpoint()
        self.runtime(engine.address,cp[0])
        self.runtime(rankings.address,cp[0])
        pid=bytes.fromhex(word(pool_id)[2:])
        p=engine.functions.poolOf(pid).call(block_identifier=cp[0])
        e=engine.functions.entryOf(pid,entry).call(block_identifier=cp[0])
        require(p[0] in (4,5) and e[6] and entry>0 and entry<=p[3],"entry not collected")
        require(engine.functions.rankings().call(block_identifier=cp[0]).lower()==rankings.address.lower(),"wrong ranking owner")
        amount=engine.functions.configOf(pid).call(block_identifier=cp[0])[3] if p[0]==5 else rankings.functions.payoutOf(pid,p[7],entry).call(block_identifier=cp[0])
        expected=event(engine.address,"Credited(bytes32,uint64,address,uint256)",[pool_id,encoded(["uint64"],[entry])],["address","uint256"],[e[2],amount])
        return dict(self.verify(tx_hash,[expected],cp),pool=pool_id,entry=entry,beneficiary=e[2],credit=amount,withdrawalVerified=False)

    def withdrawal(self,owner,asset,beneficiary,amount,tx_hash,*,sports=False):
        """Verify actual ERC20 delivery; aggregate withdrawal is not wager attribution."""
        cp=self.checkpoint()
        require(type(amount) is int and amount>0,"positive withdrawal required")
        self.runtime(owner,cp[0]);self.runtime(asset,cp[0])
        if sports:
            receipt=event(owner,"Withdrawal(address,address,uint256)",[address_topic(beneficiary),address_topic(asset)],["uint256"],[amount])
        else:
            receipt=event(owner,"Withdrawn(address,uint256)",[address_topic(beneficiary)],["uint256"],[amount])
        transfer=event(asset,"Transfer(address,address,uint256)",[address_topic(owner),address_topic(beneficiary)],["uint256"],[amount])
        return dict(self.verify(tx_hash,[receipt,transfer],cp),beneficiary=beneficiary,asset=asset,amount=amount,withdrawalVerified=True,aggregateWithdrawal=True)
