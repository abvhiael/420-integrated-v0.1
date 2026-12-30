import test from 'node:test';
import assert from 'node:assert/strict';
import {verifiedPlaybackLocator} from '../core/playback.js';
import {MediaService} from '../core/service.js';
const id='dt-'+'a'.repeat(64);
const asset={id,status:'PUBLISHED',visibility:'PRIVATE',version:3,mime_type:'video/mp4'};
const origin='https://doobtube.420integrated.org';
const now=Date.now();
const grant={path:'/native/media/v1/playback/'+id+'/'+'a'.repeat(80)+'.'+'b'.repeat(43),version:3,mime_type:'video/mp4',expires_at:new Date(now+60000).toISOString()};
test('DT-R10 locator is exact same-origin, current, bounded and publication-scoped',()=>{
  assert.equal(verifiedPlaybackLocator(grant,asset,origin,now).url,origin+grant.path);
  for(const bad of [{...grant,path:'https://elsewhere.example/video'},{...grant,path:grant.path+'?token=x'},{...grant,path:grant.path.replace(id,'dt-'+'b'.repeat(64))},{...grant,version:2},{...grant,expires_at:new Date(now).toISOString()},{...grant,expires_at:new Date(now+600000).toISOString()}])assert.throws(()=>verifiedPlaybackLocator(bad,asset,origin,now));
  assert.throws(()=>verifiedPlaybackLocator(grant,{...asset,status:'READY'},origin,now));
});
test('DT-R10 publication client uses owner endpoints and no-store',async()=>{
  const calls=[];const client=new MediaService({baseUrl:origin+'/native/media',fetchImpl:async(url,options)=>{calls.push({url,options});return new Response(JSON.stringify({version:'v1',data:asset}),{status:200,headers:{'content-type':'application/json'}});}});
  await client.publication(id);await client.playbackLocator(id);await client.changePublication(id,{action:'visibility',version:3,visibility:'UNLISTED'},'test-key');
  assert.deepEqual(calls.map(x=>x.url),[origin+'/native/media/v1/publications/'+id,origin+'/native/media/v1/publications/'+id+'/locator',origin+'/native/media/v1/publications/'+id]);
  assert.ok(calls.every(x=>x.options.cache==='no-store'&&x.options.redirect==='error'));
});
