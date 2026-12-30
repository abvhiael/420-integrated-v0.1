import assert from 'node:assert/strict';
import {createHash} from 'node:crypto';

const sha=b=>createHash('sha256').update(b).digest('hex');
// Cloudflare can append its versioned Insights script to static HTML. Do
// not permit arbitrary CDN scripts, inline JavaScript or application code.
export function isCloudflareBeacon(raw,base){
 try{const u=new URL(raw,base);return u.protocol==='https:'&&u.hostname==='static.cloudflareinsights.com'&&!u.port&&!u.username&&!u.password&&!u.search&&!u.hash&&/^\/beacon\.min\.js(?:\/v[A-Za-z0-9_-]{8,128})?$/.test(u.pathname)}catch{return false}
}
export function normalizeLockedHtml(html,origin){
 let removed=0;
 const clean=html.replace(/<script\b([^>]*)>([\s\S]*?)<\/script\s*>/gi,(all,attrs,inline)=>{
  const src=/\bsrc\s*=\s*(?:"([^"]+)"|'([^']+)')/i.exec(attrs);
  if(!src||inline.trim()||!isCloudflareBeacon(src[1]??src[2],origin)||++removed>1)return all;
  return '';
 });
 return {clean,removed};
}
export async function verifyLockedRummyPage(page,{origin,sourceHtml,report=()=>{}}){
 const response=await page.goto(origin+'/games/rummy/online/');
 assert(response?.ok(),'Online lock navigation failed');
 assert.equal(new URL(response.url()).origin,origin);
 const raw=await response.body(),expected=Buffer.from(sourceHtml),norm=normalizeLockedHtml(raw.toString('utf8'),origin);
 const dom=await page.evaluate(()=>({
  scripts:[...document.scripts].map(n=>({src:n.getAttribute('src'),type:n.getAttribute('type'),inlineBytes:n.textContent.trim().length})),
  csp:document.querySelector('meta[http-equiv="Content-Security-Policy"]')?.content??'',
  status:document.querySelector('[role="status"]')?.textContent??'',
  forms:document.forms.length,
  links:[...document.querySelectorAll('a')].map(a=>a.getAttribute('href'))
 }));
 const receipt={origin,url:response.url(),expectedHash:sha(expected),rawHash:sha(raw),normalizedHash:sha(Buffer.from(norm.clean)),removedAnalytics:norm.removed,dom};
 report(receipt);
 assert(raw.equals(expected)||Buffer.from(norm.clean).equals(expected),'Online lock response differs from exact static source');
 assert.match(dom.status,/multiplayer is deferred/);
 assert(dom.csp.split(';').map(x=>x.trim()).includes("script-src 'none'"),'Lock must deny script execution');
 assert(dom.csp.split(';').map(x=>x.trim()).includes("connect-src 'none'"),'Lock must deny network connections');
 assert.equal(dom.forms,0);
 assert.deepEqual(dom.links,['/games/rummy/play/','/games']);
 assert(dom.scripts.length<=1&&dom.scripts.every(x=>x.src&&!x.inlineBytes&&isCloudflareBeacon(x.src,origin)),'Online lock contains a non-Insights or inline script');
 return receipt;
}
