import {card,emptyState,escapeHtml,button} from './design-system.js';
import {normalizeInbox,normalizeThread,messagingActions,messagingPresentationState} from './messaging.js';

export function renderInbox({viewer=null,inbox=null,walletView=null}={}){
 if(!walletView?.connected||!viewer)return card({title:'Private messages',body:emptyState({title:'Wallet required',message:'Connect 420Wallet to view your canonical conversation list.'})});
 if(!inbox)return card({title:'Private messages',body:emptyState({title:'Messaging service unavailable',message:'No canonical Messenger inbox projection is available. No local conversation history is synthesized.'})});
 const page=normalizeInbox({viewer,...inbox});
 if(!page.items.length)return card({title:'Private messages',body:emptyState({title:'No conversations',message:'Your canonical inbox contains no current conversations.'})});
 return `<section class="message-inbox" aria-label="Private conversations">${page.items.map(c=>`<a class="message-conversation" href="/messages?conversation=${encodeURIComponent(c.conversationId)}" data-conversation-id="${escapeHtml(c.conversationId)}"><strong>${escapeHtml(c.peer)}</strong><span>${escapeHtml(c.incomingRequest?'Incoming request':c.outgoingRequest?'Request sent':c.state.toLowerCase())}</span>${c.unreadCount?`<span class="message-unread" aria-label="${c.unreadCount} unread">${c.unreadCount}</span>`:''}</a>`).join('')}${page.hasMore?button({label:'More conversations',action:'messages-more',variant:'secondary'}):''}</section>`;
}

export function renderThread({viewer=null,conversation=null,envelopes=[],walletView=null,serviceReady=false,currentEligibility=false,deviceReady=false,epochCurrent=false}={}){
 const status=messagingPresentationState({connected:walletView?.connected===true,serviceReady,eligible:currentEligibility,deviceReady,epochCurrent});
 if(status!=='ready')return card({title:'Private conversation',body:emptyState({title:status.replaceAll('-',' '),message:'Private message content remains unavailable until the current Messenger, block-policy, device and epoch checks pass.'})});
 if(!conversation)return card({title:'Conversation unavailable',body:emptyState({title:'Canonical conversation missing',message:'No conversation was supplied by the qualified messaging service.'})});
 const thread=normalizeThread({conversation,viewer,envelopes,currentEligibility,deviceReady,epochCurrent});
 const actions=messagingActions({conversation,viewer,canWrite:walletView?.canWrite,currentEligibility,deviceReady,epochCurrent});
 return `<section class="message-thread" data-conversation-id="${escapeHtml(thread.conversation.conversationId)}"><header><strong>${escapeHtml(thread.conversation.peer)}</strong><span>${escapeHtml(thread.conversation.state)}</span></header><div class="message-timeline" aria-label="Canonical envelope metadata">${thread.entries.length?thread.entries.map(e=>`<article class="message-envelope" data-message-id="${escapeHtml(e.messageId)}"><span>${e.sender===viewer.toLowerCase()?'Sent':'Received'} · #${e.sequence}</span><small>${e.readAt?'Read':e.deliveredAt?'Delivered':'Committed'}</small><p>Encrypted message content is available only through the qualified device-local decryption path.</p></article>`).join(''):emptyState({title:'No messages yet',message:'No canonical envelopes are available for this conversation.'})}</div><div class="message-actions">${actions.map(a=>button({label:a.id.replaceAll('-',' '),action:`message:${a.id}`,disabled:!a.enabled})).join('')}</div><div class="message-compose"><label for="message-draft">New message</label><textarea id="message-draft" data-message-draft rows="3" autocomplete="off" placeholder="Device-local encryption required" disabled></textarea><p>Message text is never sent to the public indexer, browser telemetry or Wallet transaction calldata. Compose unlocks only after a qualified local encryption adapter is attached.</p></div></section>`;
}

export function renderMessagingRoute({viewer=null,projection=null,walletView=null}={}){
 if(projection?.conversation)return renderThread({viewer,conversation:projection.conversation,envelopes:projection.envelopes??[],walletView,serviceReady:projection.serviceReady===true,currentEligibility:projection.currentEligibility===true,deviceReady:projection.deviceReady===true,epochCurrent:projection.epochCurrent===true});
 return renderInbox({viewer,inbox:projection?.inbox??null,walletView});
}

/** Mount a private thread only after the runtime supplies a device and authorized adapters. */
export async function mountPrivateMessagingThread(root, view, client) {
 const conversationId=view.conversation?.conversationId;
 if(view.viewer?.toLowerCase()!==client.account || !view.walletView?.canWrite)throw new Error('messaging Wallet unavailable');
 await client.context(conversationId);
 root.innerHTML=renderThread(view);
 const thread=root.querySelector('[data-conversation-id]');
 const draft=thread?.querySelector('[data-message-draft]');
 const send=thread?.querySelector('[data-action="message:send"]');
 if(!draft||!send||send.disabled)return;
 const attachment=document.createElement('input');
 attachment.type='file'; attachment.setAttribute('aria-label','Private attachment');
 draft.after(attachment);
 const status=document.createElement('p');
 status.setAttribute('role','status');
 attachment.after(status);
 draft.disabled=false;
 draft.placeholder='Write a private message';
 send.addEventListener('click',async()=>{
  send.disabled=true;
  try{
   const file=attachment.files[0];
   if(file&&file.size>512*1024)throw new Error('attachment too large');
   await client.send(conversationId,draft.value,file?{name:file.name,bytes:new Uint8Array(await file.arrayBuffer())}:null);
   draft.value='';attachment.value='';status.textContent='Submitted through Wallet.';
  }catch{status.textContent='Message submission could not be confirmed. Check Wallet before retrying.';}
  finally{send.disabled=false;}
 });
 const incoming=new Set((view.envelopes??[]).filter(e=>e.sender?.toLowerCase()!==client.account)
  .map(e=>e.messageId??e.message_id));
 for(const row of thread.querySelectorAll('[data-message-id]')){
  if(!incoming.has(row.dataset.messageId))continue;
  const open=document.createElement('button');
  open.type='button';open.textContent='Open and acknowledge';
  row.append(open);
  open.addEventListener('click',async()=>{
   open.disabled=true;
   try{
    const {content}=await client.receive(conversationId,row.dataset.messageId,{markRead:true});
    const body=document.createElement('p');body.textContent=content.message;row.append(body);
    if(content.attachment){
     const save=document.createElement('button');save.type='button';save.textContent='Save private attachment';row.append(save);
     save.addEventListener('click',()=>{
      const bytes=Uint8Array.from(content.attachment.bytes.match(/../g)??[],pair=>Number.parseInt(pair,16));
      const url=URL.createObjectURL(new Blob([bytes],{type:'application/octet-stream'}));
      const link=document.createElement('a');link.href=url;link.download=content.attachment.name;link.click();
      setTimeout(()=>URL.revokeObjectURL(url),1000);
     });
    }
    open.remove();
   }catch{status.textContent='The private message could not be opened and acknowledged.';open.disabled=false;}
  });
 }
}
