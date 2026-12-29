import assert from 'node:assert/strict';
import {writeFile,mkdir} from 'node:fs/promises';
import {resolve} from 'node:path';
import {pathToFileURL} from 'node:url';
import {SESSION_KEY,createLocalHost} from '../tabletop/local-session.mjs';
import {chooseAction,newMemory} from '../ai.mjs';
const {chromium}=await import(pathToFileURL(process.env.TB06_PLAYWRIGHT).href);
const origin='https://bonggoggles.420integrated.org',dest=resolve(process.argv[2]),device=process.argv[3];
const viewport=({desktop:{width:1440,height:960},tablet:{width:768,height:1024},mobile:{width:390,height:844}})[device];assert(viewport);
await mkdir(dest,{recursive:true});
const report={device,viewport,checks:0,scenarios:[],screenshots:[],browserErrors:[],externalRequests:[],analyticsBlocked:0};
const ok=(v,msg)=>{assert.ok(v,msg);report.checks++};const eq=(a,b,msg)=>{assert.deepEqual(a,b,msg);report.checks++};
const browser=await chromium.launch({headless:true});
const p=await browser.newPage({viewport});p.setDefaultTimeout(15000);
p.on("pageerror",e=>report.browserErrors.push(e.message));
p.on("response",r=>{if(r.status()>=400&&(r.url().includes("/games/tarabish/")||r.url().includes("/assets/games/tarabish/")))report.browserErrors.push(r.status()+" "+r.url())});
await p.route("**/*",route=>{const u=new URL(route.request().url());if(u.origin===origin||u.protocol==="data:")return route.continue();if(u.hostname==="static.cloudflareinsights.com"||u.hostname==="cloudflareinsights.com"){report.analyticsBlocked++;return route.abort();}report.externalRequests.push(u.origin);return route.abort();});
const button=id=>p.locator("#"+id),modal=button("modal"),title=()=>button("modal-title").textContent();
const click=id=>button(id).click(),modalClick=name=>modal.getByRole("button",{name,exact:true}).click();
const save=()=>p.evaluate(k=>JSON.parse(localStorage.getItem(k)),SESSION_KEY);
const show=async id=>(await button(id).isVisible())&&(await button(id).isEnabled());
async function screenshot(name){await p.screenshot({path:resolve(dest,name+".png"),animations:"disabled",fullPage:true});report.screenshots.push(name+".png");}
async function pulse(){
 if(await modal.isVisible()){const t=await title();if(t==="Declarations"||t==="Saved declarations"){await modalClick("OK");return;}if(t==="Hand results"||t==="All players passed"){await modalClick("Continue");return;}}
 await p.clock.runFor(1000);
}
async function waitHuman(){for(let i=0;i<60;i++){if(await show("hint"))return;await pulse()}throw Error("No practice turn");}
async function reloadPaused(){
 const before=await save();await p.reload();await p.locator("#avatar option").first().waitFor({state:"attached"});ok(await button("setup").isVisible(),"reload pauses before resume");ok(await button("resume").isVisible(),"resume visible");
 await p.clock.runFor(3000);eq((await save()).current.commands,before.current.commands,"no automatic turn on reload");await click("resume");ok(await button("game").isVisible(),"explicit resume");
}
async function pause(){await click("leave");eq(await title(),"Leave table?");await modalClick("Leave Table");ok(await button("setup").isVisible(),"paused to setup");ok(await button("resume").isVisible(),"saved game retained");}
try{
 await p.clock.install({time:new Date("2026-01-01T00:00:00Z")});await p.clock.pauseAt(new Date("2026-01-01T00:00:01Z"));
 await p.goto(origin+"/games/tarabish/play/");
 eq(new URL(p.url()).pathname,"/games/tarabish/play/");await p.locator("#avatar option").first().waitFor({state:"attached"});
 ok(await button("setup").isVisible(),"guest setup without authentication");
 await button("name").fill("Tavern Guest");await button("avatar").selectOption("fox-mulderp");await button("difficulty").selectOption("easy");await button("mode").selectOption("practice");
 await click("start");ok(await button("game").isVisible(),"practice started");
 ok((await button("seat-0").innerText()).includes("Tavern Guest"),"human South");
 ok((await button("seat-2").innerText()).includes("Partner"),"AI partner North");
 ok((await button("seat-0").locator("img.avatar").getAttribute("src")).includes("fox-mulderp"),"selected avatar");
 await reloadPaused();eq((await save()).preferences.name,"Tavern Guest");eq((await save()).preferences.difficulty,"easy");eq((await save()).current.config.mode,"practice");
 await waitHuman();
 const beforeHint=await save();
 const view=createLocalHost({storage:{getItem:()=>JSON.stringify(beforeHint)}}).read().view;
 eq(view.activeSeat,0,"hint is offered only on the human turn");
 ok(["bidding","playing"].includes(view.phase),"hint applies to an actionable phase");
 const suggestion=chooseAction(view,0,view.phase==="bidding"?"medium":"easy",newMemory()).action;
 const suits={C:"Clubs",D:"Diamonds",H:"Hearts",S:"Spades"},ranks={A:"Ace",K:"King",Q:"Queen",J:"Jack"};
 const cardLabel=c=>(ranks[c.slice(1)]??c.slice(1))+" of "+suits[c[0]];
 await click("hint");eq(await title(),"Practice hint");
 const hintText=(await button("modal-body").innerText()).trim().replace(/\s+/g," ");
 if(view.phase==="bidding"){
   if(suggestion.type==="pass"){ok(view.legal.pass,"recommended pass is legal");ok(hintText.startsWith("Consider passing."),"valid short pass recommendation");}
   else{ok(view.legal.call.includes(suggestion.payload.suit),"recommended trump call is legal");ok(hintText.startsWith("Consider calling "+suits[suggestion.payload.suit]+"."),"contextual trump recommendation");}
   if(!view.legal.pass)ok(hintText.includes("You must call trump."),"compulsory call explained");
 }else{
   const card=suggestion.payload.card;ok(view.legal.cards.includes(card),"recommended card is legal");
   ok(hintText.includes("Legal cards: "+view.legal.cards.map(cardLabel).join(", ")+".")&&hintText.includes("Consider "+cardLabel(card)+"."),"contextual legal card recommendation");
 }
 eq((await save()).current.commands,beforeHint.current.commands,"hint does not submit a gameplay command");
 report.hint={phase:view.phase,action:suggestion.type,text:hintText,legal:true,nonMutating:true};await modalClick("Close");
 await screenshot("practice-resumed");report.scenarios.push("direct guest launch, South/North seats, settings, practice, reload without autoplay, explicit resume");
 await click("restart");eq(await title(),"Restart match?");const prior=(await save()).current.matchId;await modalClick("Restart");ok((await save()).current.matchId!==prior,"restart creates fresh match");eq((await save()).current.commands.length,0);
 await pause();await click("resume");ok(await button("game").isVisible(),"manual resume after leave");await pause();
 await button("mode").selectOption("match");await click("start");eq(await title(),"Start a new match?");await modalClick("Start new match");
 eq((await save()).current.config.mode,"match");ok(!await button("hint").isVisible(),"standard match has no practice hints");
 await p.getByRole("button",{name:"Rules",exact:true}).click();eq(await title(),"Tarabish rules");
 const ruleText=await button("modal-body").innerText();for(const word of ["overtrump","half-bate","Bella","162","500"]){if(word==="overtrump")ok(ruleText.includes("higher trump"),"mandatory overtrump in rules");else ok(ruleText.toLowerCase().includes(word.toLowerCase()),"rules "+word);}
 ok(await modal.getByRole("button",{name:"Printable rules",exact:true}).isVisible(),"printable rules control");await modalClick("Close");
 const printed=await p.request.get(origin+"/games/tarabish/play/rules.html");eq(printed.status(),200);ok((await printed.text()).includes("Practice tutorial"),"printable rules served");
 let played=0,passed=false,recovered=false,loops=0;
 while(loops++<1500){
  if(await modal.isVisible()){const t=await title();if(t==="Match results")break;if(t==="Declarations"||t==="Saved declarations"){await modalClick("OK");continue;}if(t==="Hand results"||t==="All players passed"){await modalClick("Continue");continue;}throw Error("Unexpected modal "+t);}
  if(await show("call")){
   if(!passed&&await show("pass")){await click("pass");passed=true;continue;}
   await click("call");eq(await title(),"Call Trump");await modal.locator(".suit-choice").first().click();continue;
  }
  const legal=p.locator("#hand .card-btn:not([disabled])");
  if(await legal.count()){
   await legal.first().click();ok(await show("play"),"legal card enables play");
   if(await show("announce"))await click("announce");
   if(await show("show")){await click("show");const choices=modal.locator('input[type="checkbox"]');for(let i=0;i<await choices.count();i++)await choices.nth(i).check();await modalClick("Stage selected runs");}
   if(await show("bella"))await click("bella");await click("play");played++;
   if(!recovered&&played>=4&&!await modal.isVisible()){await reloadPaused();recovered=true;}
   continue;
  }
  await p.clock.runFor(1000);
 }
 eq(await title(),"Match results","complete match reaches explicit result");ok(played>=9,"human completed cards");ok(recovered,"interrupted active match recovered");
 const finished=await save();eq(finished.completed.length,1,"one standard completed match (practice excluded)");ok(finished.completed[0].scores.some(x=>x>=500),"500 point threshold");
 await screenshot("match-complete");report.match={scores:finished.completed[0].scores,humanPlays:played,commands:finished.current.commands.length};
 await reloadPaused();eq(await title(),"Match results");eq((await save()).completed.length,1,"no duplicate completion after reload");
 await modalClick("Rematch");const rematch=await save();ok(rematch.current.matchId!==finished.current.matchId,"rematch new identity");eq(rematch.current.commands.length,0);eq(rematch.completed.length,1);
 await screenshot("rematch");report.scenarios.push("pause/resume, restart, new match replacement, rules popup, printable rules, full standard match, interrupted play recovery, terminal recovery and rematch");
 ok(report.browserErrors.length===0,JSON.stringify(report.browserErrors));ok(report.externalRequests.length===0,"no unexpected external network requests");report.status="PASS";
}finally{await browser.close();await writeFile(resolve(dest,"BROWSER.json"),JSON.stringify(report,null,2)+"\n");console.log(JSON.stringify(report,null,2));}
