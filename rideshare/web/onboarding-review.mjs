// Reviewer console: only redacted metadata and ephemeral, independent vault grants.
export function mountOnboardingReview(container,session,provider,{origin=globalThis.location?.origin,fetchImpl=fetch}={}){
 const root=document.createElement('section');root.setAttribute('aria-label','Independent onboarding review');
 const title=document.createElement('h2');title.textContent='Driver evidence review';
 const driver=document.createElement('input');driver.setAttribute('aria-label','Driver reference');driver.maxLength=128;
 const status=document.createElement('p');status.setAttribute('role','status');status.setAttribute('aria-live','polite');
 const docs=document.createElement('ul'),kind=document.createElement('select');kind.setAttribute('aria-label','Evidence document type');
 const proof=document.createElement('textarea');proof.setAttribute('aria-label','Independent reviewer attestation');proof.maxLength=7000;proof.autocomplete='off';
 const button=label=>{const b=document.createElement('button');b.type='button';b.textContent=label;return b};
 const load=button('Load review'),view=button('Retrieve private evidence'),decide=button('Submit independent decision');
 root.append(title,driver,load,status,docs,kind,view,proof,decide);container.append(root);
 let current=null,busy=false,active=true;
 const id=x=>/^[A-Za-z0-9_-]{1,128}$/.test(x);
 const allowed=()=>session?.status==='authenticated'&&session.roles?.includes('operator');
 const controls=()=>{load.disabled=busy||!allowed();view.disabled=busy||!current||!kind.value;decide.disabled=busy||!current;};
 async function call(d,tail='',body){
  if(!allowed()||!id(d))throw Error('REVIEW_DENIED');
  const token=await provider.getAccessToken(),url=new URL('/v1/rideshare/drivers/'+d+'/onboarding/review'+tail,origin);
  if(url.origin!==origin||typeof token!=='string'||!/^(?:[A-Za-z0-9_-]{43}|[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+)$/.test(token))throw Error('REVIEW_DENIED');
  const res=await fetchImpl(url,{method:body?'POST':'GET',credentials:'omit',cache:'no-store',redirect:'error',headers:{authorization:'Bearer '+token,...(body?{'content-type':'application/json'}:{})},...(body?{body:JSON.stringify(body)}:{})});
  if(!res.ok)throw Error('REVIEW_UNAVAILABLE');return res.json();
 }
 async function run(fn){if(busy||!active)return;busy=true;controls();try{await fn()}catch{current=null;status.textContent='Review unavailable, denied or stale. Reload before retrying.'}finally{busy=false;if(active)controls()}}
 load.addEventListener('click',()=>void run(async()=>{current=null;docs.replaceChildren();kind.replaceChildren();const d=driver.value.trim(),x=await call(d);if(!active)return;
 if(x.driverId!==d||!Number.isSafeInteger(x.revision)||!Array.isArray(x.documents))throw Error('INVALID_REVIEW');
 current=x;status.textContent=x.status+' — '+(x.remediation??[]).join(', ');
 for(const item of x.documents){const li=document.createElement('li');li.textContent=item.kind+' — '+item.status+' — expires '+new Date(item.expiresAt*1000).toISOString();docs.append(li);
 if(item.status==='SUBMITTED'){const o=document.createElement('option');o.value=item.kind;o.textContent=item.kind;kind.append(o)}}
 }));
 view.addEventListener('click',()=>void run(async()=>{const x=current,g=await call(x.driverId,'/evidence',{driverId:x.driverId,expectedRevision:x.revision,kind:kind.value});
 const url=new URL(g.url);if(url.protocol!=='https:'||url.username||url.password||url.search||url.hash||!/^[A-Za-z0-9_-]{32,512}$/.test(g.capability)||g.validUntil<=Date.now()/1000)throw Error('INVALID_GRANT');
 const res=await fetchImpl(url,{method:'GET',credentials:'omit',cache:'no-store',redirect:'error',referrerPolicy:'no-referrer',headers:{authorization:'Bearer '+g.capability}});
 if(!res.ok||!['application/pdf','image/jpeg','image/png'].includes(res.headers.get('content-type')?.split(';')[0]))throw Error('EVIDENCE_UNAVAILABLE');
 if(!res.body)throw Error('EVIDENCE_UNAVAILABLE');
 const reader=res.body.getReader(),chunks=[];let size=0;
 try{for(;;){const {done,value}=await reader.read();if(done)break;size+=value.byteLength;if(size>10*1024*1024)throw Error('EVIDENCE_UNAVAILABLE');chunks.push(value)}}finally{await reader.cancel().catch(()=>{})}
 if(!active||!size)throw Error('EVIDENCE_UNAVAILABLE');
 const blob=new Blob(chunks,{type:res.headers.get('content-type').split(';')[0]});
 // Download only after explicit reviewer action; no inline untrusted active content.
 const href=URL.createObjectURL(blob),a=document.createElement('a');a.href=href;a.download='private-evidence.'+({'application/pdf':'pdf','image/jpeg':'jpg','image/png':'png'}[blob.type]);a.click();setTimeout(()=>URL.revokeObjectURL(href),1000);
 status.textContent='Private evidence retrieved by your explicit action. Handle the downloaded copy only under approved retention policy.';
 }));
 decide.addEventListener('click',()=>void run(async()=>{const x=current,attestation=proof.value;proof.value='';const result=await call(x.driverId,'',{driverId:x.driverId,expectedRevision:x.revision,commandId:globalThis.crypto.randomUUID(),attestation});
 current=null;docs.replaceChildren();kind.replaceChildren();status.textContent='Recorded independent decision: '+result.status+'. Reload for current evidence.';}));
 driver.addEventListener('input',()=>{current=null;controls()});controls();return()=>{active=false;proof.value='';root.remove()};
}
