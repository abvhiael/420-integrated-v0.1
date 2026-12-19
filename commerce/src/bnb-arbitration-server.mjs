import {createServer} from 'node:https';
import {readFileSync} from 'node:fs';
import {JsonRpcProvider,FetchRequest} from 'ethers';
import {BnbArbitrationAuthority} from './bnb-arbitration.mjs';
import {arbitrationSigner,identityWalletClient,arbitrationHandler} from './bnb-arbitration-transport.mjs';

const secret=name=>{
 const path=process.env[name];
 if(!path)throw new Error('missing required configuration: '+name);
 return readFileSync(path,'utf8');
};
const config=JSON.parse(secret('ARBITRATION_CONFIG_FILE'));
if(new URL(config.rpcUrl).protocol!=='https:')throw new Error('HTTPS RPC required');
const rpcRequest=new FetchRequest(config.rpcUrl);
rpcRequest.timeout=5000;
const rpc=new JsonRpcProvider(rpcRequest,undefined,{batchMaxCount:1});
const identity=identityWalletClient({url:config.identityURL,credential:async()=>secret('ARBITRATION_IDENTITY_TOKEN_FILE').trim()});
const signer=arbitrationSigner({issuer:config.issuer,audience:config.audience,keyId:config.keyId,serviceSubject:config.serviceSubject,releaseClaims:config.releaseClaims,key:secret('ARBITRATION_SIGNING_KEY_FILE')});
const authority=new BnbArbitrationAuthority(config,{rpc,identity,signer});
const handler=arbitrationHandler(authority,secret('ARBITRATION_SERVICE_TOKEN_FILE').trim());
const server=createServer({key:secret('ARBITRATION_TLS_KEY_FILE'),cert:secret('ARBITRATION_TLS_CERT_FILE'),minVersion:'TLSv1.2'},handler);
server.requestTimeout=20000;
server.headersTimeout=10000;
server.maxHeadersCount=32;
server.listen(Number(process.env.PORT??8443),'0.0.0.0');
for(const signal of ['SIGINT','SIGTERM'])process.once(signal,()=>{server.close(()=>{rpc.destroy();process.exit(0);});});
