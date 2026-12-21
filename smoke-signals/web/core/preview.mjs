import {button,navButton,panel,hashtag,count,textNode} from "./design-system.mjs";
const root=document.getElementById("design-preview"),card=panel(document);
const nav=document.createElement("nav");nav.setAttribute("aria-label","Preview navigation");
for(const tab of ["home","explore","signals","alerts","profile"])nav.append(navButton(document,tab,{active:tab==="home",onClick:()=>{status.textContent=tab+" — interface preview only";}}));
const status=textNode(document,"p","Design system demonstration");status.setAttribute("role","status");
card.append(nav,status,hashtag(document,"#420Integrated"),count(document,0),button(document,"Post",{disabled:true}));root.append(card);
