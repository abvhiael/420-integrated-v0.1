import {mountEcosystem} from "./ecosystem.mjs";
import {mountSafety} from "./safety.mjs";
import {mountCommunities} from "./communities.mjs";
import {mountStudio} from "./studio.mjs";
import {mountSponsored} from "./sponsored.mjs";
import {mountRewards,mountRewardNotices} from "./rewards.mjs";
import {mountMessages} from "./messages.mjs";
import {mountNotifications} from "./notifications.mjs";
import {mountFeed,liveFeedOrigin} from "./feed.mjs";
import {parseRoute,href,PAGES,FEEDS,effectiveState,filterPosts} from "./routes.mjs";
import {el,link,navigation,postCard,composer,statePanel,trending} from "./shell-components.mjs";
import {identity,capabilities} from "./identity.mjs";
const doc=document,routeRoot=doc.getElementById("route"),main=doc.getElementById("main-content"),status=doc.getElementById("connection"),select=doc.getElementById("preview-state");
const examples=Object.freeze([
 {id:"community-welcome",initial:"R",author:"RiverDaze",handle:"@riverdaze",time:"example",body:"A little space for independent voices, creative ideas and the conversations that matter. Welcome to the community.",tags:["#420","#Community"],replies:6,reposts:14,likes:67,views:2100,media:{path:"brand/radio-tower.png",alt:"Distressed vintage radio transmission tower illustration",width:197,height:169,caption:"Sample media layout · SmokeSignals artwork"}},
 {id:"culture-notes",initial:"C",author:"CannaZine",handle:"@cannazine",time:"example",body:"Culture is built by people sharing their stories. What are you reading, making or listening to this week?",tags:["#Culture","#Creators"],replies:3,reposts:9,likes:42,views:1300},
 {id:"outside",initial:"H",author:"HighTrail",handle:"@hightrail",time:"example",body:"A quiet evening outdoors. A little fresh air and a good conversation go a long way.",tags:["#Nature","#Community"],replies:4,reposts:11,likes:58,views:2800}
]);
const tags=["#420","#Community","#Culture","#Creators","#Nature","#420Integrated"];
let disposeFeed=null;
let draft="",selected="ready",route=parseRoute(location.hash);
const remember=value=>{draft=value;};
function retry(){selected="disconnected";select.value=selected;render(false);}
function addComposer(root){root.append(composer(doc,draft,remember));}
function addFeed(root,posts){const state=effectiveState(selected,navigator.onLine);if(state!=="ready"){root.append(statePanel(doc,state,retry));return;}if(!posts.length){root.append(statePanel(doc,"empty",retry));return;}for(const post of posts)root.append(postCard(doc,post));}
function feedTabs(root){const nav=el(doc,"nav","feed-tabs");nav.setAttribute("aria-label","Feed filters");for(const f of FEEDS){const a=link(doc,"home",f[0].toUpperCase()+f.slice(1),{feed:f});if(route.feed===f)a.setAttribute("aria-current","page");nav.append(a);}root.append(nav);}
function notice(root,title,body){const n=el(doc,"section","state-panel");n.append(el(doc,"h2","",title),el(doc,"p","",body));root.append(n);}
function render(focus=false){
 if(disposeFeed){disposeFeed();disposeFeed=null;}
 route=parseRoute(location.hash);const state=effectiveState(selected,navigator.onLine);
 doc.title=PAGES[route.page]+" | SmokeSignals";status.textContent=(state==="offline"?"Offline · ":"")+"Pre-launch preview · illustrative content only · live services inactive";
 navigation(doc,doc.getElementById("desktop-nav"),route.page);navigation(doc,doc.getElementById("mobile-nav"),route.page,true);
 const h=el(doc,"h1","route-title",PAGES[route.page]);h.tabIndex=-1;routeRoot.replaceChildren(h);
 if(liveFeedOrigin()&&route.page==="messages"){status.textContent="Private Messenger";disposeFeed=mountMessages(routeRoot);if(focus)h.focus({preventScroll:true});return;}
 if(liveFeedOrigin()&&route.page==="ecosystem"){status.textContent="Ecosystem · Registry verified release";disposeFeed=mountEcosystem(routeRoot);if(focus)h.focus({preventScroll:true});return;}
 if(liveFeedOrigin()&&route.page==="safety"){status.textContent="Safety · reporting and appeals";disposeFeed=mountSafety(routeRoot);if(focus)h.focus({preventScroll:true});return;}
 if(liveFeedOrigin()&&route.page==="communities"){status.textContent="Communities · scoped social spaces";disposeFeed=mountCommunities(routeRoot);if(focus)h.focus({preventScroll:true});return;}
 if(liveFeedOrigin()&&route.page==="studio"){status.textContent="Creator Studio · canonical commercial state";disposeFeed=mountStudio(routeRoot);if(focus)h.focus({preventScroll:true});return;}
 if(liveFeedOrigin()&&route.page==="rewards"){status.textContent="Canonical creator rewards";const dr=mountRewards(routeRoot),ds=mountSponsored(routeRoot,true);disposeFeed=()=>{dr();ds();};if(focus)h.focus({preventScroll:true});return;}
 if(liveFeedOrigin()&&route.page==="alerts"){status.textContent="Private account notifications";const disposeSocial=mountNotifications(routeRoot),disposeRewards=mountRewardNotices(routeRoot);disposeFeed=()=>{disposeSocial();disposeRewards();};if(focus)h.focus({preventScroll:true});return;}
 if(liveFeedOrigin()&&(route.page==="home"||route.page==="explore")){
  select.closest(".side-panel").hidden=true;doc.querySelector(".footer span:last-child").textContent="Restricted acceptance interface";status.textContent="Connecting to authoritative feeds";if(route.page==="home")feedTabs(routeRoot);const df=mountFeed(routeRoot,route,doc.getElementById("trending"),status),ds=route.page==="home"?mountSponsored(routeRoot,false):()=>{};disposeFeed=()=>{df();ds();};if(focus)h.focus({preventScroll:true});return;
 }
 if(route.page==="home"){const real=el(doc,"a","primary-link","Open signal publishing");real.href="signals.html#/new";routeRoot.append(real);feedTabs(routeRoot);addComposer(routeRoot);const posts=route.feed==="latest"?[...examples].reverse():route.feed==="discover"?[examples[1],examples[0],examples[2]]:examples;addFeed(routeRoot,posts);}
 else if(route.page==="explore"){const accounts=el(doc,"a","back-link","Discover public accounts");accounts.href="account.html#/discover";routeRoot.append(accounts);const mobileTrend=el(doc,"div","compact-trends");trending(doc,mobileTrend,tags);routeRoot.append(mobileTrend);routeRoot.append(el(doc,"p","muted",route.query?"Example results for "+route.query:"Explore example conversations"));addFeed(routeRoot,filterPosts(examples,route.query));}
 else if(route.page==="signals"){const real=el(doc,"a","primary-link","Manage my signals and drafts");real.href="signals.html#/mine";routeRoot.append(real);const browse=el(doc,"a","back-link","Browse published signals");browse.href="signals.html#/public";routeRoot.append(browse);notice(routeRoot,"Your signals","Open the publishing engine to create, recover, edit or schedule your signals.");}
 else if(route.page==="detail"){const p=examples.find(x=>x.id===route.id);if(p){routeRoot.append(link(doc,"home","Back to feed",{cls:"back-link"}));addFeed(routeRoot,[p]);notice(routeRoot,"Conversation","Replies are not connected in this interface preview.");}else if(/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/.test(route.id||"")){const real=el(doc,"a","primary-link","Open published signal");real.href="signals.html#/signal/"+route.id;routeRoot.append(real);}else notice(routeRoot,"Signal unavailable","This example signal does not exist.");}
 else if(route.page==="notfound"){notice(routeRoot,"Unknown route","This page is not available.");routeRoot.append(link(doc,"home","Return home",{cls:"back-link"}));}
 else {const descriptions={alerts:"Notifications will appear after account and notification integration.",profile:"Manage your SmokeSignals account, privacy and profile through 420ID.",messages:"Private messaging will use 420Messenger.",bookmarks:"Saved signals will appear after social integration.",communities:"Communities require the authoritative live service.",rewards:"No reward balance, claim or sponsored campaign is active.",studio:"Creator Studio requires the authenticated live service.",safety:"Reports and appeals require the authenticated live service.",ecosystem:"Registry verification and catalogue discovery require an approved live release.",settings:"Manage profile privacy and lifecycle from your SmokeSignals account."};notice(routeRoot,PAGES[route.page],descriptions[route.page]);if(route.page==="profile"||route.page==="settings"){const account=el(doc,"a","primary-link","Open 420ID account and profiles");account.href="account.html";routeRoot.append(account);}if(route.page==="profile"){const nav=el(doc,"nav","profile-links");nav.setAttribute("aria-label","Additional pages");for(const key of ["messages","bookmarks","communities","rewards","studio","ecosystem","settings"])nav.append(link(doc,key,PAGES[key]));routeRoot.append(nav);}}
 if(focus)h.focus({preventScroll:true});
}
doc.getElementById("search").addEventListener("submit",e=>{e.preventDefault();const target=href("explore",{query:doc.getElementById("search-text").value});if(location.hash===target)render(true);else location.hash=target;});
select.addEventListener("change",()=>{selected=select.value;render(false);});
doc.querySelector(".skip").addEventListener("click",e=>{e.preventDefault();main.focus();main.scrollIntoView({block:"start"});});
window.addEventListener("hashchange",()=>render(true));
window.addEventListener("offline",()=>render(false));window.addEventListener("online",()=>render(false));
trending(doc,doc.getElementById("trending"),tags);
if(identity.launchEnabled||Object.values(capabilities).some(Boolean))throw Error("SS-02 requires inactive capabilities");
render(false);
