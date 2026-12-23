export const TABS=Object.freeze(["home","explore","signals","alerts","profile"]);
export const PAGES=Object.freeze({home:"Home",explore:"Explore",signals:"Signals",alerts:"Alerts",profile:"Profile",messages:"Messages",bookmarks:"Bookmarks",communities:"Communities",rewards:"Rewards",studio:"Creator Studio",settings:"Settings",safety:"Safety & reports",ecosystem:"Ecosystem",detail:"Signal detail",notfound:"Page not found"});
export const STATES=Object.freeze(["ready","loading","empty","error","offline","disconnected"]);
export const FEEDS=Object.freeze(["following","discover","latest"]);
const ID=/^[a-z0-9][a-z0-9-]{0,79}$/;
export function parseRoute(hash=""){
 const raw=String(hash).replace(/^#/,"");if(!raw||raw==="/")return {page:"home",feed:"following",query:"",id:null};
 const [path,search=""]=raw.split("?",2);const parts=path.split("/").filter(Boolean);
 const params=new URLSearchParams(search);const query=(params.get("q")||"").trim().slice(0,100);
 if(parts.length===2&&parts[0]==="signal"&&ID.test(parts[1]))return {page:"detail",feed:"following",query:"",id:parts[1]};
 const page=parts.length===1&&Object.hasOwn(PAGES,parts[0])&&parts[0]!=="detail"&&parts[0]!=="notfound"?parts[0]:"notfound";
 const feed=FEEDS.includes(params.get("feed"))?params.get("feed"):"following";
 return {page,feed,query:page==="explore"?query:"",id:null};
}
export function href(page,options={}){
 if(page==="detail"){if(!ID.test(options.id||""))throw new TypeError("invalid signal id");return "#/signal/"+options.id;}
 if(!Object.hasOwn(PAGES,page)||page==="notfound")throw new TypeError("invalid route");
 const params=new URLSearchParams();if(page==="home"&&FEEDS.includes(options.feed)&&options.feed!=="following")params.set("feed",options.feed);
 if(page==="explore"&&options.query)params.set("q",String(options.query).trim().slice(0,100));
 const tail=params.toString();return "#/"+page+(tail?"?"+tail:"");
}
export function effectiveState(selected,online){return online===false?"offline":STATES.includes(selected)?selected:"disconnected";}
export function filterPosts(posts,query){const q=String(query).trim().toLocaleLowerCase();return posts.filter(p=>!q||[p.author,p.handle,p.body,...p.tags].some(v=>v.toLocaleLowerCase().includes(q)));}
