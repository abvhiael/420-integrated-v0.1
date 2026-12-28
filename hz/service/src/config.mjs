import {readFile} from "node:fs/promises";
import {createHash} from "node:crypto";
import {isAbsolute} from "node:path";
import {pathToFileURL} from "node:url";
const spec=JSON.parse(await readFile(new URL("../../config/gca-api-interface-contracts-v1.json",import.meta.url),"utf8"));
export const dependencyIds=Object.freeze({...spec.canonicalDependencyIds});
const nonzero=(s,n)=>typeof s==="string"&&new RegExp("^0x[0-9a-f]{"+n+"}$").test(s)&&!/^0x0+$/.test(s);
const token=s=>typeof s==="string"&&/^[A-Za-z0-9._:-]{1,128}$/.test(s);
const fail=k=>{throw Error("INVALID_CONFIG:"+k)};
const number=(s,min,max,k)=>{if(!/^\d+$/.test(s??"")||!Number.isSafeInteger(Number(s))||Number(s)<min||Number(s)>max)fail(k);return Number(s)};
export function readConfig(env){
 const mode=env.HZ_ENV;if(!["production","development"].includes(mode))fail("HZ_ENV");
 const production=mode==="production";
 if(env.NODE_ENV==="production"&&!production)fail("NODE_ENV");
 const port=number(env.PORT??(production?undefined:"8080"),1,65535,"PORT");
 const host=env.HZ_HOST??(production?"0.0.0.0":"127.0.0.1");
 if(!["127.0.0.1","0.0.0.0"].includes(host)||!production&&host!=="127.0.0.1")fail("HZ_HOST");
 const chainId=number(env.HZ_CHAIN_ID,1,Number.MAX_SAFE_INTEGER,"HZ_CHAIN_ID");
 const networkId=env.HZ_NETWORK_ID;if(!token(networkId))fail("HZ_NETWORK_ID");
 const registry=env.HZ_REGISTRY_ADDRESS,serviceId=env.HZ_SERVICE_ID,commitment=env.HZ_INTERFACE_COMMITMENT;
 if(!nonzero(registry,40))fail("HZ_REGISTRY_ADDRESS");
 if(!nonzero(serviceId,64))fail("HZ_SERVICE_ID");
 if(!nonzero(commitment,64))fail("HZ_INTERFACE_COMMITMENT");
 const bindingPath=env.HZ_BINDINGS_MODULE,bindingHash=env.HZ_BINDINGS_SHA256;
 if(!bindingPath||!isAbsolute(bindingPath)||!bindingPath.endsWith(".mjs"))fail("HZ_BINDINGS_MODULE");
 if(!/^[0-9a-f]{64}$/.test(bindingHash??"")||/^0+$/.test(bindingHash))fail("HZ_BINDINGS_SHA256");
 if(production&&/(^|\/)(test|tests|fixtures|mock|mocks|dev)(\/|$)/i.test(bindingPath))fail("HZ_BINDINGS_MODULE");
 let bindings;try{bindings=JSON.parse(env.HZ_DEPENDENCIES_JSON)}catch{fail("HZ_DEPENDENCIES_JSON")}
 if(!bindings||typeof bindings!=="object"||Array.isArray(bindings)||Object.keys(bindings).length!==Object.keys(dependencyIds).length)fail("HZ_DEPENDENCIES_JSON");
 for(const [role,id] of Object.entries(dependencyIds)){
  const b=bindings[role];if(!b||b.id!==id||!token(b.ref)||!nonzero(b.commitment,64)||!Number.isSafeInteger(b.version)||b.version<1)fail("dependency:"+role);
  Object.freeze(b);
 }
 let webOrigin=null;
 if(env.HZ_WEB_ORIGIN){let u;try{u=new URL(env.HZ_WEB_ORIGIN)}catch{fail("HZ_WEB_ORIGIN")}if(u.protocol!=="https:"||u.origin!==env.HZ_WEB_ORIGIN||u.username||u.password)fail("HZ_WEB_ORIGIN");webOrigin=u.origin;}
 return Object.freeze({mode,production,port,host,chainId,networkId,registry,serviceId,commitment,bindingPath,bindingHash,dependencies:Object.freeze(bindings),webOrigin});
}
export async function loadBindings(config,canonicalReaders=Object.freeze({})){
 const bytes=await readFile(config.bindingPath);
 if(createHash("sha256").update(bytes).digest("hex")!==config.bindingHash)fail("HZ_BINDINGS_SHA256");
 // The operator owns the read-only, reviewed adapter bundle and all its imports.
 const module=await import(pathToFileURL(config.bindingPath).href);
 if(typeof module.createBindings420!=="function")fail("createBindings420");
 return module.createBindings420(config,canonicalReaders);
}
