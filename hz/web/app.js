(() => {
 "use strict";
 const config=window.HZ420_CONFIG||{},q=id=>document.getElementById(id);
 // A configuration flag is not evidence of live network readiness.
 q("networkLabel").textContent=config.serviceOrigin?"Configured service • live readiness not asserted":"pre-testnet • service configuration unavailable";
 q("footerStatus").textContent="pre-testnet repository build • external activation not asserted";
 const nav=q("primaryNav"),toggle=q("navToggle"),close=()=>{toggle.setAttribute("aria-expanded","false");nav.classList.remove("is-open")};
 toggle.addEventListener("click",()=>{const open=toggle.getAttribute("aria-expanded")!=="true";toggle.setAttribute("aria-expanded",String(open));nav.classList.toggle("is-open",open)});
 nav.addEventListener("click",e=>{if(e.target.closest("a"))close()});
 document.addEventListener("keydown",e=>{if(e.key==="Escape"&&toggle.getAttribute("aria-expanded")==="true"){close();toggle.focus()}});
 const search=q("featureSearch"),cards=[...document.querySelectorAll(".feature-card")];
 search?.addEventListener("input",()=>{const query=search.value.trim().toLowerCase();for(const card of cards)card.hidden=!!query&&!(card.textContent+" "+(card.dataset.search||"")).toLowerCase().includes(query)});
})();