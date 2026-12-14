"""Exercise the actual browser crypto helpers using Node WebCrypto; no service acceptance claim."""
from pathlib import Path
import re
import subprocess

def test_device_local_encryption_and_context_binding():
    html=(Path(__file__).resolve().parents[3]/"web/bnb/index.html").read_text()
    client=re.search(r"const bnbCrypto = \(\(\) => \{[\s\S]*?\n\}\)\(\);",html).group()
    script='const crypto = require("node:crypto").webcrypto;\n'+client+"""
(async()=>{
 const a=await bnbCrypto.keyPair(), b=await bnbCrypto.keyPair();
 if(a.privateKey.extractable)throw Error("extractable private key");
 const e={device:"device-1",recipient_device:"device-2",message_id:"message-1",sender_revision:1,recipient_revision:1};
 const encrypted=await bnbCrypto.encrypt(a.privateKey,await bnbCrypto.publicKey(b),"booking-1",e,"private text");
 if(encrypted.ciphertext.includes("private text"))throw Error("plaintext leak");
 if(await bnbCrypto.decrypt(b.privateKey,await bnbCrypto.publicKey(a),"booking-1",encrypted)!=="private text")throw Error("round trip");
 for(const [scope,env] of [["booking-2",encrypted],["booking-1",{...encrypted,message_id:"message-2"}]]){
   let rejected=false;try{await bnbCrypto.decrypt(b.privateKey,await bnbCrypto.publicKey(a),scope,env);}catch{rejected=true;}
   if(!rejected)throw Error("binding bypass");
 }
})().catch(e=>{console.error(e);process.exit(1);});
"""
    subprocess.run(["node","-e",script],check=True)
