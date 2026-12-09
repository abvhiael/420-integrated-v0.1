import {creativeRelease, fetchVerifiedCreative, verifyCreativeAccess} from './core/cannaseur-creative.js';

export function mountCannaseurCreative({document, provider, release, base, fetchImpl=fetch}) {
  const form=document.querySelector('#creative-form');
  const input=document.querySelector('#campaign-id');
  const status=document.querySelector('#creative-status');
  const view=document.querySelector('#creative-view');
  if (!release || !provider?.request || !provider.on) return;
  form.hidden=false;
  status.textContent='Enter an opted-in campaign ID to view its creative.';
  let generation=0, imageUrl, timer, controller;

  function stop(message='Creative hidden.') {
    generation++;
    clearTimeout(timer);
    controller?.abort();
    view.replaceChildren();
    if (imageUrl) URL.revokeObjectURL(imageUrl);
    imageUrl=undefined;
    status.textContent=message;
  }

  async function access(campaignId, account) {
    let limit;
    try {
      return await Promise.race([
        verifyCreativeAccess({provider,release,campaignId,account}),
        new Promise((_,reject)=>{limit=setTimeout(()=>reject(new Error('Campaign verification timed out')),3000);})
      ]);
    } finally {
      clearTimeout(limit);
    }
  }

  async function refresh(campaignId, proof, current) {
    if (current !== generation) return;
    try {
      const next=await access(campaignId,proof.account);
      if (current !== generation) return;
      if (next.hash !== proof.hash) throw new Error('Creative commitment changed');
      timer=setTimeout(()=>void refresh(campaignId,proof,current),2000);
    } catch {
      if (current === generation) stop('Creative hidden. Campaign or consent could not be verified.');
    }
  }

  form.addEventListener('submit',async event=>{
    event.preventDefault();
    stop('Checking campaign and consent…');
    const current=generation;
    const campaignId=input.value.trim();
    try {
      const proof=await access(campaignId);
      if (current !== generation) return;
      controller=new AbortController();
      const expires=setTimeout(()=>controller.abort(),5000);
      let blob;
      try {
        blob=await fetchVerifiedCreative(proof.hash,{base,fetchImpl,signal:controller.signal});
      } finally {
        clearTimeout(expires);
      }
      if (current !== generation) return;
      const latest=await access(campaignId,proof.account);
      if (current !== generation) return;
      if (latest.hash !== proof.hash) throw new Error('Creative commitment changed');

      imageUrl=URL.createObjectURL(blob);
      const img=document.createElement('img');
      img.alt='Cannaseur sponsor creative';
      img.addEventListener('error',()=>{if(current===generation)stop('Creative unavailable.');},{once:true});
      img.src=imageUrl;
      view.replaceChildren(img);
      status.textContent='Showing verified campaign creative.';
      timer=setTimeout(()=>void refresh(campaignId,proof,current),2000);
    } catch {
      if (current === generation) stop('Creative unavailable. Check the campaign, connected account and opt-in.');
    }
  });
  input.addEventListener('input',()=>stop());
  document.querySelector('#stop-creative').addEventListener('click',()=>stop());
  for (const event of ['accountsChanged','chainChanged','disconnect']) {
    provider.on(event,()=>stop('Wallet changed. Verify the campaign again.'));
  }
  document.addEventListener('visibilitychange',()=>{if (document.hidden) stop();});
}

if (typeof document !== 'undefined') {
  try {
    const response=await fetch('./runtime-config.json',{
      credentials:'omit',redirect:'error',mode:'same-origin',referrerPolicy:'no-referrer',cache:'no-store'
    });
    if (response.ok) mountCannaseurCreative({
      document,provider:globalThis.ethereum,release:creativeRelease(await response.json()),base:location.href
    });
  } catch {
    // Leave the bundled disabled state visible.
  }
}
