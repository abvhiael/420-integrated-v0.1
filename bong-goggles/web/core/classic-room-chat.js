import {isSubjectID} from './account-social.js';
const validSeq=n=>Number.isSafeInteger(n)&&n>=0;
export function validateRoomChat(r,room,after=0){
 const c=r?.data?.chat;
 if(r?.status!==200||r.data.onChain!==false||r.data.wager!==false||r.data.rewards!==false||r.data.playable!==false||c?.roomId!==room||typeof c.hasMore!=='boolean'||!Array.isArray(c.messages)||c.messages.length>50)return null;
 let seq=after;
 for(const m of c.messages){if(!validSeq(m.sequence)||m.sequence<=seq||!isSubjectID(m.sender)||!isSubjectID(m.requestId)||typeof m.displayName!=='string'||m.displayName.length>320||typeof m.body!=='string'||!m.body.trim()||[...m.body].length>500||!Number.isFinite(Date.parse(m.createdAt)))return null;seq=m.sequence;}
 if(c.hasMore&&c.messages.length!==50)return null;
 return c;
}
export function mountRoomChat(root,{client,roomId,principal,actor,win=window,channel="classic-rooms"}){
 if(!["classic-rooms","baccarat-tables"].includes(channel)||!client?.enabled||!isSubjectID(roomId)||!isSubjectID(actor))throw Error('Invalid room chat context');
 const doc=root.ownerDocument,el=(tag,text)=>{const n=doc.createElement(tag);if(text)n.textContent=text;return n;};
 const section=el('section');section.className='classic-room-chat';section.setAttribute('aria-label','Room chat');
 const heading=el('h3','Room chat'),status=el('p','Connecting…'),list=el('ol'),form=el('form'),label=el('label','Message'),input=el('textarea'),send=el('button','Send'),more=el('button','Load more messages');
 status.setAttribute('role','status');list.setAttribute('aria-label','Room messages');list.style.cssText='max-height:360px;overflow:auto;overflow-wrap:anywhere;padding-left:24px';input.required=true;input.maxLength=500;input.rows=2;label.append(input);send.type='submit';more.type='button';more.hidden=true;form.append(label,send);section.append(heading,status,list,more,form);root.replaceChildren(section);
 let disposed=false,busy=false,after=0,pending=null,timer,history=[];
 const path='/v1/'+channel+'/'+roomId+'/chat';
 function hide(text){list.replaceChildren();status.textContent=text;send.disabled=true;input.disabled=true;more.hidden=true;after=0;history=[];}
 function render(page){for(const m of page.messages){history.push(m);after=m.sequence;}history=history.slice(-200);list.replaceChildren(...history.map(m=>{const li=el('li');li.append(el('strong',m.displayName+': '),doc.createTextNode(m.body));return li;}));more.hidden=!page.hasMore;status.textContent='Connected · only room participants';input.disabled=false;send.disabled=!!pending;}
 async function sync(){
  if(disposed||busy)return;busy=true;const sending=pending;send.disabled=!!sending;
  try{
   if(await principal()!==actor){pending=null;hide('Room chat access changed');return;}
   const r=await client.request(path+'?after='+after,sending?{method:'POST',body:sending}:{});
   if(disposed)return;
   if([401,403,404].includes(r.status)){pending=null;hide('Room chat access unavailable');return;}
   if(r.status===400||r.status===409){pending=null;hide('Message rejected');return;}
   const page=validateRoomChat(r,roomId,after);
   if(!page||await principal()!==actor){hide('Room chat reconnecting');return;}
   if(disposed)return;
   if(sending&&pending===sending){pending=null;input.value='';}
   render(page);
  }catch{if(!disposed)hide('Room chat reconnecting');}
  finally{busy=false;if(!disposed){win.clearTimeout(timer);timer=win.setTimeout(sync,pending&&!sending&&!input.disabled?0:4000);}}
 }
 form.addEventListener('submit',e=>{e.preventDefault();if(disposed||pending||input.disabled)return;const body=input.value.trim();if(!body||[...body].length>500)return;pending={requestId:win.crypto.randomUUID(),body};send.disabled=true;void sync();});
 more.addEventListener('click',()=>void sync());win.addEventListener('online',sync);
 void sync();
 return {destroy(){disposed=true;pending=null;history=[];win.clearTimeout(timer);win.removeEventListener('online',sync);root.replaceChildren();}};
}
