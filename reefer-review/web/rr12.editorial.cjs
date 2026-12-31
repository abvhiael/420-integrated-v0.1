// Real Chromium frontend and real integrated HTTP/API. Only Wallet and
// upstream Identity/Rights/Storage provider inputs are controlled fixtures.
const { chromium } = require("playwright");
const { expect } = require("@playwright/test");
const assert = require("node:assert/strict");
const origin=process.env.RR12_URL;
if(!origin||!origin.startsWith("https://127.0.0.1:"))throw new Error("local qualification origin required");
const profile=(n)=>"0x"+String(n).repeat(64), wallet=(n)=>"0x"+String(n).repeat(40);
(async()=>{
 const browser=await chromium.launch({headless:true});
 const context=await browser.newContext({ignoreHTTPSErrors:true});
 const page=await context.newPage();
 page.on("pageerror",e=>console.error("BROWSER ERROR",e));
 await page.addInitScript(()=>{
   window.ethereum={request:async({method})=>{
    const n=document.querySelector("#session-profile")?.value?.[2]||"1";
    if(method==="eth_requestAccounts"||method==="eth_accounts")return ["0x"+n.repeat(40)];
    if(method==="eth_chainId")return "0x1a4";
    if(method==="eth_getCode")return "0x";
    if(method==="personal_sign")return "rr12-local-wallet-fixture";
    throw new Error("Unexpected wallet fixture operation");
   },on:()=>{}};
 });
 const connect=async(n,scope,route)=>{
   await page.goto(origin+"/#"+route);
   await page.locator("#session-profile").fill(profile(n));
   await page.locator("#session-scope").selectOption(scope);
   await page.locator("#session-connect").click();
   await expect(page.locator("#session-state")).toContainText("Connected as "+profile(n),{timeout:15000});
 };
 const status=async text=>expect(page.locator("#app-status")).toContainText(text,{timeout:10000});
 const card=(title)=>page.locator("#editorial-list article").filter({has:page.getByRole("heading",{name:title,exact:true})});
 const modCard=(title)=>page.locator("#moderation-list article").filter({has:page.getByRole("heading",{name:title,exact:true})});
 const signout=async()=>{await page.locator("#session-disconnect").click();await expect(page.locator("#session-state")).toContainText("Not connected");};
 try{
  await connect(1,"reefer.author","editorial");
  await page.locator("#draft-title").fill("RR12 browser article");
  await page.locator("#draft-summary").fill("Browser qualification");
  await page.locator("#draft-body").fill("Browser article body <safe text>");
  await page.locator("#visibility").selectOption("PUBLIC");
  await page.locator("#draft-form button[type=submit]").click();
  await expect(card("RR12 browser article")).toBeVisible({timeout:15000});
  await card("RR12 browser article").getByRole("button",{name:"Edit",exact:true}).click();
  await expect(page.locator("#edit-title")).toHaveValue("RR12 browser article");
  await page.locator("#edit-title").fill("RR12 revised article");
  await page.locator("#edit-body").fill("Revised browser body");
  await page.locator("#edit-form button[type=submit]").click();
  await expect(card("RR12 revised article")).toBeVisible();
  await card("RR12 revised article").getByRole("button",{name:"Revisions",exact:true}).click();
  await status("r2");
  const link=await card("RR12 revised article").getByRole("link",{name:"Read"}).getAttribute("href");
  const pid=decodeURIComponent(link.split("/").pop());
  await card("RR12 revised article").getByRole("button",{name:"Publish",exact:true}).click();
  await expect(card("RR12 revised article")).toContainText("PUBLISHED");
  await signout();
  await page.goto(origin+link);
  await expect(page.locator("#article-content")).toContainText("Revised browser body");
  // Real reporter session and report endpoint.
  await connect(2,"reefer.author",link.slice(1));
  await expect(page.getByRole("button",{name:"Report article"})).toBeVisible();
  await page.getByRole("textbox",{name:"Report reason"}).fill("Browser report");
  await page.getByRole("button",{name:"Report article"}).click();
  await status("Report submitted");
  await signout();
  await connect(3,"reefer.moderator","moderation");
  const row=modCard("RR12 revised article");await expect(row).toBeVisible();
  await row.getByRole("textbox",{name:/Moderation reason/}).fill("Browser hide");
  await row.getByRole("button",{name:"Hide",exact:true}).click();
  await expect(row).toContainText("HIDDEN");
  const report=page.locator("#moderation-cases article").filter({hasText:"Browser report"});
  await expect(report).toBeVisible();
  await report.getByRole("textbox",{name:"Decision reason"}).fill("Reviewed in browser");
  await report.getByRole("button",{name:"REVIEWED",exact:true}).click();
  await expect(report).toContainText("RESOLVED");
  await row.getByRole("button",{name:"History"}).click();
  await expect(page.locator("#moderation-history")).toContainText("Browser hide");
  await signout();
  await expect(page.locator("#moderation-history")).toBeEmpty();
  await page.goto(origin+link);
  await expect(page.locator("#article-content")).toContainText("unavailable");
  // Author's own appeal, scoped reviewer acceptance and durable audit.
  await connect(1,"reefer.author","editorial");
  const hidden=card("RR12 revised article");
  await expect(hidden).toContainText("HIDDEN");
  await hidden.getByRole("textbox",{name:"Appeal reason"}).fill("Browser appeal");
  await hidden.getByRole("button",{name:"Appeal hide decision"}).click();
  await expect(page.locator("#editorial-case-history")).toContainText("Browser appeal");
  await expect(page.locator("#editorial-case-history")).not.toContainText("Browser report");
  await signout();
  await connect(4,"reefer.moderator","moderation");
  const appeal=page.locator("#moderation-cases article").filter({hasText:"Browser appeal"});
  await expect(appeal).toBeVisible();
  await appeal.getByRole("textbox",{name:"Decision reason"}).fill("Independent browser review");
  await appeal.getByRole("button",{name:"RESTORE",exact:true}).click();
  await expect(appeal).toContainText("RESOLVED");
  await expect(modCard("RR12 revised article")).toContainText("PUBLISHED");
  await signout();
  await connect(1,"reefer.author","editorial");
  await card("RR12 revised article").getByRole("button",{name:"Case history"}).click();
  await expect(page.locator("#editorial-case-history")).toContainText("Independent browser review");
  await card("RR12 revised article").getByRole("button",{name:"Tombstone"}).click();
  await expect(card("RR12 revised article")).toContainText("TOMBSTONED");
  await signout();
  await page.goto(origin+link);
  await expect(page.locator("#article-content")).toContainText("unavailable");
  const final=await context.request.get(origin+"/v1/publications/"+pid);assert.equal(final.status(),404);
  console.log("PASS RR12 browser editorial lifecycle: draft, revision, publish, report, hide, appeal, restore, tombstone, logout");
 }catch(e){console.error(await page.locator("body").innerText().catch(()=>"<unavailable>"));if(process.env.RR12_BROWSER_EVIDENCE)await page.screenshot({path:process.env.RR12_BROWSER_EVIDENCE+"/browser-failure.png",fullPage:true}).catch(()=>{});throw e;}
 finally{await browser.close();}
})().catch(e=>{console.error(e);process.exitCode=1;});
