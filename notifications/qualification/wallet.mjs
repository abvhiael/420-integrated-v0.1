import assert from 'node:assert/strict';
import { parseAppStoreLaunch, resolveAppStoreLaunch } from '../../wallet/web/core/appstore-launch.js';
const [endpoint, handoff, config] = process.argv.slice(2);
let id=0;
const rpc=async(method,params)=>{
  const response=await fetch(endpoint,{
    method:'POST',headers:{'Content-Type':'application/json'},
    body:JSON.stringify({jsonrpc:'2.0',id:++id,method,params}),
  });
  const body=await response.json();
  if(body.error)throw new Error(body.error.message);
  return body.result;
};
const release=await resolveAppStoreLaunch(parseAppStoreLaunch(new URL(handoff).hash),JSON.parse(config),rpc);
assert.equal(release.url,'https://notifications.example.org/');
assert.equal(release.version,1);
