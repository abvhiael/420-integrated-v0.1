import assert from "node:assert/strict";
import {readFile,mkdir,writeFile} from "node:fs/promises";
import {createServer} from "node:http";
import {resolve,extname,sep} from "node:path";
import {pathToFileURL} from "node:url";
const {chromium}=await import(pathToFileURL(process.env.TB05_PLAYWRIGHT).href);
const [stage,output,mode]=process.argv.slice(2); const remaining=mode==="remaining";
const root=resolve(stage),dest=resolve(output);await mkdir(dest,{recursive:true});
const fixture=JSON.parse(await readFile(new URL("tb02-vectors.json",import.meta.url),"utf8"));
const server=createServer(async(req,res)=>{
 try{const path=resolve(root,"."+decodeURIComponent(new URL(req.url,"http://localhost").pathname));if(!path.startsWith(root+sep))throw Error("bad path");const data=await readFile(path);res.writeHead(200,{"Content-Type":({".html":"text/html",".mjs":"text/javascript",".css":"text/css",".png":"image/png",".json":"application/json"})[extname(path)]??"application/octet-stream"});res.end(data)}catch{res.writeHead(404);res.end("Not found")}
});
await new Promise(r=>server.listen(0,"127.0.0.1",r));
const url="http://127.0.0.1:"+server.address().port+"/tabletop/index.html";
const browser=await chromium.launch({headless:true});
const report={checks:0,scenarios:[],screenshots:[],commands:0,browserErrors:[]};
const check=(a,msg)=>{assert(a,msg);report.checks++};
const eq=(a,b,msg)=>{assert.deepEqual(a,b,msg);report.checks++};
function entry(mode){
 const deck=JSON.stringify(fixture.deck),f=JSON.stringify(fixture.fullHands[1]);
 return 'import {mountTable,createPreviewHost} from "./table.mjs"; import * as E from "../engine.mjs"; import * as A from "../ai.mjs"; const mode='+JSON.stringify(mode)+', deck='+deck+', fixture='+f+'; let n=0; window.__tbEvents=[]; window.__tbConnections=["local","computer","computer","computer"]; const host=createPreviewHost({deal:()=>{n++;return mode==="match"?{dealer:3,deck:E.shuffle(E.seededWord(200+n))}:{dealer:mode==="forced"?0:3,deck:deck.slice()}},choose:(v,a,l,m)=>{if(mode==="fixture"&&v.handNumber===1){const p=fixture.tricks[v.trickNumber-1].plays.find(x=>x.seat===a); const {seat,...payload}=p; return {action:{type:"play",payload},memory:m}} if((mode==="forced"||mode==="redeal")&&v.phase==="bidding")return {action:v.legal.pass?{type:"pass",payload:{}}:{type:"call",payload:{suit:"H"}},memory:m}; return A.chooseAction(v,a,l,m)},connections:()=>window.__tbConnections,onCommand:e=>window.__tbEvents.push(e)}); window.__tbRead=()=>host.read(); const ui=mountTable(document.querySelector("#tb-shell"),{host}); window.__tbRefresh=()=>ui.refresh();';
}
async function pageFor(mode,width=1440,height=960,useClock=true){
 const p=await browser.newPage({viewport:{width,height}});p.on("pageerror",e=>report.browserErrors.push(e.message));p.on("response",r=>{if(r.status()>=400)report.browserErrors.push(r.status()+" "+r.url())});
 if(mode)await p.route("**/tabletop/entry.mjs",r=>r.fulfill({contentType:"text/javascript",body:entry(mode)}));
 if(useClock){await p.clock.install({time:new Date("2026-01-01T00:00:00Z")});await p.clock.pauseAt(new Date("2026-01-01T00:00:01Z"));}
 await p.goto(url);await p.locator("#avatar option").first().waitFor({state:"attached"});return p;
}
const view=p=>p.evaluate(()=>window.__tbRead()?.view);
const modal=p=>p.locator("#modal");
const action=(p,id)=>p.locator("#"+id).click();
const modalButton=(p,name)=>modal(p).getByRole("button",{name,exact:true}).click();
const title=p=>p.locator("#modal-title").textContent();
async function screen(p,name){await p.screenshot({path:resolve(dest,name+".png"),fullPage:true,animations:"disabled"});report.screenshots.push(name+".png")}
async function pulse(p,n=500){if(await modal(p).isVisible()&&await title(p)==="Declarations")await modalButton(p,"OK");await p.clock.runFor(n)}
async function until(p,predicate,max=60){for(let i=0;i<max;i++){const v=await view(p);if(predicate(v))return v;await pulse(p)}throw Error("Timed out at "+JSON.stringify(await view(p)))}
async function selectCard(p,card){const b=p.locator('[data-card="'+card+'"]');check(await b.isEnabled(),"expected legal card "+card);await b.click();check(await p.locator("#play").isEnabled(),"Play Card enabled");}
async function call(p,suit){await action(p,"call");eq(await title(p),"Call Trump");await modal(p).getByRole("button",{name:new RegExp(suit)}).click();await p.clock.runFor(650)}
async function runs(p,expected){await action(p,"show");eq(await title(p),"Show Run");const cs=modal(p).locator('input[type=checkbox]');eq(await cs.count(),expected.length,"run choices");for(let i=0;i<await cs.count();i++)await cs.nth(i).check();await modalButton(p,"Stage selected runs")}
async function playHuman(p,v,desired=null){const card=desired?.card??v.legal.cards[0];await selectCard(p,card);if(desired?.announceRun)await action(p,"announce");if(desired?.runs)await runs(p,desired.runs);if(desired?.bella)await action(p,"bella");await action(p,"play");}
async function screenshotReady(p){check(await p.locator("#hand img").evaluateAll(async xs=>{await Promise.all(xs.map(x=>x.decode()));return xs.length>0&&xs.every(x=>x.complete&&x.naturalWidth===158)}),"approved card images loaded")}
try{
 if(!remaining){
 // Actual production entry, no injected host: secure random setup and actual AI.
 const live=await pageFor(null);await live.locator("#name").fill("Tavern Guest");await live.locator("#avatar").selectOption("possum-malone");await action(live,"start");await live.clock.runFor(2000);check(await live.locator("#game").isVisible(),"actual entry starts");check(await live.locator("#seat-0").innerText().then(x=>x.includes("Tavern Guest")),"actual name");await screen(live,"actual-tabletop");await live.close();report.scenarios.push("actual secure local entry");
 const p=await pageFor("fixture");
 await p.locator("#name").fill("<Tavern & Guest>");await p.locator("#avatar").selectOption("fox-mulderp");await action(p,"start");
 eq((await view(p)).ownCards.length,6,"six visible");eq(await p.locator("#hand [data-card]").count(),6);eq(await p.locator("#kitty img").count(),3);check(await p.locator("#seat-0").innerText().then(x=>x.includes("<Tavern & Guest>")),"literal player name");
 check(await p.locator("#seat-0 img.avatar").getAttribute("src").then(x=>x.includes("fox-mulderp")),"avatar selection");
 await p.evaluate(()=>{window.__tbConnections[1]="disconnected";window.__tbConnections[2]="connected";window.__tbRefresh()});check((await p.locator("#seat-1").innerText()).includes("Disconnected"));check((await p.locator("#seat-2").innerText()).includes("Online"));
 await p.evaluate(()=>{window.__tbConnections=["local","computer","computer","computer"];window.__tbRefresh()});
 await screenshotReady(p);await screen(p,"six-card-bidding");
 await call(p,"Hearts");eq((await view(p)).ownCards.length,9,"kitty reveal");eq(await p.locator("#hand [data-card]").count(),9);check(await p.locator("#seat-0").innerText().then(x=>x.includes("Caller")),"caller badge");
 await p.locator("#sort").selectOption("rank");let rank=await p.locator("#hand [data-card]").evaluateAll(xs=>xs.map(x=>x.dataset.card));eq(rank,fixture.deal.expected[0].visible.concat(fixture.deal.expected[0].kitty).sort((a,b)=>fixture.ranks.indexOf(a.slice(1))-fixture.ranks.indexOf(b.slice(1))||fixture.suits.indexOf(a[0])-fixture.suits.indexOf(b[0])),"rank fixture order");await p.locator("#sort").selectOption("suit");
 const h=fixture.fullHands[1];
 for(const t of h.tricks){
  let v=await until(p,v=>v.phase==="playing"&&v.activeSeat===0||v.phase==="trick_complete");
  if(v.phase==="playing"){const desired=t.plays.find(x=>x.seat===0);if(await modal(p).isVisible())await modalButton(p,"OK");await playHuman(p,v,desired);}
  v=await until(p,v=>v.phase==="trick_complete");eq(v.lastTrick.winner,t.winner,"trick winner");eq(v.lastTrick.points,t.points,"trick points");eq(await p.locator("#trick .trick-card").count(),4,"four cards retained");check(await p.locator("#announcement").innerText().then(x=>x.includes("wins the trick")),"winner announcement");
  if(await modal(p).isVisible()){eq(await title(p),"Declarations");await screen(p,"declarations-"+t.number);await modalButton(p,"OK");}
  const elapsed=await p.evaluate(()=>performance.now()-window.__tbEvents.findLast(e=>e.events.includes("trick_complete")).at);
  if(elapsed<999){await p.clock.runFor(999-elapsed);eq((await view(p)).phase,"trick_complete","minimum 1000ms hold");eq(await p.locator("#trick .trick-card").count(),4);await p.clock.runFor(1);}
  else await p.clock.runFor(1);
  if(t.number===1){await action(p,"last-trick");eq(await title(p),"Last Trick");eq(await modal(p).locator(".dialog-cards img").count(),4);await modalButton(p,"Close");}
 }
 await until(p,v=>v.phase==="hand_complete");eq(await title(p),"Hand results");
 const result=await p.locator("#modal-body").innerText();for(const k of ["Captured card points","Last-trick bonus","Run points","Bella points","Earned totals","Awarded totals","Successful call"])check(result.includes(k),k);
 const v=await view(p);eq(v.lastHandResult.raw,h.expected.raw);eq(v.lastHandResult.award,h.expected.award);
 const before=v.version;await p.clock.runFor(5000);eq((await view(p)).version,before,"results stay until Continue");await screen(p,"hand-results");
 const events=await p.evaluate(()=>window.__tbEvents);for(let i=1;i<events.length;i++)if(events[i].actor>0&&events[i].type==="play"&&events[i-1].actor>0&&events[i-1].type==="play")check(events[i].at-events[i-1].at>=500,"computer play separation");
 report.commands+=events.length;await modalButton(p,"Continue");eq((await view(p)).handNumber,2);
 check(!(await p.locator("#last-trick").isEnabled()),"last trick resets on next deal");
 await p.locator('[data-tool="scores"]').click();check((await modal(p).innerText()).includes("Hand 1"));await modalButton(p,"Close");
 await p.locator('[data-tool="rules"]').click();check((await modal(p).innerText()).includes("half-bate"));await modalButton(p,"Close");
 await p.locator('[data-tool="settings"]').click();await modal(p).getByLabel("Player name").fill("New Name");await modal(p).getByLabel("Avatar",{exact:true}).selectOption("benny-beaver");await modalButton(p,"Apply");check((await p.locator("#seat-0").innerText()).includes("New Name"));
 await p.close();report.scenarios.push("frozen full hand, timing, declarations, score and settings");
 }
 // Fullscreen transition is a browser-native asynchronous operation; use
 // real browser time and await its observed completion, not a fake clock.
 const exit=await pageFor(null,1440,960,false);
 const supported=await exit.evaluate(()=>document.fullscreenEnabled);
 await action(exit,"fullscreen");
 await exit.waitForFunction(()=>!!document.fullscreenElement||document.querySelector("#status").textContent.includes("Fullscreen is unavailable"),null,{timeout:5000});
 if(supported){check(await exit.evaluate(()=>!!document.fullscreenElement),"native fullscreen entered");eq(await exit.locator("#fullscreen").getAttribute("aria-pressed"),"true");await action(exit,"fullscreen");await exit.waitForFunction(()=>!document.fullscreenElement,null,{timeout:5000});eq(await exit.locator("#fullscreen").getAttribute("aria-pressed"),"false");}
 else check((await exit.locator("#status").innerText()).includes("Fullscreen is unavailable"),"unsupported fullscreen status");
 await action(exit,"start");await action(exit,"leave");eq(await title(exit),"Leave table?");await modalButton(exit,"Stay");check(await exit.locator("#game").isVisible());await action(exit,"leave");await modalButton(exit,"Leave Table");check(await exit.locator("#setup").isVisible());await exit.close();report.scenarios.push("native fullscreen and exit");
 // Forced dealer and all-pass rules, actual command path.
 const f=await pageFor("forced",1000,800);await action(f,"start");await until(f,v=>v.activeSeat===0);check(!(await f.locator("#pass").isEnabled()),"forced dealer pass disabled");check(await f.locator("#call").isEnabled());await f.close();report.scenarios.push("forced dealer");
 const d=await pageFor("redeal",1000,800);await d.locator("#force-dealer").uncheck();await action(d,"start");await action(d,"pass");await until(d,v=>v.phase==="redeal_pending");eq(await title(d),"All players passed");await modalButton(d,"Continue");eq((await view(d)).handNumber,2);await d.close();report.scenarios.push("all-pass redeal");
 // Responsive actual art and a complete match using qualified real AI.
 const q=await pageFor("match",390,844);await q.locator("#difficulty").selectOption("easy");await action(q,"start");
 check(await q.evaluate(()=>document.documentElement.scrollWidth<=innerWidth),"no page horizontal overflow");await screenshotReady(q);await screen(q,"mobile-bidding");
 let done=false;for(let n=0;n<700;n++){
  const v=await view(q);if(v.phase==="match_complete"){done=true;break;}
  if(await modal(q).isVisible()){const t=await title(q);if(t==="Declarations")await modalButton(q,"OK");else if(t==="Hand results"||t==="All players passed")await modalButton(q,"Continue");else throw Error("unexpected dialog "+t);continue;}
  if(v.activeSeat===0&&v.phase==="bidding"){if(await q.locator("#call").isEnabled())await call(q,"Hearts");else await q.clock.runFor(650);continue;}
  if(v.activeSeat===0&&v.phase==="playing"&&await q.locator(".card-btn:not(:disabled)").count()){await playHuman(q,v);continue;}
  await q.clock.runFor(5000);
 }
 check(done,"completed match");eq(await title(q),"Match results");const last=await view(q);check(Math.max(...last.scores)>=500);const ver=last.version;await q.clock.runFor(5000);eq((await view(q)).version,ver,"terminal results retained");await screen(q,"mobile-match-results");await modalButton(q,"Close");await q.locator('[data-tool="history"]').click();check((await modal(q).innerText()).includes("Final scores"));await modalButton(q,"Close");await action(q,"rematch");eq((await view(q)).scores,[0,0],"rematch resets scores");eq((await view(q)).handNumber,1);report.commands+=(await q.evaluate(()=>window.__tbEvents)).length;await q.close();report.scenarios.push("mobile full match, history and rematch");
 eq(report.browserErrors,[],"browser errors");report.status="PASS";
}finally{await browser.close();await new Promise(r=>server.close(r));await writeFile(resolve(dest,"BROWSER.json"),JSON.stringify(report,null,2)+"\n");console.log(JSON.stringify(report,null,2))}
