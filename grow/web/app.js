const MAX=500;
export function normalize(payload){
 if(!payload||payload.version!=="v1"||!payload.data||!Array.isArray(payload.data.items))throw Error("Invalid public source");
 const {items,empty}=payload.data;
 if(items.length>MAX||empty!==(items.length===0))throw Error("Invalid public source");
 const ids=new Set();
 return items.map(item=>{
  if(!item||typeof item.id!=="string"||!item.id.trim()||ids.has(item.id)||typeof item.name!=="string"||!item.name.trim()||typeof item.source!=="string"||!item.source.trim()||!["FARM","BUSINESS","VENUE","ATTRACTION","DISPENSARY","HOTEL","RENTAL","RESTAURANT","EVENT_LOCATION","SERVICE_PROVIDER","OTHER"].includes(item.category))throw Error("Invalid public source");
  ids.add(item.id);
  if(!["pin","area"].includes(item.kind))throw Error("Invalid public source");
  if(item.kind==="area"){
   if(item.latitude!=null||item.longitude!=null||![item.city,item.region,item.country].some(x=>typeof x==="string"&&x.trim()))throw Error("Invalid public source");
  }else if(typeof item.latitude!=="number"||typeof item.longitude!=="number"||!Number.isFinite(item.latitude)||!Number.isFinite(item.longitude)||Math.abs(item.latitude)>90||Math.abs(item.longitude)>180)throw Error("Invalid public source");
  return {id:item.id,name:item.name,source:item.source,registryRecordId:typeof item.registryRecordId==="string"?item.registryRecordId:"",category:item.category,kind:item.kind,latitude:item.kind==="pin"?item.latitude:null,longitude:item.kind==="pin"?item.longitude:null,city:typeof item.city==="string"?item.city:"",region:typeof item.region==="string"?item.region:"",country:typeof item.country==="string"?item.country:""};
 }).filter(item=>item.category==="FARM"||item.category==="BUSINESS");
}
export function configOrigin(config, pageOrigin){
 if(!config||config.enabled!==true||typeof config.locationBaseUrl!=="string"||!config.locationBaseUrl)return null;
 let url;try{url=new URL(config.locationBaseUrl)}catch{return null}
 if(url.protocol!=="https:"||url.username||url.password||url.search||url.hash||url.pathname!=="/")return null;
 if(url.origin!==pageOrigin&&!config.crossOriginApproved)return null;
 return url.origin;
}
export function filterPlaces(items,category,query){
 const needle=query.trim().toLocaleLowerCase();
 return items.filter(p=>(category==="ALL"||p.category===category)&&[p.name,p.city,p.region,p.country].some(s=>s.toLocaleLowerCase().includes(needle)));
}
export function routeURL(place){
 if(place?.kind!=="pin"||!Number.isFinite(place.latitude)||!Number.isFinite(place.longitude))return null;
 const q=encodeURIComponent(place.latitude+","+place.longitude);
 return "https://www.openstreetmap.org/?mlat="+encodeURIComponent(place.latitude)+"&mlon="+encodeURIComponent(place.longitude)+"#map=12/"+q.replace("%2C","/");
}
const MAX_DIRECTORY=10000,PAGE_SIZE=50;
const revisionOK=s=>typeof s==="string"&&/^[a-f0-9]{64}$/.test(s);
const textOK=(s,max,required=false)=>typeof s==="string"&&new TextEncoder().encode(s).length<=max&&(!required||!!s.trim())&&!/[\u0000-\u001f\u007f-\u009f]/u.test(s);
const onlyKeys=(obj,keys)=>obj&&typeof obj==="object"&&!Array.isArray(obj)&&Object.keys(obj).every(k=>keys.includes(k));
// Validate the actual versioned page, not an arbitrary private/canonical record.
export function normalizePage(payload,q){
 if(!onlyKeys(payload,["version","data"])||payload.version!=="v1"||!onlyKeys(payload.data,["items","empty","total","nextOffset","revision"]))throw Error("Invalid public page");
 const p=payload.data;
 if(!Array.isArray(p.items)||!Number.isInteger(p.total)||p.total<0||p.total>MAX_DIRECTORY||q.offset>p.total||
    !revisionOK(p.revision)||q.revision&&q.revision!==p.revision||p.items.length!==Math.min(q.limit,p.total-q.offset)||
    p.empty!==(p.items.length===0))throw Error("Invalid public page");
 const end=q.offset+p.items.length;
 if(end<p.total?p.nextOffset!==end:p.nextOffset!==undefined)throw Error("Invalid public page");
 let last="";
 const items=p.items.map(item=>{
  if(!onlyKeys(item,["id","name","category","source","registryRecordId","kind","latitude","longitude","region","city","country"])||
     !textOK(item.id,256,true)||!textOK(item.name,512,true)||!textOK(item.source,512,true)||!(item.id>last)||
     !["FARM","BUSINESS"].includes(item.category)||(q.category!=="FARM,BUSINESS"&&item.category!==q.category)||
     ["registryRecordId","city","region","country"].some(k=>item[k]!==undefined&&!textOK(item[k],256))||
     !["pin","area"].includes(item.kind))throw Error("Invalid public item");
  if(item.kind==="area"&&(Object.hasOwn(item,"latitude")||Object.hasOwn(item,"longitude")||![item.city,item.region,item.country].some(x=>x?.trim())))throw Error("Invalid public area");
  last=item.id;
  return item;
 });
 const cards=normalize({version:"v1",data:{items,empty:p.empty}});
 if(cards.length!==items.length||cards.some(c=>!`${c.name} ${c.city} ${c.region} ${c.country}`.toLowerCase().includes(q.query.trim().toLowerCase())))throw Error("Invalid public projection");
 return {items:cards,total:p.total,revision:p.revision,nextOffset:p.nextOffset};
}
// Parse a bounded body, rejecting duplicate JSON object keys before JSON.parse
// can collapse an ambiguous value. Strings are consumed using JSON's own parser.
export function parsePublicJSON(raw){
 let i=0;
 const ws=()=>{while(i<raw.length&&/\s/.test(raw[i]))i++;};
 const string=()=>{const start=i++;while(i<raw.length){if(raw[i]==="\\"){i+=2;continue;}if(raw[i++]==='"')return JSON.parse(raw.slice(start,i));}throw Error("Invalid JSON string");};
 function value(depth){
  if(depth>16)throw Error("Invalid JSON depth");ws();
  if(raw[i]==="{"){i++;ws();const seen=new Set();if(raw[i]==="}"){i++;return;}for(;;){ws();if(raw[i]!=='"')throw Error("Invalid JSON key");const key=string();if(seen.has(key))throw Error("Duplicate JSON key");seen.add(key);ws();if(raw[i++]!==":")throw Error("Invalid JSON object");value(depth+1);ws();const ch=raw[i++];if(ch==="}")return;if(ch!==",")throw Error("Invalid JSON object");}}
  if(raw[i]==="["){i++;ws();if(raw[i]==="]"){i++;return;}for(;;){value(depth+1);ws();const ch=raw[i++];if(ch==="]")return;if(ch!==",")throw Error("Invalid JSON array");}}
  if(raw[i]==='"'){string();return;}
  const start=i;while(i<raw.length&&!/[\s,}\]]/.test(raw[i]))i++;
  if(start===i)throw Error("Invalid JSON value");JSON.parse(raw.slice(start,i));
 }
 value(0);ws();if(i!==raw.length)throw Error("Trailing JSON");return JSON.parse(raw);
}
export async function loadPage(config,pageOrigin,q,fetcher=fetch,signal){
 const origin=configOrigin(config,pageOrigin);if(!origin)throw Error("Not configured");
 if(!["FARM,BUSINESS","FARM","BUSINESS"].includes(q.category)||!textOK(q.query,120)||!Number.isInteger(q.limit)||q.limit<1||q.limit>100||
    !Number.isInteger(q.offset)||q.offset<0||q.offset>MAX_DIRECTORY||q.offset&&!revisionOK(q.revision)||q.revision&&!revisionOK(q.revision))throw Error("Invalid public query");
 const params=new URLSearchParams({category:q.category,query:q.query,limit:String(q.limit),offset:String(q.offset)});
 if(q.revision)params.set("revision",q.revision);
 const timeout=AbortSignal.timeout(10000);
 const response=await fetcher(origin+"/v1/places/page?"+params,{method:"GET",headers:{Accept:"application/json"},signal:signal?AbortSignal.any([signal,timeout]):timeout,credentials:"omit",redirect:"error",cache:"no-store"});
 if(response.status===409){const e=Error("Public listings changed");e.changed=true;throw e;}
 if(!response.ok||response.headers.get("content-type")?.split(";")[0].trim().toLowerCase()!=="application/json")throw Error("Public source unavailable");
 const max=2097152;
 if(Number(response.headers.get("content-length"))>max)throw Error("Public response too large");
 let raw;
 if(response.body?.getReader){
  const reader=response.body.getReader(),chunks=[];let size=0;
  try{for(;;){const {done,value}=await reader.read();if(done)break;size+=value.byteLength;if(size>max){await reader.cancel();throw Error("Public response too large");}chunks.push(value);}}finally{reader.releaseLock();}
  const bytes=new Uint8Array(size);let at=0;for(const chunk of chunks){bytes.set(chunk,at);at+=chunk.byteLength;}raw=new TextDecoder("utf-8",{fatal:true}).decode(bytes);
 }else{raw=await response.text();if(new TextEncoder().encode(raw).length>max)throw Error("Public response too large");}
 return normalizePage(parsePublicJSON(raw),q);
}
// Compatibility helper for callers requiring the first Grow directory page.
export async function loadPlaces(config,pageOrigin,fetcher=fetch){
 return (await loadPage(config,pageOrigin,{category:"FARM,BUSINESS",query:"",limit:PAGE_SIZE,offset:0,revision:""},fetcher)).items;
}
export function boot(doc=globalThis.document,win=globalThis.window){
 if(!doc||!win)return;
 const el=id=>doc.getElementById(id);let items=[],category="ALL",mode="list",selected=null,revision="",offset=0,nextOffset,history=[],generation=0,controller=null,searchTimer,loading=false,available=false,total=0;
 const setStatus=s=>{el("status").textContent=s;};
 function detail(item){
  if(!available||!items.includes(item))return;
  const dest=el("detail");dest.replaceChildren();dest.hidden=false;
  const h=doc.createElement("h3");h.textContent=item.name;dest.append(h);
  const dl=doc.createElement("dl");
  for(const [label,value] of [["Category",item.category],["Location",[item.city,item.region,item.country].filter(Boolean).join(", ")||"Public coordinate only"],["Precision",item.kind==="pin"?"Public exact location":"Approximate region"],["Place ID",item.id],["Source",item.source],["Registry reference",item.registryRecordId||"Not provided"],["Verification","Not independently verified"]]){
   const dt=doc.createElement("dt"),dd=doc.createElement("dd");dt.textContent=label;dd.textContent=value;dl.append(dt,dd);
  }dest.append(dl);
  const url=routeURL(item);if(url){const link=doc.createElement("a");link.href=url;link.rel="noopener noreferrer";link.target="_blank";link.textContent="View public point on OpenStreetMap ↗";dest.append(link);}
  const close=doc.createElement("button");close.type="button";close.textContent="Close details";close.addEventListener("click",()=>{dest.replaceChildren();dest.hidden=true;selected=null;el("results").focus();});dest.append(close);
  dest.scrollIntoView({block:"nearest",behavior:"auto"});
 }
 function render(){
  if(loading||!available)return;
  const shown=items;const root=el("results");root.replaceChildren();root.tabIndex=-1;
  if(!shown.length){setStatus(el("search").value.trim()?"No matching public places.":"No public farm or business places returned.");return;}
  setStatus("Showing "+(offset+1)+"–"+(offset+shown.length)+" of "+total+" public places · source: 420Location");
  if(mode==="map"){
   const wrap=doc.createElement("div");wrap.className="map-panel";const note=doc.createElement("p");note.textContent="Public coordinates are plotted schematically, not on map tiles. Approximate regions appear only in the list below.";wrap.append(note);
   const frame=doc.createElement("div");frame.className="map-frame";frame.setAttribute("role","group");frame.setAttribute("aria-label","Public point map, approximate positions");
   for(const p of shown.filter(p=>p.kind==="pin")){const pin=doc.createElement("button");pin.type="button";pin.className="map-pin";pin.textContent=p.name;pin.style.left=(5+(p.longitude+180)/360*90)+"%";pin.style.top=(5+(90-p.latitude)/180*90)+"%";pin.addEventListener("click",()=>detail(p));frame.append(pin);}
   wrap.append(frame);const areas=shown.filter(p=>p.kind==="area");if(areas.length){const list=doc.createElement("ul");list.className="area-list";for(const p of areas){const li=doc.createElement("li"),button=doc.createElement("button");button.type="button";button.textContent=p.name+" — "+[p.city,p.region,p.country].filter(Boolean).join(", ");button.addEventListener("click",()=>detail(p));li.append(button);list.append(li);}wrap.append(list);}root.append(wrap);
  }else for(const p of shown){const card=doc.createElement("button");card.type="button";card.className="place";const tag=doc.createElement("small");tag.textContent=p.category+" / "+(p.kind==="pin"?"PUBLIC POINT":"APPROXIMATE REGION");const h=doc.createElement("h3");h.textContent=p.name;const geo=doc.createElement("p");geo.textContent=[p.city,p.region,p.country].filter(Boolean).join(", ")||"Public point";const source=doc.createElement("p");source.textContent="Source: "+p.source;card.append(tag,h,geo,source);card.addEventListener("click",()=>detail(p));root.append(card);}
 }
 function clear(){
  items=[];selected=null;el("detail").replaceChildren();el("detail").hidden=true;el("results").replaceChildren();
  el("previous").disabled=true;el("next").disabled=true;el("results").setAttribute("aria-busy","true");
 }
 async function refresh(reset=true){
  clearTimeout(searchTimer);
  if(reset){revision="";offset=0;history=[];}
  const seq=++generation;controller?.abort();controller=new AbortController();loading=true;available=false;clear();setStatus("Loading public places…");
  const q={category:category==="ALL"?"FARM,BUSINESS":category,query:el("search").value.trim(),limit:PAGE_SIZE,offset,revision};
  try{
   const page=await loadPage(win.GROW420_CONFIG,win.location.origin,q,win.fetch.bind(win),controller.signal);
   if(seq!==generation)return;
   items=page.items;revision=page.revision;nextOffset=page.nextOffset;total=page.total;available=true;loading=false;
   el("results").removeAttribute("aria-busy");el("connection").textContent="Public source connected";el("footerStatus").textContent="Current public projection; listings may change.";
   el("previous").disabled=history.length===0;el("next").disabled=nextOffset===undefined;render();
  }catch(err){
   if(seq!==generation)return;
   loading=false;available=false;el("results").removeAttribute("aria-busy");
   if(err.changed&&!reset){void refresh(true);return;}
   el("connection").textContent="Source unavailable";el("footerStatus").textContent="No public source is currently available.";
   setStatus("Public places are unavailable. Check the approved 420Location endpoint and try again.");
  }
 }
 el("refresh").addEventListener("click",()=>refresh(true));
 el("search").addEventListener("input",()=>{generation++;controller?.abort();loading=true;available=false;clear();setStatus("Loading public places…");clearTimeout(searchTimer);searchTimer=setTimeout(()=>refresh(true),250);});
 el("category").addEventListener("change",()=>{category=el("category").value;void refresh(true);});
 el("next").addEventListener("click",()=>{if(!available||nextOffset===undefined)return;history.push(offset);offset=nextOffset;void refresh(false);});
 el("previous").addEventListener("click",()=>{if(!available||!history.length)return;offset=history.pop();void refresh(false);});
 // Never restore a previously rendered listing from the back-forward cache.
 win.addEventListener("pagehide",()=>{generation++;controller?.abort();available=false;loading=false;clear();});
 win.addEventListener("pageshow",event=>{if(event.persisted)void refresh(true);});
 doc.addEventListener("visibilitychange",()=>{if(doc.visibilityState==="visible")void refresh(true);});
 win.setInterval(()=>{if(doc.visibilityState==="visible"&&!loading)void refresh(false);},30000);
 for(const [id,value] of [["listToggle","list"],["mapToggle","map"]])el(id).addEventListener("click",()=>{mode=value;el("listToggle").setAttribute("aria-pressed",String(mode==="list"));el("mapToggle").setAttribute("aria-pressed",String(mode==="map"));render();});
 refresh(true);
}
if(typeof document!=="undefined")boot();
