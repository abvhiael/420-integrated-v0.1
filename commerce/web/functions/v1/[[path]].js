// Pages Functions same-origin gateway. No client-supplied URL, proxy credential,
// cookie, forwarding header or redirect may be promoted to backend authority.
const response=(status,code)=>new Response(JSON.stringify({schema:'420-commerce-api-v1',error:{code}}),{status,headers:{'Content-Type':'application/json','Cache-Control':'no-store','X-Content-Type-Options':'nosniff'}});
function origin(value,local){
  const u=new URL(value);
  if(u.origin!==value||u.username||u.password||!(u.protocol==='https:'||local&&u.protocol==='http:'&&u.hostname==='127.0.0.1'))throw Error('origin');
  return u.origin;
}
export async function proxy(request,env,fetcher=fetch){
  let front,backend,url;
  try{
    const local=env.COMMERCE_DEPLOYMENT_ENV==='local';
    if(!local&&env.COMMERCE_DEPLOYMENT_ENV!=='testnet')throw Error('environment');
    front=origin(env.COMMERCE_PUBLIC_ORIGIN,local);backend=origin(env.COMMERCE_BACKEND_ORIGIN,local);
    if(front===backend||!/^[a-fA-F0-9]{64}$/.test(env.COMMERCE_PROXY_TOKEN??''))throw Error('binding');
    url=new URL(request.url);
  }catch{return response(503,'proxy_unconfigured');}
  if(url.origin!==front)return response(403,'origin_mismatch');
  if(!['GET','POST','PUT','PATCH'].includes(request.method))return response(405,'method_not_allowed');
  if(!/^\/v1\/[A-Za-z0-9/_-]+$/.test(url.pathname)||url.pathname.includes('//')||url.href.length>2048)return response(400,'invalid_path');
  const suppliedOrigin=request.headers.get('Origin');
  if(suppliedOrigin&&suppliedOrigin!==front)return response(403,'origin_mismatch');
  const site=request.headers.get('Sec-Fetch-Site');
  if(site==='cross-site'||site==='same-site')return response(403,'origin_mismatch');
  const headers=new Headers();
  for(const name of ['accept','content-type','x-commerce-wallet','x-commerce-nonce','x-commerce-signature','sec-fetch-site']){const v=request.headers.get(name);if(v!==null)headers.set(name,v);}
  if(suppliedOrigin||request.method==='GET'&&site==='same-origin')headers.set('Origin',front);
  headers.set('x-commerce-proxy-token',env.COMMERCE_PROXY_TOKEN);
  try{
    const target=new URL(url.pathname+url.search,backend);
    const init={method:request.method,headers,redirect:'manual',signal:AbortSignal.timeout(25000)};
    if(request.method!=='GET'&&request.body){init.body=request.body;init.duplex='half';}
    const upstream=await fetcher(target,init);
    if(upstream.status>=300&&upstream.status<400){await upstream.body?.cancel();return response(502,'proxy_redirect_refused');}
    const out=new Headers({'Cache-Control':'no-store','X-Content-Type-Options':'nosniff','Content-Security-Policy':"default-src 'none'; frame-ancestors 'none'",'Referrer-Policy':'no-referrer'});
    for(const name of ['content-type','x-frame-options','permissions-policy','strict-transport-security']){const v=upstream.headers.get(name);if(v)out.set(name,v);}
    return new Response(upstream.body,{status:upstream.status,headers:out});
  }catch{return response(502,'proxy_unavailable');}
}
export const onRequest=({request,env})=>proxy(request,env);
