// RM12: private same-origin transport only. Credentials remain in memory and
// are never stored in URLs, DOM attributes, cookies, browser storage or logs.
const UUID=/^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/;
const UUID4=/^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/;
const HASH=/^0x[0-9a-f]{64}$/;
const ROLES=['CONSUMER','COURIER','RETAILER','OPERATOR','SAFETY','COMPLIANCE'];
const CASE_ROLES=['OPERATOR','SAFETY','COMPLIANCE'];
const CASE_STATES=['PENDING','APPROVED','EXECUTED','REJECTED','EXPIRED'];
const PURPOSES=['SAFETY_HOLD','INCIDENT_ESCALATION','COMPLIANCE_REVIEW'];
const ORDER_STATES=['DRAFT','ELIGIBILITY_PENDING','ELIGIBLE','RETAILER_READY','OFFERED','ASSIGNED','PICKED_UP','IN_TRANSIT','HANDOFF_PENDING','DELIVERED','CLOSED','DELIVERY_FAILED','RETURN_REQUIRED','RETURNED','RECONCILED','CANCELLED','EXPIRED','DISPUTED'];
const operations=Object.freeze({propose:'/private/v1/cases/propose',approve:'/private/v1/cases/approve',execute:'/private/v1/cases/execute',reject:'/private/v1/cases/reject',expire:'/private/v1/cases/expire'});
const fields={propose:['case_id','event_id','purpose','proposal_ref','evidence_ref'],approve:['case_id','event_id','expected_revision'],execute:['case_id','event_id'],reject:['case_id','event_id','expected_revision'],expire:['case_id','event_id','expected_revision']};
const object=v=>v!==null&&typeof v==='object'&&!Array.isArray(v);
const exact=(v,keys)=>object(v)&&Object.keys(v).length===keys.length&&keys.every(k=>Object.hasOwn(v,k));
const id=v=>typeof v==='string'&&UUID.test(v);
const rev=v=>Number.isSafeInteger(v)&&v>0;
const enumOf=(v,items)=>items.includes(v);
const date=v=>typeof v==='string'&&Number.isFinite(Date.parse(v));
const bool=v=>typeof v==='boolean';
const accountKeys={CONSUMER:['wallet_consent_active'],COURIER:['enrollment','availability','credentials'],RETAILER:['intake','licence','dispatch'],OPERATOR:[],SAFETY:[],COMPLIANCE:[]};
const accountEnums={enrollment:['CLOSED'],availability:['OFFLINE'],credentials:['REVIEW_REQUIRED','INDEPENDENT_VERIFICATION_REQUIRED'],intake:['CLOSED'],licence:['INDEPENDENT_VERIFICATION_REQUIRED'],dispatch:['DISABLED']};
export class ClientError extends Error{constructor(code){super(code);this.code=code;}}
function bad(){throw new ClientError('INVALID_RESPONSE');}
export function validatePrivateAction(action,body){
 if(!Object.hasOwn(operations,action)||!exact(body,fields[action])||!id(body.case_id)||typeof body.event_id!=='string'||!UUID4.test(body.event_id))throw new ClientError('INVALID_REQUEST');
 if(action==='propose'&&(!PURPOSES.includes(body.purpose)||typeof body.proposal_ref!=='string'||!UUID4.test(body.proposal_ref)||typeof body.evidence_ref!=='string'||!UUID4.test(body.evidence_ref)))throw new ClientError('INVALID_REQUEST');
 if(Object.hasOwn(body,'expected_revision')&&(!rev(body.expected_revision)||action==='approve'&&body.expected_revision!==1))throw new ClientError('INVALID_REQUEST');
 return operations[action];
}
export async function privateRequest({path,body,token,csrf,signal,send=fetch}){
 if(!['/private/v1/client','/private/v1/cases/status','/private/v1/arbitration/observe',...Object.values(operations)].includes(path))throw new ClientError('INVALID_REQUEST');
 if(typeof token!=='string'||!(/^[!-~]{1,4096}$/).test(token)||typeof csrf!=='string'||!(/^[!-~]{16,4096}$/).test(csrf))throw new ClientError('AUTHENTICATION_REQUIRED');
 let response;
 try{response=await send(path,{method:'POST',mode:'same-origin',credentials:'same-origin',redirect:'error',cache:'no-store',signal,
 headers:{'Content-Type':'application/json','Authorization':'Bearer '+token,'X-CSRF-Token':csrf},body:JSON.stringify(body)});}
 catch{throw new ClientError('UNAVAILABLE');}
 if(!response.ok)throw new ClientError(response.status===401?'AUTHENTICATION_REQUIRED':response.status===403?'DENIED':response.status===400?'INVALID_REQUEST':'UNAVAILABLE');
 try{return await response.json();}catch{bad();}
}
export async function sendCaseAction({action,body,token,csrf,signal,send=fetch}){
 const path=validatePrivateAction(action,body);
 const result=await privateRequest({path,body,token,csrf,signal,send});
 const expected={propose:'PENDING',approve:'APPROVED',execute:'EXECUTED',reject:'REJECTED',expire:'EXPIRED'}[action];
 if(!exact(result,['status'])||result.status!==expected)bad();
 return result.status;
}
function detailValid(d,role){
 if(role==='CONSUMER')return exact(d,['order_id','state','revision','receipt_status','wallet_consent_active'])&&id(d.order_id)&&ORDER_STATES.includes(d.state)&&rev(d.revision)&&enumOf(d.receipt_status,['NOT_VERIFIED','SETTLED','REFUNDED','PARTIALLY_REFUNDED'])&&bool(d.wallet_consent_active);
 if(role==='COURIER')return exact(d,['order_id','state','offer_state','offer_expires_at','navigation','custody','proof_of_delivery'])&&id(d.order_id)&&ORDER_STATES.includes(d.state)&&enumOf(d.offer_state,['NONE','OFFERED','ACCEPTED','DECLINED','EXPIRED','SUPERSEDED','RELEASED'])&&(d.offer_state==='OFFERED'?date(d.offer_expires_at)&&Date.parse(d.offer_expires_at)>Date.now():d.offer_expires_at===null)&&d.navigation==='REQUIRES_AUTHORIZED_NAVIGATION'&&d.custody==='REQUIRES_SIGNED_CUSTODY_COMMAND'&&d.proof_of_delivery==='NOT_DISCLOSED';
 if(role==='RETAILER')return exact(d,['order_id','state','revision','intake','dispatch','exception'])&&id(d.order_id)&&ORDER_STATES.includes(d.state)&&rev(d.revision)&&d.intake==='VERIFIED_ADMISSION_REQUIRED'&&enumOf(d.dispatch,['OPERATOR_CONTROLLED','NOT_SCHEDULABLE'])&&enumOf(d.exception,['ESCALATION_REQUIRED','NONE']);
 return false;
}
export function validateDashboard(v,requestedRole=null,requestedOrder=null,at=Date.now()){
 if(!exact(v,['schema','roles','role','expires_at','account','records','more','detail','proposal_ids','operations_ready','arbitration_available','regulated_operations_enabled'])||v.schema!=='doobr-client/v1'||v.regulated_operations_enabled!==false||!bool(v.arbitration_available)||!Array.isArray(v.roles)||!v.roles.length||new Set(v.roles).size!==v.roles.length||v.roles.some(r=>!ROLES.includes(r))||!v.roles.includes(v.role)||(requestedRole!==null&&v.role!==requestedRole)||!date(v.expires_at)||!bool(v.more)||!exact(v.account,accountKeys[v.role])||!Array.isArray(v.records)||v.records.length>50||!Array.isArray(v.proposal_ids)||v.proposal_ids.length>50||v.proposal_ids.some(x=>!id(x))||new Set(v.proposal_ids).size!==v.proposal_ids.length)bad();
 if(Date.parse(v.expires_at)<=at)throw new ClientError('AUTHENTICATION_REQUIRED');
 if(v.roles.some(r=>CASE_ROLES.includes(r))?v.roles.some(r=>!CASE_ROLES.includes(r)):v.roles.length!==1)bad();
 if(v.role!=='OPERATOR'&&(v.operations_ready!==null||v.proposal_ids.length||v.arbitration_available)||v.role==='OPERATOR'&&v.operations_ready!==null&&!bool(v.operations_ready))bad();
 for(const [k,val] of Object.entries(v.account))if(k==='wallet_consent_active'?!bool(val):!accountEnums[k]?.includes(val))bad();
 const cases=CASE_ROLES.includes(v.role),seen=new Set();
 for(const row of v.records){
  if(!exact(row,cases?['id','state','revision','purpose','expired','actions']:['id','state','revision'])||!id(row.id)||seen.has(row.id)||!rev(row.revision)||!(cases?CASE_STATES:ORDER_STATES).includes(row.state))bad();
  seen.add(row.id);
  if(cases&&(!PURPOSES.includes(row.purpose)||!bool(row.expired)||!Array.isArray(row.actions)||new Set(row.actions).size!==row.actions.length||row.actions.some(a=>!(v.role==='OPERATOR'?['reject','expire','execute']:['approve']).includes(a))||v.role==='SAFETY'&&row.purpose==='COMPLIANCE_REVIEW'||v.role==='COMPLIANCE'&&row.purpose!=='COMPLIANCE_REVIEW'))bad();
 }
 if(v.proposal_ids.some(x=>seen.has(x)))bad();
 if(requestedOrder===null?v.detail!==null:!detailValid(v.detail,v.role)||v.detail.order_id!==requestedOrder||!seen.has(requestedOrder))bad();
 return v;
}
export async function getDashboard({role=null,orderId=null,token,csrf,signal,send=fetch}){
 if(role!==null&&!ROLES.includes(role)||orderId!==null&&!id(orderId))throw new ClientError('INVALID_REQUEST');
 return validateDashboard(await privateRequest({path:'/private/v1/client',body:{role,order_id:orderId},token,csrf,signal,send}),role,orderId);
}
const messages={AUTHENTICATION_REQUIRED:'Session invalid or expired. Reconnect with a current authorized session.',DENIED:'Permission denied. Private data cleared; reconnect or refresh authorized access.',UNAVAILABLE:'Service unavailable. No new operation is confirmed.',INVALID_RESPONSE:'Unverified response. Private data cleared.',INVALID_REQUEST:'Invalid request. No operation was sent.'};
const describe=v=>typeof v==='boolean'?(v?'Yes':'No'):v===null?'Not available':String(v).replaceAll('_',' ');
const labels={wallet_consent_active:'Current wallet consent',licence:'Licence status',proof_of_delivery:'Proof of delivery',offer_expires_at:'Offer expiry',order_id:'Order',receipt_status:'Canonical receipt'};
if(typeof document!=='undefined'){
 const $=s=>document.querySelector(s),sessionForm=$('#session-form'),workspace=$('#workspace'),roleSelect=$('#role'),caseSelect=$('#case-select'),caseAction=$('#case-action');
 let credentials=null,view=null,selected=null,epoch=0,controller=null,timer=null,refreshTimer=null,busy=false;
 function empty(el){el.replaceChildren();}
 function option(el,value,label){const o=document.createElement('option');o.value=value;o.textContent=label;el.append(o);}
 function definition(el,values){empty(el);for(const [k,v] of Object.entries(values)){const dt=document.createElement('dt'),dd=document.createElement('dd');dt.textContent=labels[k]??describe(k);dd.textContent=describe(v);el.append(dt,dd);}}
 function clearView(){
  view=null;selected=null;workspace.hidden=true;
  for(const s of ['#role','#account','#records','#detail-values','#case-select','#case-action','#arb-case'])empty($(s));
  for(const s of ['#expiry','#workspace-status','#records-note','#case-status','#arb-status'])$(s).textContent='';
  for(const s of ['#proposal','#evidence','#arb-order','#arb-ref'])$(s).value='';
  $('#detail').hidden=true;$('#case-section').hidden=true;$('#arbitration-section').hidden=true;$('#proposal-fields').hidden=true;
 }
 function invalidate(){epoch++;controller?.abort();controller=null;clearTimeout(timer);clearInterval(refreshTimer);timer=null;refreshTimer=null;busy=false;}
 function disconnect(message='Disconnected. Server-side session revocation is managed by 420Identity.'){
  invalidate();credentials=null;clearView();sessionForm.reset();sessionForm.hidden=false;$('#disconnect').hidden=true;$('#session-status').textContent=message;
 }
 function failed(e){
  const code=e?.code??'UNAVAILABLE';
  // All failed reads/writes clear private data. No stale grant or cached action remains.
  disconnect(messages[code]??messages.UNAVAILABLE);
 }
 function armExpiry(){
  clearTimeout(timer);
  if(!view)return;
  const delay=Date.parse(view.expires_at)-Date.now();
  timer=setTimeout(()=>disconnect(messages.AUTHENTICATION_REQUIRED),Math.min(Math.max(0,delay),2147483647));
 }
 function actions(){
  empty(caseAction);
  const existing=view?.records.find(x=>x.id===caseSelect.value);
  const proposal=view?.proposal_ids.includes(caseSelect.value);
  for(const a of proposal?['propose']:(existing?.actions??[]))option(caseAction,a,describe(a==='execute'?'Verify execution':a));
  $('#proposal-fields').hidden=caseAction.value!=='propose';
  $('#submit-case').disabled=busy||!caseAction.value;$('#case-read').disabled=busy||!existing;
 }
 function render(next,orderId){
  const changedRole=view?.role!==next.role;
  if(changedRole){for(const s of ['#case-status','#arb-status'])$(s).textContent='';for(const s of ['#proposal','#evidence','#arb-order','#arb-ref'])$(s).value='';}
  view=next;selected=orderId;workspace.hidden=false;sessionForm.hidden=true;$('#disconnect').hidden=false;
  $('#session-status').textContent='Authenticated private session. Regulated operations disabled.';
  empty(roleSelect);for(const r of next.roles)option(roleSelect,r,describe(r));roleSelect.value=next.role;
  $('#expiry').textContent='Session expires: '+new Date(next.expires_at).toLocaleString();
  definition($('#account'),{...next.account,...(next.operations_ready===null?{}:{operations_ready:next.operations_ready})});
  const cases=CASE_ROLES.includes(next.role);
  $('#records-title').textContent=cases?'Authorized cases':next.role==='COURIER'?'Authorized offers and assignments':'Authorized orders';
  $('#records-note').textContent=next.records.length?(next.more?'Showing the latest 50 authorized records.':'Select an authorized record.'): 'No current authorized records.';
  empty($('#records'));
  for(const record of next.records){
   const li=document.createElement('li'),button=document.createElement('button');button.type='button';
   button.textContent=record.id+' — '+describe(record.state)+' — revision '+record.revision+(cases?' — '+describe(record.purpose):'');
   button.addEventListener('click',()=>{if(cases){caseSelect.value=record.id;actions();$('#case-title').focus();}else load(next.role,record.id,true);});
   li.append(button);$('#records').append(li);
  }
  $('#detail').hidden=!next.detail;empty($('#detail-values'));if(next.detail)definition($('#detail-values'),next.detail);
  const prior=caseSelect.value;empty(caseSelect);
  $('#case-section').hidden=!cases;
  if(cases){
   for(const row of next.records)option(caseSelect,row.id,row.id+' — '+describe(row.state));
   for(const i of next.proposal_ids)option(caseSelect,i,i+' — New authorized proposal');
   if([...caseSelect.options].some(x=>x.value===prior))caseSelect.value=prior;
  }
  actions();empty($('#arb-case'));
  $('#arbitration-section').hidden=!next.arbitration_available||!next.records.length;
  if(next.role==='OPERATOR')for(const row of next.records)option($('#arb-case'),row.id,row.id);
  armExpiry();clearInterval(refreshTimer);
  refreshTimer=setInterval(()=>{if(!document.hidden&&credentials&&view&&!busy)load(view.role,selected);},30000);
  if(changedRole)$('#workspace-title').focus();
 }
 async function run(fn){
  if(!credentials||busy)return;
  if(view&&Date.parse(view.expires_at)<=Date.now()){disconnect(messages.AUTHENTICATION_REQUIRED);return;}
  const generation=++epoch;controller=new AbortController();const activeController=controller,signal=activeController.signal;
  const timeout=setTimeout(()=>activeController.abort(),15000);
  busy=true;$('#refresh').disabled=true;roleSelect.disabled=true;actions();
  try{await fn({...credentials,signal},()=>epoch===generation);}
  catch(e){if(epoch===generation)failed(e);}
  finally{clearTimeout(timeout);if(epoch===generation){busy=false;controller=null;$('#refresh').disabled=false;roleSelect.disabled=false;actions();}}
 }
 async function load(role=null,orderId=null,focus=false){
  await run(async(auth,current)=>{
   $('#workspace-status').textContent='Checking current server authorization…';
   const data=await getDashboard({role,orderId,...auth});
   if(!current())return;render(data,orderId);$('#workspace-status').textContent='Current authorized state loaded.';
   if(focus)$('#detail-title').focus();
  });
 }
 sessionForm.addEventListener('submit',e=>{
  e.preventDefault();if(busy)return;
  const token=$('#token').value,csrf=$('#csrf').value;sessionForm.reset();credentials={token,csrf};
  $('#session-status').textContent='Checking authenticated session…';load();
 });
 $('#disconnect').addEventListener('click',()=>{disconnect();$('#token').focus();});
 roleSelect.addEventListener('change',()=>{const role=roleSelect.value;clearView();load(role);});
 $('#refresh').addEventListener('click',()=>load(view?.role??null,selected));
 caseSelect.addEventListener('change',actions);caseAction.addEventListener('change',actions);
 $('#case-form').addEventListener('submit',e=>{
  e.preventDefault();if(!view)return;
  const action=caseAction.value,case_id=caseSelect.value,record=view.records.find(x=>x.id===case_id);
  if(action==='propose'?!view.proposal_ids.includes(case_id):!record?.actions.includes(action))return;
  const body={case_id,event_id:crypto.randomUUID()};
  if(action==='propose')Object.assign(body,{purpose:$('#purpose').value,proposal_ref:$('#proposal').value,evidence_ref:$('#evidence').value});
  if(['approve','reject','expire'].includes(action))body.expected_revision=record.revision;
  run(async(auth,current)=>{
   const role=view.role;$('#case-status').textContent='Requesting independent authorization…';
   const status=await sendCaseAction({action,body,...auth});
   if(!current())return;
   const next=await getDashboard({role,...auth});if(!current())return;render(next,null);
   $('#proposal').value='';$('#evidence').value='';$('#case-status').textContent='Server confirmed: '+describe(status);$('#case-title').focus();
  });
 });
 $('#case-read').addEventListener('click',()=>{
  const case_id=caseSelect.value;if(!view?.records.some(x=>x.id===case_id))return;
  run(async(auth,current)=>{
   const result=await privateRequest({path:'/private/v1/cases/status',body:{case_id},...auth});
   if(!exact(result,['status','revision','expired','financial_authority'])||!CASE_STATES.includes(result.status)||!rev(result.revision)||!bool(result.expired)||result.financial_authority!==false)bad();
   if(current())$('#case-status').textContent='Durable status: '+describe(result.status)+' — revision '+result.revision+(result.expired?' — expired':'');
  });
 });
 $('#arbitration-form').addEventListener('submit',e=>{
  e.preventDefault();if(view?.role!=='OPERATOR'||!view.arbitration_available)return;
  const body={case_id:$('#arb-case').value,order_id:$('#arb-order').value,arbitration_case_id:$('#arb-ref').value};
  if(!view.records.some(r=>r.id===body.case_id)||!id(body.order_id)||!HASH.test(body.arbitration_case_id)){$('#arb-status').textContent=messages.INVALID_REQUEST;return;}
  run(async(auth,current)=>{
   const r=await privateRequest({path:'/private/v1/arbitration/observe',body,...auth});
   if(!exact(r,['state','round','outcome_code','ruling_hash','remedy_commitment','financial_authority','replayed'])||!['OPEN','RULED','FINALIZED'].includes(r.state)||!Number.isSafeInteger(r.round)||r.round<0||r.financial_authority!==false||!bool(r.replayed)||(r.state==='FINALIZED'?(!rev(r.outcome_code)||!HASH.test(r.ruling_hash)||!HASH.test(r.remedy_commitment)):[r.outcome_code,r.ruling_hash,r.remedy_commitment].some(x=>x!==null)))bad();
   if(current())$('#arb-status').textContent='Canonical case: '+describe(r.state)+' — round '+r.round+(r.state==='FINALIZED'?' — outcome '+r.outcome_code:'')+'. No financial authority.';
  });
 });
 // A hidden/back-forward cached page must never retain private records or credentials.
 window.addEventListener('pagehide',()=>disconnect());
 window.addEventListener('pageshow',e=>{if(e.persisted)disconnect();});
 document.addEventListener('visibilitychange',()=>{if(document.hidden&&credentials)disconnect('Workspace cleared while hidden. Reconnect to continue.');});
}
