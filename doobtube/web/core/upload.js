// Whole-file bytes are never materialized in the browser. The owner verifies
// the full digest against the canonical manifest; each bounded part has its
// own SHA-256 and exact offset. No authority-bearing browser persistence.
const CHUNK=48*1024, MAX=16*1024*1024;
const WORD=/^0x[0-9a-f]{64}$/;
const HASH=/^[0-9a-f]{64}$/;
export function admissionFromForm(form,file){
  if(!(file instanceof Blob)||!['video/mp4','video/webm'].includes(file.type)||file.size<1||file.size>MAX)throw Error('Select an MP4 or WebM file of at most 16 MiB');
  const out={mime_type:file.type,size_bytes:file.size,visibility:String(form.get('visibility'))};
  if(!['PRIVATE','PUBLIC','UNLISTED'].includes(out.visibility))throw Error('Invalid visibility');
  for(const [name,field] of Object.entries({object_id:'objectId',manifest_id:'manifestId',agreement_id:'agreementId',capacity_reservation_id:'capacityReservationId',commitment_id:'commitmentId',node_id:'nodeId',rights_subject_id:'rightsSubjectId',right_id:'rightId'})){
    const v=String(form.get(field)||'').trim().toLowerCase();if(!WORD.test(v)||v==='0x'+'0'.repeat(64))throw Error('A canonical '+field+' is required');out[name]=v;
  }
  out.sha256=String(form.get('sha256')||'').trim().toLowerCase().replace(/^0x/,'');if(!HASH.test(out.sha256))throw Error('Canonical SHA-256 digest required');
  return out;
}
function checked(v,a,id){
  if(!v||!HASH.test(v.upload_id)||id&&v.upload_id!==id||typeof v.asset_id!=='string'||!Number.isSafeInteger(v.offset)||v.offset<0||v.offset>a.size_bytes||v.size_bytes!==a.size_bytes||v.chunk_bytes!==CHUNK||!['RECEIVING','INGESTING','STORED_PENDING_CONFIRM','STORED'].includes(v.state))throw Error('Invalid scoped owner upload response');
  if(v.state!=='STORED'&&(!Number.isFinite(Date.parse(v.expires_at))||Date.parse(v.expires_at)<=Date.now()))throw Error('Upload authorization expired; re-admit');
  return v;
}
function key(){return crypto.randomUUID();}
export async function transferScopedUpload(media,admission,file,guard,progress=()=>{}){
  if(!(file instanceof Blob)||file.size!==admission.size_bytes||file.type!==admission.mime_type||file.size>MAX)throw Error('File no longer matches admission');
  guard();let v=checked(await media.admitUpload(admission,key()),admission);const id=v.upload_id;guard();progress(v);
  // Lost acknowledgements are recovered from the persisted owner offset.
  // Reselecting the same canonical placement after browser restart resumes.
  if(v.state==='RECEIVING'){
    while(v.offset<file.size){
      guard();const offset=v.offset,end=Math.min(offset+CHUNK,file.size);
      const bytes=new Uint8Array(await file.slice(offset,end).arrayBuffer());
      const digest=Array.from(new Uint8Array(await crypto.subtle.digest('SHA-256',bytes)),x=>x.toString(16).padStart(2,'0')).join('');
      guard();const body={offset,data:btoa(String.fromCharCode(...bytes)),sha256:digest};
      const next=checked(await media.appendUpload(id,body,key()),admission,id);guard();
      if(next.offset!==end||next.state!=='RECEIVING')throw Error('Owner offset did not acknowledge exact part');
      v=next;progress(v);
    }
  }
  guard();v=checked(await media.finishUpload(id,key()),admission,id);guard();
  if(v.state!=='STORED'||v.offset!==file.size)throw Error('Canonical custody confirmation pending');
  progress(v);return v;
}
