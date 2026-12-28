import assert from "node:assert/strict";
import {readFile,writeFile,mkdir,cp,stat} from "node:fs/promises";
import {createServer} from "node:http";
import {resolve,extname,sep} from "node:path";
import {pathToFileURL,fileURLToPath} from "node:url";
import {publishTarabishArt,verifyPublishedTarabishArt} from "../../../bong-goggles/web/scripts/tarabish-art-publish.mjs";
import {publishTarabishLocal} from "../../../bong-goggles/web/scripts/tarabish-local-publish.mjs";
import {SESSION_KEY} from "../tabletop/local-session.mjs";
const {chromium}=await import(pathToFileURL(process.env.TB06_PLAYWRIGHT).href);
const root=resolve(process.argv[2]),dest=resolve(process.argv[3]),web=fileURLToPath(new URL("../../../bong-goggles/web/",import.meta.url));
await mkdir(root,{recursive:true});await mkdir(dest,{recursive:true});
const report={checks:0,scenarios:[],screenshots:[],browserErrors:[],externalRequests:[],unrelatedArtworkExcluded:true};
const ok=(v,msg)=>{assert.ok(v,msg);report.checks++};
const eq=(a,b,msg)=>{assert.deepEqual(a,b,msg);report.checks++};
const has=async path=>{try{await stat(path);return true}catch{return false}};
await cp(resolve(web,"core"),resolve(root,"core"),{recursive:true});await writeFile(resolve(root,"package.json"),'{"type":"module"}');
const sourceCatalogue=await import(pathToFileURL(resolve(web,"core/games-ui.js")).href);
const sourceTile=sourceCatalogue.renderGameCatalogue().match(/<article class="games-catalogue__tile">[\s\S]*?<\/article>/g).find(x=>x.includes('href="/games/tarabish"'));
ok(sourceTile&&!sourceTile.includes("/games/tarabish/play/"),"default source catalogue remains locked");
eq(await publishTarabishLocal(web,root,{activation:"disabled"}),{enabled:false});ok(!await has(resolve(root,"games/tarabish/play/index.html")),"disabled output has no local route");
await assert.rejects(()=>publishTarabishLocal(web,root,{activation:"restricted-acceptance",production:true}),/TB-11/);report.checks++;
await publishTarabishArt(web,root);report.art=await verifyPublishedTarabishArt(web,root);
report.publication=await publishTarabishLocal(web,root,{activation:"restricted-acceptance"});
ok(report.publication.enabled,"restricted candidate publication");
const {renderGameCatalogue,renderClassicGamePage}=await import(pathToFileURL(resolve(root,"core/games-ui.js")).href);
const {renderClassicsCatalogue}=await import(pathToFileURL(resolve(root,"core/classics-ui.js")).href);
const {classicGameById}=await import(pathToFileURL(resolve(root,"core/classics.js")).href);
eq(classicGameById("tarabish").status,"local");
const catalogue=renderGameCatalogue(),classics=renderClassicsCatalogue(),detail=renderClassicGamePage("tarabish",{screen:"intro"});
ok(catalogue.includes('href="/games/tarabish/play/"'),"actual Games renderer launch");
ok(classics.includes('href="/games/tarabish/play/"'),"actual Classics renderer launch");
ok(detail.includes('href="/games/tarabish/play/"')&&detail.includes("no authentication or wallet"),"actual guest detail renderer launch");
const pageHTML=content=>'<!doctype html><html lang="en"><meta charset="utf-8"><title>Catalogue qualification</title><body>'+content+'</body></html>';
await writeFile(resolve(root,"catalogue.html"),pageHTML(catalogue));await writeFile(resolve(root,"classics.html"),pageHTML(classics));await writeFile(resolve(root,"tarabish-detail.html"),pageHTML(detail));
const server=createServer(async(req,res)=>{
 try{const raw=decodeURIComponent(new URL(req.url,"http://localhost").pathname),pathname=({"/games":"/catalogue.html","/classics":"/classics.html","/games/tarabish":"/tarabish-detail.html"})[raw]??(raw.endsWith("/")?raw+"index.html":raw);
 const p=resolve(root,"."+pathname);if(!p.startsWith(root+sep))throw Error("bad path");
 const data=await readFile(p);res.writeHead(200,{"Content-Type":({".html":"text/html",".mjs":"text/javascript",".js":"text/javascript",".css":"text/css",".png":"image/png",".json":"application/json"})[extname(p)]??"application/octet-stream"});res.end(data);
 }catch{res.writeHead(404);res.end("Not found")}
});
await new Promise(r=>server.listen(0,"127.0.0.1",r));const origin="http://127.0.0.1:"+server.address().port;
const browser=await chromium.launch({headless:true});
const p=await browser.newPage({viewport:{width:1440,height:960}});p.setDefaultTimeout(6000);
p.on("pageerror",e=>report.browserErrors.push(e.message));
p.on("response",r=>{if(r.status()>=400&&(r.url().includes("/games/tarabish/")||r.url().includes("/assets/games/tarabish/")))report.browserErrors.push(r.status()+" "+r.url())});
p.on("request",r=>{if(!r.url().startsWith(origin)&&!r.url().startsWith("data:"))report.externalRequests.push(r.url())});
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
 await p.goto(origin+"/games");await p.getByRole("link",{name:"Play local Tarabish (no account or wallet)",exact:true}).click();
 eq(new URL(p.url()).pathname,"/games/tarabish/play/");await p.locator("#avatar option").first().waitFor({state:"attached"});
 ok(await button("setup").isVisible(),"guest setup without authentication");
 await button("name").fill("Tavern Guest");await button("avatar").selectOption("fox-mulderp");await button("difficulty").selectOption("easy");await button("mode").selectOption("practice");
 await click("start");ok(await button("game").isVisible(),"practice started");
 ok((await button("seat-0").innerText()).includes("Tavern Guest"),"human South");
 ok((await button("seat-2").innerText()).includes("Partner"),"AI partner North");
 ok((await button("seat-0").locator("img.avatar").getAttribute("src")).includes("fox-mulderp"),"selected avatar");
 await reloadPaused();eq((await save()).preferences.name,"Tavern Guest");eq((await save()).preferences.difficulty,"easy");eq((await save()).current.config.mode,"practice");
 await waitHuman();await click("hint");eq(await title(),"Practice hint");ok((await button("modal-body").innerText()).length>20,"contextual hint");await modalClick("Close");
 await screenshot("practice-resumed");report.scenarios.push("catalogue guest launch, South/North seats, settings, practice, reload without autoplay, explicit resume");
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
 ok(report.browserErrors.length===0,JSON.stringify(report.browserErrors));ok(report.externalRequests.length===0,"no wallet, authentication or external network requests");report.status="PASS";
}finally{await browser.close();await new Promise(r=>server.close(r));await writeFile(resolve(dest,"BROWSER.json"),JSON.stringify(report,null,2)+"\n");console.log(JSON.stringify(report,null,2));}
