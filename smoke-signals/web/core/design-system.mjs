const tabs=Object.freeze(["home","explore","signals","alerts","profile"]);
export function navigationAsset(tab,active=false){
 if(!tabs.includes(tab)||typeof active!=="boolean")throw new TypeError("invalid navigation state");
 return "assets/navigation/"+tab+(active?"-active":"")+".png";
}
export function button(doc,label,{disabled=false,onClick}={}){
 const el=doc.createElement("button");el.type="button";el.className="ss-button";el.textContent=String(label);el.disabled=Boolean(disabled);
 if(typeof onClick==="function")el.addEventListener("click",onClick);return el;
}
export function navButton(doc,tab,{active=false,onClick}={}){
 const el=button(doc,tab,{onClick});el.className="ss-nav"+(active?" ss-active":"");if(active)el.setAttribute("aria-current","page");
 const icon=doc.createElement("img");icon.src=navigationAsset(tab,active);icon.alt="";icon.width=28;icon.height=28;el.prepend(icon);return el;
}
export function textNode(doc,tag,value){
 if(!["span","p","strong","output"].includes(tag))throw new TypeError("invalid text tag");
 const el=doc.createElement(tag);el.textContent=String(value??"");return el;
}
export function panel(doc){const el=doc.createElement("section");el.className="ss-panel";return el;}
export function hashtag(doc,value){const el=textNode(doc,"span",value);el.className="ss-tag";return el;}
export function count(doc,value){
 if(!Number.isSafeInteger(value)||value<0)throw new TypeError("invalid count");
 return textNode(doc,"output",value);
}
