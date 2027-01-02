// Presentation-only navigation. All authority remains with the existing API.
const routes=["entry","discovery","matches","messages","notifications","profile","settings","safety","premium"];
export function createShell(doc=document,win=window){
  let access={signedIn:false,eligible:false,active:false},route="entry",ready=false;
  const byId=id=>doc.getElementById(id);
  const allowed=id=>id==="entry"||(access.signedIn&&(["settings","safety","notifications"].includes(id)||(access.eligible&&id==="profile")||(access.eligible&&access.active&&["discovery","matches","messages","premium"].includes(id))));
  const links=[...doc.querySelectorAll("[data-route]")];
  function sync(){
    for(const link of links){const id=link.dataset.route;link.hidden=!allowed(id);if(id===route)link.setAttribute("aria-current","page");else link.removeAttribute("aria-current")}
    for(const id of routes){const screen=byId(id);screen.hidden=id!==route;screen.inert=id!==route}
    byId("check-session").hidden=!access.signedIn;byId("check-eligibility").hidden=!access.signedIn;
    byId("connect-session").textContent=access.signedIn?"Renew wallet session":"Sign in with 420Wallet";
    byId("connection-state").textContent=win.navigator.onLine===false?"Offline":access.signedIn?"Signed in":ready?"Signed out":"Connecting…";
  }
  function go(id,{focus=true,load=true,replace=false}={}){
    if(!routes.includes(id)||!allowed(id))id="entry";
    const changed=id!==route;route=id;sync();
    if(win.location.hash!=="#"+id){const method=replace?"replaceState":"pushState";win.history[method](null,"","#"+id)}
    if(changed&&focus){byId(id+"-title")?.focus({preventScroll:true});win.scrollTo(0,0);doc.querySelector("#app-nav [data-route="+id+"]")?.scrollIntoView({block:"nearest",inline:"nearest"})}
    if(changed)doc.dispatchEvent(new CustomEvent("pb-route",{detail:{route:id,load}}));
    return route;
  }
  for(const link of links)link.addEventListener("click",e=>{e.preventDefault();go(link.dataset.route)});
  doc.querySelector(".skip-link").addEventListener("click",e=>{e.preventDefault();byId("main").focus();byId("main").scrollIntoView({block:"start"})});
  win.addEventListener("hashchange",()=>go(win.location.hash.slice(1),{replace:true}));
  win.addEventListener("popstate",()=>go(win.location.hash.slice(1),{replace:true}));
  byId("close-peer").addEventListener("click",()=>byId("peer-dialog").close());
  byId("peer-dialog").addEventListener("close",()=>byId("peer-preview").replaceChildren());
  const clearOverlay=()=>{const d=byId("peer-dialog");if(d.open)d.close();byId("peer-preview").replaceChildren()};
  sync();
  return {go,route:()=>route,allowed,clearOverlay,setAccess(next){access={...access,...next};ready=true;if(!allowed(route))go("entry",{focus:false,load:false,replace:true});else sync()},feedback(message,error=false){const el=byId(error?"app-error":"app-feedback");byId(error?"app-feedback":"app-error").hidden=true;el.textContent=String(message||"");el.hidden=!message},busy(on){byId("main").setAttribute("aria-busy",String(on));byId("runtime-status").textContent=on?"Working…":""},unread(count){const el=byId("nav-unread");el.textContent=String(count);el.hidden=!(count>0)}};
}
