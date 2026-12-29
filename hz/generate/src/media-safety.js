// Bounded PCM and inert structured artifacts. Never execute embedded content.
const invalid=()=>{throw Object.assign(Error("UNSAFE_MEDIA"),{code:"MALFORMED_RESULT"})};
const textDecoder=new TextDecoder("utf-8",{fatal:true});
export function boundedJson420(value,{maxDepth=24,maxNodes=8192,maxKeys=256}={}){
 let count=0;const visit=(v,d)=>{
  if(++count>maxNodes||d>maxDepth)invalid();
  if(v===null||typeof v==="boolean"||typeof v==="string")return;
  if(typeof v==="number"){if(!Number.isFinite(v))invalid();return}
  if(!v||typeof v!=="object")invalid();
  const keys=Object.keys(v);if(keys.length>(Array.isArray(v)?2048:maxKeys))invalid();
  for(const k of keys){if(k==="__proto__"||k==="constructor"||k==="prototype"||k.length>256)invalid();visit(v[k],d+1)}
 };visit(value,0);return value;
}
export function validatePcmWave420(b){
 if(!Buffer.isBuffer(b)||b.length<44||b.length>32*1024*1024||b.toString("ascii",0,4)!=="RIFF"||b.readUInt32LE(4)!==b.length-8||b.toString("ascii",8,12)!=="WAVE")invalid();
 let fmt=null,data=null,offset=12,chunks=0;
 while(offset<b.length){
  if(++chunks>8||offset+8>b.length)invalid();
  const kind=b.toString("ascii",offset,offset+4),size=b.readUInt32LE(offset+4),start=offset+8,end=start+size,next=end+(size%2);
  if(next>b.length)invalid();
  if(kind==="fmt "){
   if(fmt||data!==null||size!==16||b.readUInt16LE(start)!==1)invalid();
   const channels=b.readUInt16LE(start+2),sampleRate=b.readUInt32LE(start+4),byteRate=b.readUInt32LE(start+8),align=b.readUInt16LE(start+12),bits=b.readUInt16LE(start+14);
   if(![1,2].includes(channels)||sampleRate<8000||sampleRate>96000||![16,24,32].includes(bits)||align!==channels*bits/8||byteRate!==sampleRate*align)invalid();
   fmt={channels,sampleRate,byteRate,align,bits};
  }else if(kind==="data"){if(!fmt||data!==null||!size||size%fmt.align)invalid();data=size}
  else invalid();
  offset=next;
 }
 if(!fmt||data===null||offset!==b.length)invalid();
 return Object.freeze({...fmt,frames:data/fmt.align,durationMs:Math.round(data*1000/fmt.byteRate)});
}
export function validateArtifactBytes420(kind,b){
 if(!Buffer.isBuffer(b)||b.length===0||b.length>32*1024*1024)invalid();
 if(kind==="MIX"||kind==="STEM")return validatePcmWave420(b);
 if(kind==="LYRICS_TIMING"){
  if(b.length>1024*1024)invalid();let parsed;try{parsed=JSON.parse(textDecoder.decode(b))}catch{invalid()}
  if(!parsed||Array.isArray(parsed)||typeof parsed!=="object")invalid();boundedJson420(parsed);return;
 }
 if(kind==="ARTWORK"){
  // Approved local provider emits this inert rectangle-only SVG grammar.
  // Other formats require a separately qualified scanner/decoder.
  if(b.length>4096)invalid();let x;try{x=textDecoder.decode(b)}catch{invalid()}
  const m=/^<svg xmlns="http:\/\/www\.w3\.org\/2000\/svg" width="([1-9]\d{0,3})" height="([1-9]\d{0,3})"><rect width="([1-9]\d{0,3})" height="([1-9]\d{0,3})" fill="#[0-9a-fA-F]{6}"\/><\/svg>$/.exec(x);
  if(!m||m.slice(1).some(n=>Number(n)>4096)||m[1]!==m[3]||m[2]!==m[4])invalid();return;
 }
 invalid();
}
