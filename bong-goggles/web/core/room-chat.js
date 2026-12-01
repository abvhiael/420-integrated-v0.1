import {createAccountSocialClient,isSubjectID} from './account-social.js';
let active=null;
export function bindRoomChat(root,{enabled=false,identity=null}={}){
 const panel=root.querySelector('[data-room-chat]');
 const path=location.pathname,session=new URLSearchParams(location.search).get('session');
 const direct=path.match(/^\/games\/rooms\/([0-9a-f-]{36})$/)?.[1];
 const key=enabled&&identity?.status==='ready'&&isSubjectID(identity.profile?.subject)&&(isSubjectID(direct)||isSubjectID(session))?identity.profile.subject+':'+path+':'+(session??''):null;
 if(active&&active.key!==key){active.stop();active=null;}
 if(!panel||!key){if(active){active.stop();active=null;}return;}
 if(active){active.mount(panel);return;}
 const client=createAccountSocialClient({enabled});
 let node=panel,room=null,busy=false,stopped=false,verified=false,pending=null;
 const log=document.createElement('ol');log.setAttribute('role','log');log.setAttribute('aria-label','Room messages');
 const form=document.createElement('form'),input=document.createElement('textarea'),button=document.createElement('button'),status=document.createElement('p');
 input.name='text';input.maxLength=280;input.required=true;input.rows=3;input.setAttribute('aria-label','Message to this room');
 button.type='submit';button.textContent='Send';form.append(input,button);status.setAttribute('role','status');
 const title=document.createElement('h2');title.textContent='Room chat';
 function mount(target){node=target;node.replaceChildren(title,status,log,form);button.disabled=!verified||busy;}
 function clear(){verified=false;log.replaceChildren();button.disabled=true;}
 const alive=()=>!stopped&&node.isConnected;
 async function resolveRoom(){if(isSubjectID(direct))return direct;
  const r=await client.request('/v1/classic-sessions/'+session);
  const s=r.data?.session;
  if(r.status!==200||r.data?.onChain!==false||r.data?.wager!==false||r.data?.rewards!==false||s?.id!==session||!isSubjectID(s.roomId))throw Error('Match room unavailable');
  return s.roomId;
 }
 function apply(r){
  if(!alive())return;
  const d=r.data;
  if(r.status!==200||d?.roomId!==room||d.onChain!==false||d.wager!==false||d.rewards!==false||!Array.isArray(d.messages)||d.messages.length>80||d.messages.some(m=>!isSubjectID(m.id)||!Number.isInteger(m.seat)||m.seat<0||m.seat>3||typeof m.text!=='string'||m.text.length>1120||!Number.isFinite(Date.parse(m.createdAt))))throw Error('Room chat unavailable');
  const atEnd=log.scrollHeight-log.scrollTop-log.clientHeight<40;
  log.replaceChildren(...d.messages.map(m=>{const li=document.createElement('li');li.textContent='Player '+(m.seat+1)+': '+m.text;return li;}));
  if(atEnd)log.scrollTop=log.scrollHeight;
  verified=true;status.textContent='Private to the players in this room.';
 }
 async function sync(send=false){
  if(busy||!alive())return;
  busy=true;button.disabled=true;
  try{
   const me=await client.request('/v1/me');if(!alive())return;
   if(me.status!==200||me.data?.profile?.subject!==identity.profile.subject)throw Error('Sign in to chat');
   const next=await resolveRoom();if(!alive())return;
   if(room&&next!==room){clear();pending=null;input.value='';}room=next;
   const endpoint='/v1/classic-rooms/'+room+'/chat';
   if(send){const text=input.value.trim();if(!text)return;
    if(!pending||pending.text!==text)pending={text,requestId:crypto.randomUUID()};
    const result=await client.request(endpoint,{method:'POST',body:pending});apply(result);
    if(verified&&alive()){input.value='';pending=null;}
   }else apply(await client.request(endpoint));
  }catch{if(alive()){clear();status.textContent='Room chat unavailable. Reconnecting…';}}
  finally{busy=false;button.disabled=!verified;}
 }
 form.addEventListener('submit',e=>{e.preventDefault();if(verified)void sync(true);});
 mount(panel);void sync();
 const timer=setInterval(()=>{if(!document.hidden)void sync();},5000);
 active={key,mount,stop(){stopped=true;clearInterval(timer);clear();input.value='';pending=null;}};
}
