import assert from "node:assert/strict";
import {pathToFileURL} from "node:url";
const {chromium}=await import(pathToFileURL(process.env.TB08_PLAYWRIGHT));
const base=process.env.TB08_BASE,match=base+"/games/tarabish/online/?match="+process.env.TB08_MATCH,payload=process.env.TB10_PAYLOAD;
const browser=await chromium.launch({headless:true});
try{
 const open=async value=>{const c=await browser.newContext({ignoreHTTPSErrors:true,viewport:{width:1200,height:900}});await c.addCookies([{name:process.env.TB08_COOKIE_NAME,value,url:base,secure:true,httpOnly:true}]);const p=await c.newPage();p.setDefaultTimeout(30000);await p.goto(match);return p};
 const a=await open(process.env.TB08_COOKIE_A),b=await open(process.env.TB08_COOKIE_B);
 await a.getByRole("textbox",{name:"Room message"}).fill(payload);
 await a.getByRole("button",{name:"Send",exact:true}).click();
 const check=async page=>{const log=page.getByRole("log");await log.getByText(payload,{exact:false}).waitFor();assert.equal(await log.locator("img,script,svg,iframe").count(),0);assert(await page.evaluate(()=>window.__tb10XSS===undefined));};
 await check(b);await b.reload();await check(b);
 const o=await open(process.env.TB08_COOKIE_OUTSIDER);await o.getByText("Room or match unavailable.",{exact:true}).waitFor();assert.equal(await o.getByRole("log").count(),0);
 console.log("TB10 BROWSER XSS PASS: stored payload remains literal text before and after reload; unauthorized viewer denied");
}finally{await browser.close()}
