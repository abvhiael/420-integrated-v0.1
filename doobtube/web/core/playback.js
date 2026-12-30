// DT-R10: a locator is a short-lived Media-owner response, not a general URL.
// Never place a wallet credential or arbitrary owner/provider origin in src.
export function verifiedPlaybackLocator(grant,asset,origin,now=Date.now()){
  if(!asset||asset.status!=='PUBLISHED'||!/^dt-[0-9a-f]{64}$/.test(asset.id)||!['PUBLIC','PRIVATE','UNLISTED'].includes(asset.visibility))throw Error('Video not published');
  if(!grant||grant.version!==asset.version||grant.mime_type!==asset.mime_type||!['video/mp4','video/webm'].includes(grant.mime_type))throw Error('Publication changed');
  const prefix='/native/media/v1/playback/'+asset.id+'/';
  if(typeof grant.path!=='string'||!grant.path.startsWith(prefix)||!(/^[A-Za-z0-9_-]{1,512}\.[A-Za-z0-9_-]{43}$/).test(grant.path.slice(prefix.length)))throw Error('Untrusted playback path');
  const expiry=Date.parse(grant.expires_at);
  if(!Number.isFinite(expiry)||expiry<=now||expiry-now>121000)throw Error('Playback locator expired');
  const url=new URL(grant.path,origin);
  if(url.origin!==new URL(origin).origin||url.search||url.hash||url.username||url.password)throw Error('Untrusted playback origin');
  return {url:url.href,expiry};
}
