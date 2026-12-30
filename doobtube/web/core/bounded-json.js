// Bound decoded response bytes before allocation and parsing; fetch streams
// are already decompressed by the browser. Never fall back to an unbounded read.
export async function boundedJSON(response,maxBytes,label='JSON'){
  if(!Number.isSafeInteger(maxBytes)||maxBytes<1)throw Error('Invalid response limit');
  const media=(response.headers?.get('content-type')||'').split(';',1)[0].trim().toLowerCase();
  const reject=async(message)=>{try{await response.body?.cancel();}catch{}throw Error(message);};
  if(media!=='application/json')return reject(label+' response type rejected');
  const length=response.headers.get('content-length');
  if(length!==null&&(!/^\d+$/.test(length)||!Number.isSafeInteger(Number(length))||Number(length)>maxBytes))return reject(label+' response too large');
  if(!response.body?.getReader)return reject(label+' response stream unavailable');
  const reader=response.body.getReader(),decoder=new TextDecoder('utf-8',{fatal:true});
  let count=0;const parts=[];
  try{
    while(true){
      const {done,value}=await reader.read();
      if(done)break;
      if(!(value instanceof Uint8Array)||value.byteLength>maxBytes-count)throw Error(label+' response too large');
      count+=value.byteLength;parts.push(decoder.decode(value,{stream:true}));
    }
    parts.push(decoder.decode());
    return JSON.parse(parts.join(''));
  }catch(e){try{await reader.cancel();}catch{}throw Error(e.message.includes('response too large')?label+' response too large':label+' invalid response');}
  finally{reader.releaseLock();}
}
