// L02.6: private status and remediation interface. Document bytes go directly to the independent encrypted vault; never stored in browser.
export function mountDriverOnboarding(container,session,adapter){
 let active=true;
 const panel=document.createElement('section');panel.className='panel';panel.setAttribute('aria-label','Driver onboarding');
 const title=document.createElement('h2');title.textContent='Driver and vehicle eligibility';
 const status=document.createElement('p');status.setAttribute('role','status');status.setAttribute('aria-live','polite');
 panel.append(title,status);container.append(panel);
 if(!session||session.status!=='authenticated'||!session.roles?.includes('driver')||typeof session.subject!=='string'||!adapter){
  status.textContent='Onboarding is unavailable until your verified driver session is connected.';
  return()=>{active=false;panel.remove();};
 }
 const field=(name,label)=>{const wrap=document.createElement('label');wrap.textContent=label;
 const input=document.createElement('input');input.name=name;input.required=true;input.maxLength=128;
 wrap.append(input);panel.append(wrap);return input;};
 const vehicle=field('vehicle','Vehicle reference');
 const documentKind=document.createElement('select');documentKind.setAttribute('aria-label','Document type');
 for(const kind of ['licence','insurance','registration','inspection','background_check']){
 const o=document.createElement('option');o.value=kind;o.textContent=kind;documentKind.append(o);}
 panel.append(documentKind);
 const privateRef=field('privateRef','Private upload receipt reference (never document content)');
 privateRef.required=false;
 const file=document.createElement('input');file.type='file';file.accept='application/pdf,image/jpeg,image/png';file.setAttribute('aria-label','Document to upload directly to private vault');panel.append(file);
 const expiry=field('expiry','Document expiry (Unix seconds)');expiry.type='number';expiry.min='1';expiry.step='1';expiry.setAttribute('inputmode','numeric');
 for(const input of [vehicle,privateRef]){input.pattern='[A-Za-z0-9_-]{1,128}';input.addEventListener('input',()=>input.removeAttribute('aria-invalid'));}
 expiry.addEventListener('input',()=>expiry.removeAttribute('aria-invalid'));
 const submit=document.createElement('button');submit.type='button';submit.textContent='Submit for independent review';
 const reload=document.createElement('button');reload.type='button';reload.textContent='Refresh eligibility status';panel.append(submit,reload);
 let revision=null,busy=false;
 async function refresh(){if(busy)return;busy=true;submit.disabled=true;status.textContent='Retrieving private review status…';
 try{const x=await adapter.read(session.subject);if(!active)return;
 if(!Number.isSafeInteger(x.revision)||x.revision<0)throw Error('Invalid response');
 revision=x.revision;if(x.vehicleId)vehicle.value=x.vehicleId;status.textContent='Eligibility status: '+x.status+'. Remediation: '+(Array.isArray(x.remediation)?x.remediation.join(', '):'not supplied')+'. Submissions do not grant driving authorization.';
 }catch{if(active){revision=null;status.textContent='Review status unavailable. No eligibility is assumed.';}}
 finally{busy=false;if(active)submit.disabled=revision===null;}
 }
 submit.addEventListener('click',async()=>{if(busy||revision===null)return;busy=true;submit.disabled=true;
 status.textContent='Submitting private receipt metadata for review…';
 try{
 const validId=x=>/^[A-Za-z0-9_-]{1,128}$/.test(x);
 const exp=Number(expiry.value);
 for(const field of [vehicle,privateRef,expiry])field.removeAttribute('aria-invalid');
 if(!validId(vehicle.value)||(!file.files?.length&&!validId(privateRef.value))||!Number.isSafeInteger(exp)||exp<=0){
  const invalid=!validId(vehicle.value)?vehicle:(!file.files?.length&&!validId(privateRef.value))?privateRef:expiry;
  invalid.setAttribute('aria-invalid','true');invalid.focus();throw Error('INVALID_DOCUMENT_INPUT');
 }
 const metadata={driverId:session.subject,vehicleId:vehicle.value,kind:documentKind.value,expiresAt:exp,expectedRevision:revision,commandId:globalThis.crypto.randomUUID()};
 const receipt=file.files?.length?await adapter.upload(session.subject,metadata,file.files[0]):privateRef.value;
 if(!active)return;
 await adapter.submit(session.subject,{driverId:session.subject,vehicleId:metadata.vehicleId,documents:[{kind:metadata.kind,privateRef:receipt,expiresAt:exp}],expectedRevision:revision,commandId:globalThis.crypto.randomUUID()});
 file.value='';privateRef.value='';
 status.textContent='Submission received; independent review required.';revision=null;
 }catch{if(active)status.textContent='Submission not confirmed. Refresh status before retrying; do not assume approval.';}
 finally{busy=false;if(active)submit.disabled=revision===null;}
 });
 reload.addEventListener('click',()=>void refresh());void refresh();
 return()=>{active=false;panel.remove();};
}
