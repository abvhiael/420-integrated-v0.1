import {el} from "./shell-components.mjs";
const app="0xbaa55560f546f2fb83b8d92bd9df630a75fce2fe341168e37035fe2cf9846005",hash=/^0x[0-9a-f]{64}$/,address=/^0x[0-9a-f]{40}$/;
export function approvedCatalogueLink(v){
 if(v?.Active!==true||v.ServiceID!==app||v.ComponentType!==2||!Number.isSafeInteger(v.Version)||v.Version<1||!address.test(v.Implementation)||!hash.test(v.FinalizedHash))return null;
 try{const u=new URL(v.AppStoreURL);return u.protocol==="https:"&&!u.username&&!u.password&&!u.search&&u.pathname==="/"&&u.hash==="#/app/"+app?u.href:null;}catch{return null;}
}
export function mountEcosystem(root){
 const d=root.ownerDocument,area=el(d,"section","state-panel"),status=el(d,"p"),result=el(d,"div");area.append(status,result);root.append(area);let alive=true,epoch=0,controller;
 const current=()=>alive&&navigator.onLine&&d.visibilityState==="visible"&&root.contains(area);
 const clear=()=>{epoch++;controller?.abort();result.replaceChildren();status.textContent="Registry or catalogue verification unavailable.";};
 const load=async()=>{clear();if(!current())return;const n=epoch;controller=new AbortController();try{
  const response=await fetch("/api/v1/ecosystem",{credentials:"same-origin",cache:"no-store",redirect:"error",signal:controller.signal,headers:{Accept:"application/json"}});if(!response.ok)throw Error("Registry unavailable");const v=await response.json();if(!current()||n!==epoch)return;
  if(v.Active!==true||v.ServiceID!==app||!hash.test(v.FinalizedHash)||!address.test(v.Implementation)||!Number.isSafeInteger(v.Version)||v.Version<1)throw Error("Release unavailable");
  status.textContent="Registered application · finalized Registry verification";
  result.append(el(d,"p","","Release version "+v.Version),el(d,"p","","Implementation "+v.Implementation),el(d,"p","","Finalized block "+v.FinalizedBlock),el(d,"p","","Registry hash "+v.FinalizedHash));
  const url=approvedCatalogueLink(v);if(url){const a=el(d,"a","primary-link","Open 420AppStore listing");a.href=url;a.rel="noopener noreferrer";result.append(a);}else result.append(el(d,"p","","AppStore unavailable. Direct social access remains independent."));
  result.append(el(d,"p","","AppStore discovery does not authorize transactions. 420Wallet retains approval and signing authority."));
 }catch{if(current()&&n===epoch)clear();}};
 const refresh=el(d,"button","ss-button","Refresh verified release");refresh.type="button";refresh.onclick=load;area.append(refresh);
 const changed=()=>{if(current())load();else clear();};window.addEventListener("offline",changed);window.addEventListener("online",changed);d.addEventListener("visibilitychange",changed);load();
 return()=>{alive=false;clear();window.removeEventListener("offline",changed);window.removeEventListener("online",changed);d.removeEventListener("visibilitychange",changed);area.remove();};
}

export async function verifyEcosystemTransaction(kind,record,expected){
 if(!["payment","reward","attention"].includes(kind)||!hash.test(record)||!hash.test(expected))throw Error("Invalid transaction reference");
 const q=new URLSearchParams({kind,record}),r=await fetch("/api/v1/ecosystem/transaction?"+q,{credentials:"same-origin",cache:"no-store",redirect:"error",headers:{Accept:"application/json"}});
 if(!r.ok)throw Error("Transaction verification unavailable");
 const v=await r.json();if(v.Kind!==kind||v.Record!==record||v.Hash!==expected||v.CanonicalReceipt!==true||!hash.test(v.BlockHash)||!/^0x(?:0|[1-9a-f][0-9a-f]*)$/.test(v.BlockNumber)||typeof v.IndexerVerified!=="boolean"||typeof v.ExplorerVerified!=="boolean")throw Error("Unverified receipt");
 return "Finalized canonical receipt · 420Indexer "+(v.IndexerVerified?"verified":"unavailable or inconsistent")+" · 420Explorer "+(v.ExplorerVerified?"verified":"unavailable or inconsistent");
}
