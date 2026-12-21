import {button,navButton,panel,hashtag,count,textNode} from "./design-system.mjs";
const root=document.getElementById("design-preview"),card=panel(document);
const nav=document.createElement("nav");nav.setAttribute("aria-label","Preview navigation");nav.className="ss-preview-nav";
const status=textNode(document,"p","Design system demonstration");status.setAttribute("role","status");
const tabs=["home","explore","signals","alerts","profile"];
function select(tab,focus=false){nav.replaceChildren(...tabs.map(t=>navButton(document,t,{active:t===tab,onClick:()=>select(t,true)})));status.textContent=tab+" — interface preview only";if(focus)nav.querySelector('[aria-current="page"]').focus();}
select("home");
card.append(nav,status,hashtag(document,"#420Integrated"),count(document,0),button(document,"Post",{disabled:true}));root.append(card);
