import {lstatSync,readFileSync} from 'node:fs';
import {createServer} from 'node:http';
import {createHash,timingSafeEqual} from 'node:crypto';
import {createDatabasePool} from './postgres-store.mjs';
import {createProviderClient} from './runtime-provider.mjs';
import {createCanonicalMessengerWitness} from './canonical-messenger-witness.mjs';
import {createLiftdMessengerOwner,createMessengerWalletDirectory} from './messenger-transport-owner.mjs';
const fail=()=>{throw Error('MESSENGER_CONFIGURATION_REQUIRED')};
const path=process.env.LIFTD_MESSENGER_CONFIG_FILE;
if(!path||!/^\/run\/secrets\/[A-Za-z0-9_-]+$/.test(path))fail();const st=lstatSync(path);if(!st.isFile()||(st.mode&0o077)!==0||st.size>262144)fail();
const c=JSON.parse(readFileSync(path,'utf8'));
const db=(url,ca)=>{const u=new URL(url);if(!['postgres:','postgresql:'].includes(u.protocol)||[...u.searchParams.keys()].some(k=>k!=='sslmode'))fail();u.searchParams.delete('sslmode');return createDatabasePool({connectionString:u.href,ssl:{rejectUnauthorized:true,...(ca?{ca}:{})},enableChannelBinding:true,statement_timeout:10000,idle_in_transaction_session_timeout:15000})};
if(typeof c.credential!=='string'||! /^[A-Za-z0-9_-]{43}$/.test(c.credential)||!Number.isSafeInteger(c.port)||c.port<1024||c.port>65535)fail();
const pool=db(c.databaseUrl,c.databaseCa),identity=db(c.identityDatabaseUrl,c.identityDatabaseCa);
const membership=createProviderClient(c.membership,{media:'application/json'}),wallet=createProviderClient(c.walletExecution,{media:'application/json'}),witness=createCanonicalMessengerWitness(c.chain);
const owner=createLiftdMessengerOwner({pool,witness,resolveMembership:membership.call,resolveWallets:createMessengerWalletDirectory(identity,c.chain.chainId),executeWallet:wallet.call,privateKey:c.privateKey,capabilityKey:c.capabilityKey});
const ready=async()=>{try{await pool.query('SELECT row_id FROM liftd_messenger.messages LIMIT 0');await identity.query('SELECT account_id FROM account420.app_subjects LIMIT 0');return await witness.ready()&&await membership.ready()&&await wallet.ready()}catch{return false}};
if(!await ready())fail();
const hash=x=>createHash('sha256').update(x).digest();
const server=createServer({maxHeaderSize:8192},async(req,res)=>{const send=(status,b)=>{res.writeHead(status,{'content-type':'application/json','cache-control':'no-store','connection':'close'});res.end(JSON.stringify(b))};try{
 if(req.headers.origin||req.headers.cookie||!timingSafeEqual(hash(req.headers.authorization??''),hash('Bearer '+c.credential)))return send(403,{error:'DENIED'});
 if(req.url==='/internal/ready'&&req.method==='GET'){const ok=await ready();return send(ok?200:503,{ready:ok})}
 const operation={'/v1/liftd/messenger/grant':'grant','/v1/liftd/messenger/read':'read','/v1/liftd/messenger/send':'send'}[req.url];if(!operation||req.method!=='POST'||req.headers['content-type']!=='application/json')return send(404,{error:'DENIED'});
 let n=0,parts=[];for await(const p of req){n+=p.length;if(n>65536)return send(413,{error:'TOO_LARGE'});parts.push(p)}const request=JSON.parse(Buffer.concat(parts).toString('utf8'));if(request.operation!==operation)return send(400,{error:'DENIED'});
 return send(200,await owner.handle(request));
 }catch(e){return send(e?.status===403?403:e?.status===409?409:503,{error:'MESSENGER_UNAVAILABLE'})}});
server.requestTimeout=20000;server.headersTimeout=5000;server.maxConnections=16;server.listen(c.port,'127.0.0.1');const stop=()=>server.close(()=>void Promise.all([pool.end(),identity.end()]));process.once('SIGTERM',stop);process.once('SIGINT',stop);
