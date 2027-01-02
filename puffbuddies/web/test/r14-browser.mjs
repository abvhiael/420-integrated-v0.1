// Consumer web qualification against controlled, contract-shaped API and Wallet fixtures.
// Actual built HTML/CSS/JS and browser WebCrypto run in Chromium, Firefox and WebKit.
import assert from "node:assert/strict";
import fs from "node:fs/promises";
import path from "node:path";
import https from "node:https";
import {createHash} from "node:crypto";
import {chromium,firefox,webkit} from "playwright";
import axe from "axe-core";
import {pbCrypto} from "../messenger-crypto.js";

const dist=path.resolve(import.meta.dirname,"../dist");
const evidence=process.env.PB_R14_EVIDENCE;
if(!evidence)throw Error("evidence directory required");
await fs.mkdir(evidence,{recursive:true});
const mime={".html":"text/html",".js":"text/javascript",".css":"text/css",".json":"application/json",".png":"image/png",".webp":"image/webp"};
const server=https.createServer({key:await fs.readFile(process.env.PB_R14_TLS_KEY),cert:await fs.readFile(process.env.PB_R14_TLS_CERT)},async(req,res)=>{
 try{
  const u=new URL(req.url,"https://127.0.0.1");
  const name=u.pathname==="/"?"index.html":u.pathname.slice(1);
  if(!/^[a-z0-9.-]+$/i.test(name))throw Error("unsupported path");
  const body=await fs.readFile(path.join(dist,name));
  res.writeHead(200,{"Content-Type":mime[path.extname(name)]||"application/octet-stream","Cache-Control":"no-store","X-Content-Type-Options":"nosniff"});
  res.end(body);
 }catch{res.writeHead(404);res.end()}
});
await new Promise(resolve=>server.listen(0,"127.0.0.1",resolve));
const origin="https://127.0.0.1:"+server.address().port;
const ACTOR="pb-"+"a".repeat(48),PEER="pb-"+"b".repeat(48),OTHER="pb-"+"c".repeat(48);
const WALLET="0x"+"1".repeat(40),NOTICE="d".repeat(64);
const consentEpoch=2;
const profileCard={profileId:PEER,displayName:"Cedar",summary:"Music, gardening and quiet evenings.",consentEpoch,presentation:{mode:"BOTH",interests:"Records and plants"}};
const secondCard={profileId:OTHER,displayName:"Juniper",summary:"Walking and coffee.",consentEpoch,presentation:{mode:"BUDDY"}};
const prefDefault={intent:"BOTH",coarseArea:"",distanceBand:"LOCAL",discoveryModes:["BOTH"],cannabis:{use_status:"PREFER_NOT_TO_SAY",methods:[],contexts:[],boundaries:[],partner_compatibility:[]}};
const targets=Object.fromEntries(["endpoints","conversations","envelopes","receipts"].map((k,i)=>[k,"0x"+String(i+2).repeat(40)]));
const serverKey=await pbCrypto.keyPair(),peerKey=await pbCrypto.keyPair();
const proofKey=await pbCrypto.publicKey(serverKey),peerPublic=await pbCrypto.publicKey(peerKey);
const contextId="e".repeat(64);
const proofContext=(device=false)=>({scope:{actor:ACTOR,peer:device?ACTOR:PEER,context_id:device?"device":contextId},consentEpoch:device?null:consentEpoch,chain_id:420,manifest_sha256:"f".repeat(64),device_proof_key:proofKey,targets});

function fixture(){
 let signed=false,eligible=false,profile=null,state="PROFILE_INCOMPLETE",generation=1,liked=false,passed=false,matched=false,blocked=false,notificationRead=false,checkoutAvailable=false,pending=null,activeTier="FREE",nextTier="FREE",image="",device=null,sent=null,denyDiscovery=false;
 const calls=[],reports=[];
 const response=(value,status=200)=>({status,contentType:"application/json",body:JSON.stringify({...value,authorityGeneration:generation})});
 const bad=(status=403)=>response({error:"denied"},status);
 const mutate=()=>++generation;
 const offer=(tier,usdCents,nativeUnits,features)=>({tier,usdCents,nativeUnits,features});
 const plus=["ADVANCED_FILTERS","LIKED_YOU","UNDO_REWIND"];
 return {
  calls,reports,
  setEligible(){eligible=true;mutate()},
  allowCheckout(){checkoutAvailable=true},
  denyDiscovery(){denyDiscovery=true},
  image(value){image=value},
  getState(){return {profile,state,matched,blocked,liked,passed,device,sent,notificationRead,pending,signed}},
  async handle(route){
   const req=route.request(),url=new URL(req.url()),endpoint=url.pathname.replace("/api/puffbuddies/v1",""),method=req.method();
   let body={};if(req.postData()&&req.headers()["content-type"]?.includes("application/json"))body=req.postDataJSON();
   calls.push({endpoint,method,body});
   let out;
   if(endpoint==="/auth/config")out=response({chainId:420,walletProofRequired:true,adultFloor:18});
   else if(endpoint==="/auth/challenge"){
    assert.deepEqual(body,{address:WALLET,kind:"eoa",chainId:420});
    const expiresAt=Math.floor(Date.now()/1000)+100;
    const message="420Wallet PuffBuddies Session Grant\nVersion: 1\nOrigin: https://puffbuddies.420integrated.org\nApplication: puffbuddies\nChain ID: 420\nWallet: "+WALLET+"\nWallet Kind: eoa\nNonce: "+"a".repeat(64)+"\nExpires (Unix): "+expiresAt+"\nPurpose: authenticate to PuffBuddies only; no transaction, spending, identity, age, consent or profile authority.";
    out=response({message,expiresAt});
   }else if(endpoint==="/auth/complete"){assert.match(body.signature,/^0x[0-9a-f]{130}$/);signed=true;out=response({profileId:ACTOR,expiresAt:Math.floor(Date.now()/1000)+3600})}
   else if(endpoint==="/auth/sign-out"||endpoint==="/auth/sign-out-all"){signed=false;out=response({signedOut:true})}
   else if(!signed)out=bad(401);
   else if(endpoint==="/session")out=response({profileId:ACTOR,state,status:"Session current."});
   else if(endpoint==="/eligibility")out=response({state:eligible?"ELIGIBLE":"PENDING"});
   else if(!eligible&&!["/deletion/status","/notifications","/lifecycle","/safety/reviews"].includes(endpoint))out=bad();
   else if(endpoint==="/profile"&&method==="GET")out=response({profile});
   else if(endpoint==="/profile"&&method==="PUT"){
    const p=body.profile;assert.equal(typeof p.displayName,"string");assert.ok(!("walletAddress" in p));assert.ok(!("latitude" in p));
    profile={...prefDefault,...profile,...p,profileId:ACTOR,state,complete:Boolean(profile?.mediaRefs?.length),mediaRefs:profile?.mediaRefs||[],visibility:profile?.visibility||{display_name:"PRIVATE_SELF",bio:"PRIVATE_SELF",media_refs:"PRIVATE_SELF"}};
    mutate();out=response({profile});
   }else if(endpoint==="/profile/media"&&method==="POST"){
    assert.ok(req.headers()["content-type"].includes("multipart/form-data"));
    assert.ok(profile);profile={...profile,mediaRefs:[...profile.mediaRefs,"photo-"+(profile.mediaRefs.length+1)],complete:true};mutate();out=response({mediaRef:profile.mediaRefs.at(-1)});
   }else if(endpoint==="/profile/media"&&method==="PUT"){
    assert.ok(body.mediaRefs.every(x=>profile.mediaRefs.includes(x)));profile={...profile,mediaRefs:body.mediaRefs,complete:body.mediaRefs.length>0};mutate();out=response({profile});
   }else if(endpoint==="/profile/media/read"){
    assert.ok([ACTOR,PEER,OTHER].includes(body.profileId));assert.ok(body.mediaRef);out=response({mime:"image/jpeg",data:image,mediaRef:body.mediaRef});
   }else if(endpoint==="/profile/preview"){
    if(body.profileId){assert.ok(!("audience" in body));assert.ok([PEER,OTHER].includes(body.profileId));out=response({profileId:body.profileId,fields:{display_name:body.profileId===PEER?"Cedar":"Juniper",bio:"A visible profile biography.",interests:"Music and outdoors",media_refs:["peer-photo"]},indicators:["ADULT_VERIFIED"]})}
    else out=response({profileId:ACTOR,fields:{display_name:profile.displayName,bio:profile.about,media_refs:profile.mediaRefs},indicators:["ADULT_VERIFIED"]});
   }else if(endpoint==="/profile/visibility"){
    if(body.field)profile.visibility={...profile.visibility,[body.field]:body.visibility};
    else profile.visibility={...profile.visibility,mode:body.visibility};
    mutate();out=response({profile});
   }else if(endpoint==="/verification")out=response({indicators:["ADULT_VERIFIED"],controls:[]});
   else if(endpoint==="/discovery/preferences"){
    if(method==="PUT"){profile={...profile,discoveryModes:body.discoveryModes,coarseArea:body.coarseArea,distanceBand:body.distanceBand,cannabis:{...profile.cannabis,partner_compatibility:body.partnerCompatibility}};mutate()}
    out=response({availableAreas:["AREA-A","AREA-B"],preferences:{intent:profile.intent,coarseArea:profile.coarseArea,distanceBand:profile.distanceBand,discoveryModes:profile.discoveryModes,cannabis:profile.cannabis}});
   }else if(endpoint==="/lifecycle"){
    if(body.action==="REACTIVATE"){assert.ok(profile?.complete);state="ACTIVE"}
    else if(body.action==="DEACTIVATE")state="DEACTIVATED";
    else if(body.action==="DELETE_REQUEST")state="DELETE_REQUESTED";
    else throw Error("unexpected lifecycle operation");
    profile={...profile,state};mutate();out=response({state});
   }else if(endpoint==="/deletion/status")out=response({state});
   else if(endpoint==="/discovery/page"){
    if(denyDiscovery){denyDiscovery=false;out=bad()}
    else{assert.equal(state,"ACTIVE");out=response({items:body.cursor?[]:[...(!liked&&!blocked?[profileCard]:[]),...(!passed?[secondCard]:[])],nextCursor:body.cursor?null:"next-page",status:body.cursor?"EXHAUSTED":"MORE"})}
   }else if(endpoint==="/relationships/action"){
    assert.equal(body.consentEpoch,consentEpoch);if(body.action==="PASS"){assert.equal(body.profileId,OTHER);passed=true}
    else{assert.equal(body.action,"LIKE");assert.equal(body.profileId,PEER);liked=true;matched=true}
    mutate();out=response({matched:matched&&body.action==="LIKE"});
   }else if(endpoint==="/matches")out=response({items:matched&&!blocked?[profileCard]:[]});
   else if(endpoint==="/messenger/entry"){assert.ok(matched&&!blocked);assert.deepEqual(body,{profileId:PEER,consentEpoch});out=response({allowed:true,context:proofContext()})}
   else if(endpoint==="/messenger/context"){
    if(body.profileId){assert.ok(matched&&!blocked);assert.deepEqual(body,{profileId:PEER,consentEpoch})}
    out=response(proofContext(!body.profileId));
   }else if(endpoint==="/messenger/exchange"){
    assert.ok(typeof body.walletProof==="string");assert.ok(!JSON.stringify(body).includes("Hello Cedar"));
    const {operation,payload}=body;
    if(operation==="register"){device=payload;out=response({status:"accepted"})}
    else if(operation==="request"){assert.ok(matched&&device);out=response({status:"accepted"})}
    else if(operation==="keys"){assert.ok(device);out=response({status:"accepted",devices:[{device:"recipient-device",public_key:peerPublic,revision:1}]})}
    else if(operation==="send"){
     assert.ok(matched&&device);const plain=await pbCrypto.decrypt(peerKey.privateKey,device.public_key,JSON.stringify([contextId,...[ACTOR,PEER].sort()]),payload);
     assert.equal(plain,"Hello Cedar");sent={...payload,recipient_public_key:peerPublic};out=response({status:"accepted"});
    }else if(operation==="history")out=response({status:"accepted",messages:sent?[sent]:[]});
    else if(operation==="inbox")out=response({status:"accepted",messages:[]});
    else throw Error("unhandled Messenger operation: "+operation);
   }else if(endpoint==="/notifications")out=response({items:[{kind:"MATCHED",authoritative:false,notificationId:NOTICE,read:notificationRead,label:"You have a new match"}],unread:notificationRead?0:1});
   else if(endpoint==="/notifications/open"){assert.equal(body.notificationId,NOTICE);notificationRead=true;out=response({authoritative:false,route:"matches"})}
   else if(endpoint==="/notifications/preferences")out=response({preferences:method==="PUT"?body.preferences:{matches:true,messages:true,account:true,safety:true}});
   else if(endpoint==="/safety/action"){
    assert.ok([PEER,OTHER].includes(body.profileId));
    if(body.action==="REPORT"){reports.push(body);out=response({message:"Report accepted"})}
    else if(body.action==="BLOCK"){blocked=true;matched=false;mutate();out=response({message:"Blocked"})}
    else if(body.action==="UNMATCH"){assert.equal(body.consentEpoch,consentEpoch);matched=false;mutate();out=response({message:"Unmatched"})}
    else throw Error("unexpected safety action");
   }else if(endpoint==="/safety/reviews")out=response({items:[]});
   else if(endpoint==="/premium/entitlements"){
    out=response({features:[],offers:[offer("FREE",0,"0",[]),offer("PLUS",399,"3990000000000000000",plus),offer("PREMIUM",599,"5990000000000000000",[...plus,"INCOGNITO","PROFILE_CUSTOMIZATION","COSMETIC"])],checkoutAvailable,subscription:{activeTier,nextTier,activeUntil:null,pending}});
   }else if(endpoint==="/premium/subscription"){
    assert.ok(checkoutAvailable);
    if(body.action==="select"){assert.equal(body.tier,"PLUS");nextTier="PLUS";pending={tier:"PLUS",usdCents:399,nativeUnits:"3990000000000000000",expiresAt:Math.floor(Date.now()/1000)+300,cancelled:false};out=response({pending})}
    else if(body.action==="checkout"){assert.ok(pending);out=response({pending,checkoutUrl:"https://pay.example.invalid/#pay?v=1&chain=420&kind=invoice&id=0x"+"1".repeat(64)})}
    else if(body.action==="cancel"){nextTier="FREE";pending={...pending,cancelled:true};out=response({pending})}
    else throw Error("unexpected premium action");
   }else throw Error("unexpected API route "+method+" "+endpoint);
   await route.fulfill(out);
  }
 };
}

const expectVisible=async(l)=>l.waitFor({state:"visible",timeout:12000});
const expectHidden=async(l)=>l.waitFor({state:"hidden",timeout:12000});
async function waitText(page,selector,part){await page.waitForFunction(({selector,part})=>document.querySelector(selector)?.textContent.includes(part),{selector,part})}
async function routeTo(page,id){
 await page.locator("#app-nav [data-route="+id+"]").click();
 await expectVisible(page.locator("#"+id));
 const current=await page.locator("#app-nav [aria-current=page]").getAttribute("data-route");
 assert.equal(current,id);
 assert.equal(await page.locator("main > section:not([hidden])").count(),1);
 assert.ok(await page.evaluate(()=>document.documentElement.scrollWidth<=window.innerWidth+1),"page horizontal overflow on "+id);
}
async function a11y(page,label){
 await page.addScriptTag({content:axe.source});
 const violations=await page.evaluate(async()=>{const r=await window.axe.run(document,{runOnly:{type:"tag",values:["wcag2a","wcag2aa","wcag21a","wcag21aa"]}});return r.violations.map(x=>({id:x.id,impact:x.impact,nodes:x.nodes.map(n=>n.target)}))});
 assert.deepEqual(violations,[],"WCAG automatic check "+label);
}
async function journey(browser,engine,size){
 const ctx=await browser.newContext({viewport:{width:size.w,height:size.h},ignoreHTTPSErrors:true});
 const page=await ctx.newPage();page.setDefaultTimeout(12000);
 const f=fixture(),errors=[],routeErrors=[];
 page.on("pageerror",e=>errors.push(e.message));
 page.on("dialog",d=>d.accept());
 await page.addInitScript(({wallet})=>{
  window.ethereum={is420Wallet:true,on(){},removeListener(){},async request({method}){if(method==="eth_requestAccounts"||method==="eth_accounts")return [wallet];if(method==="eth_chainId")return "0x1a4";if(method==="eth_getCode")return "0x";if(method==="personal_sign")return "0x"+"a".repeat(130);throw Error("unexpected browser Wallet method "+method)}};
 },{wallet:WALLET});
 await page.route("**/api/puffbuddies/v1/**",async route=>{try{await f.handle(route)}catch(e){routeErrors.push(String(e));await route.fulfill({status:500,body:"{}"})}});
 try{
  await page.goto(origin+"/#discovery");
  console.log("PB_R14_STAGE",engine,size.name,"welcome");
  await waitText(page,"#connection-state","Signed out");
  await expectVisible(page.locator("#entry"));await expectHidden(page.locator("#discovery"));
  assert.equal(await page.locator("#app-nav [data-route=discovery]").isVisible(),false);
  await page.waitForFunction(()=>{const i=document.querySelector(".brand img");return i?.complete&&i.naturalWidth>0});
  await page.waitForFunction(()=>{const i=document.querySelector(".welcome-logo");return i?.complete&&i.naturalWidth>0});
  assert.ok(await page.evaluate(()=>document.documentElement.scrollWidth<=window.innerWidth+1));
  await page.locator(".skip-link").focus();assert.equal(await page.evaluate(()=>document.activeElement?.className),"skip-link");
  await page.keyboard.press("Enter");assert.equal(await page.evaluate(()=>document.activeElement?.id),"main");
  if(size.name==="desktop")await a11y(page,"welcome");
  const img=await page.evaluate(()=>{const c=document.createElement("canvas");c.width=24;c.height=24;const g=c.getContext("2d");g.fillStyle="#598263";g.fillRect(0,0,24,24);return c.toDataURL("image/jpeg").split(",")[1]});
  f.image(img);
  await page.locator("#connect-session").click();
  await waitText(page,"#entry-output","Adult eligibility is not established");
  await expectHidden(page.locator("#profile"));
  console.log("PB_R14_STAGE",engine,size.name,"onboarding");
  f.setEligible();await page.locator("#check-eligibility").click();
  await expectVisible(page.locator("#profile"));
  await page.locator("[name=displayName]").fill("Test member");
  await page.locator("[name=about]").fill("A privacy-conscious profile.");
  await page.locator("[name=prompt]").fill("Music and gardening.");
  await page.locator("[name=intent]").selectOption("BOTH");
  await page.locator("#profile-form button[type=submit]").click();
  await waitText(page,"#profile-output","Profile saved");
  assert.equal(f.getState().profile.displayName,"Test member");
  console.log("PB_R14_STAGE",engine,size.name,"gallery");
  await page.locator("#profile-media").setInputFiles({name:"photo.png",mimeType:"image/png",buffer:await fs.readFile(path.join(dist,"puffbuddies-favicon.png"))});
  await page.locator("#upload-media").click();
  await expectVisible(page.locator("#profile-photo-list img"));
  await waitText(page,"#profile-output","Profile photo added");
  await page.locator("#profile-media").setInputFiles({name:"second.png",mimeType:"image/png",buffer:await fs.readFile(path.join(dist,"puffbuddies-favicon.png"))});
  await page.locator("#upload-media").click();
  await page.waitForFunction(()=>document.querySelectorAll("#profile-photo-list img").length===2);
  await page.locator("#profile-photo-list article").nth(1).getByRole("button",{name:"Earlier",exact:true}).click();
  await waitText(page,"#profile-output","Photo gallery updated");
  assert.equal(f.getState().profile.mediaRefs[0],"photo-2");
  await page.locator("#profile-photo-list article").nth(1).getByRole("button",{name:"Remove",exact:true}).click();
  await page.waitForFunction(()=>document.querySelectorAll("#profile-photo-list img").length===1);
  await page.locator("#field-visibility-form [name=field]").selectOption("display_name");
  await page.locator("#field-visibility-form [name=visibility]").selectOption("DISCOVERABLE");
  await page.locator("#field-visibility-form button").click();
  await waitText(page,"#profile-visibility-summary","display name: DISCOVERABLE");
  await page.locator("#preview-profile").click();
  await expectVisible(page.locator("#profile-preview img"));
  if(size.name==="desktop")await a11y(page,"profile");
  console.log("PB_R14_STAGE",engine,size.name,"discovery");
  await page.locator("#activate-profile").click();
  await expectVisible(page.locator("#discovery"));
  await expectVisible(page.locator("#discovery-cards article").filter({hasText:"Cedar"}));
  await expectVisible(page.locator("#discovery-cards .card-avatar img").first());
  assert.ok(await page.evaluate(()=>document.documentElement.scrollWidth<=window.innerWidth+1));
  const screenshot=path.join(evidence,engine+"-"+size.name+"-discovery.png");
  await page.screenshot({path:screenshot,fullPage:true,animations:"disabled"});
  const photoHash=createHash("sha256").update(await fs.readFile(screenshot)).digest("hex");
  if(size.name==="desktop")await a11y(page,"discovery");
  await page.locator("#discovery-cards article").filter({hasText:"Cedar"}).getByRole("button",{name:"View profile"}).click();
  await expectVisible(page.locator("#peer-dialog"));await expectVisible(page.locator("#peer-preview img"));
  await page.keyboard.press("Escape");await expectHidden(page.locator("#peer-dialog"));
  await page.locator("#discovery-cards article").filter({hasText:"Juniper"}).getByRole("button",{name:"Pass",exact:true}).click();
  await expectHidden(page.locator("#discovery-cards article").filter({hasText:"Juniper"}));
  await page.locator("#discovery-cards article").filter({hasText:"Cedar"}).getByRole("button",{name:"Like",exact:true}).click();
  await waitText(page,"#app-feedback","It’s a match!");
  console.log("PB_R14_STAGE",engine,size.name,"matches");
  await routeTo(page,"matches");await expectVisible(page.locator("#match-list article").filter({hasText:"Cedar"}));
  await page.locator("#match-list article").filter({hasText:"Cedar"}).getByRole("button",{name:"Open messaging"}).click();
  await expectVisible(page.locator("#messages"));
  await expectVisible(page.getByRole("button",{name:"Request conversation",exact:true}));
  console.log("PB_R14_STAGE",engine,size.name,"messenger");
  await page.locator("#messenger-device").click();
  await expectVisible(page.getByRole("button",{name:"Register / retry device"}));
  await page.getByRole("button",{name:"Register / retry device"}).click();
  await waitText(page,"#messenger-panel [role=status]","Canonical operation confirmed");
  assert.ok(f.getState().device);
  await routeTo(page,"matches");await expectVisible(page.locator("#match-list article").filter({hasText:"Cedar"}));
  await page.getByRole("button",{name:"Open messaging",exact:true}).click();
  await expectVisible(page.getByRole("button",{name:"Request conversation",exact:true}));
  await page.getByRole("button",{name:"Request conversation",exact:true}).click();
  await waitText(page,"#messenger-panel [role=status]","Canonical operation confirmed");
  await page.getByLabel("Encrypted message",{exact:true}).fill("Hello Cedar");
  await page.getByRole("button",{name:"Send / retry message",exact:true}).click();
  await page.waitForFunction(()=>document.querySelector("#messenger-panel textarea")?.value==="");
  assert.ok(f.getState().sent);
  await page.getByRole("button",{name:"Sent messages",exact:true}).click();
  await waitText(page,"#messenger-panel .messenger-transcript","Hello Cedar");
  if(size.name==="desktop")await a11y(page,"messages");
  await page.locator("#conversation-safety").getByRole("button",{name:"Report",exact:true}).click();
  await expectVisible(page.locator("#safety"));assert.equal(await page.locator("#messenger-panel section").count(),0);
  console.log("PB_R14_STAGE",engine,size.name,"notifications");
  await routeTo(page,"notifications");await waitText(page,"#notification-unread","1 unread");
  await page.locator("#notification-list button").click();
  await expectVisible(page.locator("#matches"));assert.ok(f.getState().notificationRead);
  await expectVisible(page.locator("#match-list article").filter({hasText:"Cedar"}));
  await page.locator("#match-list article").filter({hasText:"Cedar"}).getByRole("button",{name:"Report",exact:true}).click();
  await expectVisible(page.locator("#safety"));await waitText(page,"#safety-target","Cedar");
  await page.locator("#safety-form [name=details]").fill("Fixture safety report.");
  await page.locator("#safety-form button[type=submit]").click();
  await waitText(page,"#app-feedback","Report submitted privately");
  assert.equal(f.reports[0].profileId,PEER);
  console.log("PB_R14_STAGE",engine,size.name,"membership");
  await routeTo(page,"premium");await waitText(page,"#subscription-offers","$3.99 USD / 3.99 $420");
  assert.equal(await page.getByRole("button",{name:"Select PuffBuddies Plus"}).count(),0);
  f.allowCheckout();await page.locator("#refresh-premium").click();
  await expectVisible(page.getByRole("button",{name:"Select PuffBuddies Plus"}));
  await page.getByRole("button",{name:"Select PuffBuddies Plus"}).click();
  await expectVisible(page.getByRole("button",{name:"Prepare / recover 420Pay checkout"}));
  await page.getByRole("button",{name:"Prepare / recover 420Pay checkout"}).click();
  const checkout=page.getByRole("link",{name:/Open 420Pay/});await expectVisible(checkout);
  assert.match(await checkout.getAttribute("href"),/^https:\/\/pay\.example\.invalid\/#pay\?/);
  await page.getByRole("button",{name:"Cancel future subscription"}).click();
  await waitText(page,"#subscription-actions","No new checkout will be opened");
  if(size.name==="desktop")await a11y(page,"membership");
  await routeTo(page,"discovery");
  await waitText(page,"#discovery-status","No compatible profiles in this batch");
  await page.locator("#discovery details summary").click();
  await page.locator("#discovery-preferences-form [name=coarseArea]").selectOption("AREA-A");
  await page.locator("#discovery-preferences-form button[type=submit]").click();
  await waitText(page,"#discovery-status","Preferences saved");
  assert.equal(f.getState().profile.coarseArea,"AREA-A");
  f.denyDiscovery();await page.locator("#refresh-discovery").click();
  await waitText(page,"#app-error","not currently available");
  assert.equal(await page.locator("#discovery-cards article").count(),0);
  await page.locator("#refresh-discovery").click();
  await waitText(page,"#discovery-status","No compatible profiles in this batch");
  await page.locator("#next-discovery").click();
  await waitText(page,"#discovery-status","No more compatible profiles");
  await routeTo(page,"matches");await expectVisible(page.locator("#match-list article"));
  await page.locator("#match-list article").getByRole("button",{name:"Block",exact:true}).click();
  await waitText(page,"#app-feedback","Person blocked");
  assert.ok(f.getState().blocked);
  console.log("PB_R14_STAGE",engine,size.name,"settings");
  await routeTo(page,"settings");
  await page.locator("#visibility-form [name=visibility]").selectOption("HIDDEN");
  await page.locator("#visibility-form button").click();
  await waitText(page,"#settings-output","Visibility updated");
  if(size.name==="desktop")await a11y(page,"settings");
  // Simulate loss of connection via the browser offline event; assert protected DOM cleared.
  await ctx.setOffline(true);await page.evaluate(()=>window.dispatchEvent(new Event("offline")));
  await expectVisible(page.locator("#entry"));await waitText(page,"#app-error","offline");
  assert.equal(await page.locator("#match-list article").count(),0);
  assert.equal(await page.locator("#profile-photo-list img").count(),0);
  assert.equal(await page.locator("#profile-form [name=displayName]").inputValue(),"");
  await ctx.setOffline(false);await page.evaluate(()=>window.dispatchEvent(new Event("online")));
  await expectVisible(page.locator("#discovery"));
  await routeTo(page,"settings");
  await page.locator("#clear-session").click();
  await expectVisible(page.locator("#entry"));await waitText(page,"#entry-output","Signed out");
  assert.equal(f.getState().signed,false);
  await page.evaluate(()=>location.hash="#matches");
  await expectHidden(page.locator("#matches"));
  assert.equal(await page.locator("#match-list article").count(),0);
  assert.deepEqual(routeErrors,[]);assert.deepEqual(errors,[]);
  console.log("PB_R14_BROWSER_PASS "+JSON.stringify({engine,viewport:size.name,width:size.w,height:size.h,requests:f.calls.length,screen_sha256:photoHash,axe:size.name==="desktop"?"welcome,profile,discovery,messages,membership,settings":"responsive/keyboard journey",fixture:"controlled API/Wallet, actual browser crypto"}));
 }catch(error){
  console.error("PB_R14_DIAGNOSTICS "+JSON.stringify({engine,viewport:size.name,errors,routeErrors,requests:f.calls.map(({endpoint,method})=>({endpoint,method})),ui:await page.evaluate(()=>Object.fromEntries(["connection-state","entry-output","app-error","profile-output","discovery-status","messenger-panel","app-feedback","settings-output","premium-checkout-status"].map(id=>[id,document.getElementById(id)?.textContent?.slice(0,800)]))).catch(()=>null)}));
  await page.screenshot({path:path.join(evidence,engine+"-"+size.name+"-failure.png"),fullPage:true,animations:"disabled"}).catch(()=>{});
  throw error;
 }finally{await ctx.close()}
}
const sizes=[{name:"desktop",w:1440,h:900},{name:"tablet",w:768,h:1024},{name:"mobile",w:390,h:844}];
const engines={chromium,firefox,webkit};
try{
 for(const [engine,type] of Object.entries(engines)){
  if(process.env.PB_R14_ENGINE&&process.env.PB_R14_ENGINE!==engine)continue;
  const browser=await type.launch({headless:true});
  try{for(const size of sizes)await journey(browser,engine,size)}finally{await browser.close()}
 }
}finally{await new Promise(resolve=>server.close(resolve))}
