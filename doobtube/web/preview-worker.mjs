// Static review artifact only. The canonical hostname belongs to the trusted
// Go edge and its private backend. Never forward credentials or owner requests.
import security from './security-headers.json' with {type:'json'};
const origin='doobtube.420integrated.org';
const reserved=/^\/(?:v1|native|420id-api|doobtube-auth)(?:\/|$)/;
const headers={...security.headers,'Cache-Control':'no-store','Content-Type':'application/json'};
function fail(request,status,code){
 return new Response(request.method==='HEAD'?null:JSON.stringify({version:'v1',error:{code,message:'Static review only; canonical runtime unavailable'}}),{status,headers});
}
export default {async fetch(request,env){
 const url=new URL(request.url);
 if(url.hostname===origin||reserved.test(url.pathname))return fail(request,503,'CANONICAL_RUNTIME_REQUIRED');
 if(!['GET','HEAD'].includes(request.method))return fail(request,405,'METHOD_NOT_ALLOWED');
 if(url.pathname==='/_headers'||url.pathname.startsWith('/.'))return fail(request,404,'NOT_FOUND');
 return env.ASSETS.fetch(request);
}};
