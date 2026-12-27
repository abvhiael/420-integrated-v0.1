import sharp from 'sharp';
// Source artwork is immutable. Repair only the malformed printed glyphs at publication.
// Rectangles include a small parchment margin; feather the patch border to retain texture.
const specs={
 'spades-8':[[[39,40,31,36],[67,105]]],
 'spades-9':[[[38,38,30,35],[39,104]],[[38,38,30,35],[97,103]],[[38,38,30,35],[99,137]],[[38,38,30,35],[67,91]]],
 'hearts-9':[[[39,43,33,34],[68,94]]],
 'clubs-9':[[[38,41,34,34],[68,93]]],
 'diamonds-9':[[[40,35,32,37],[68,89]]],
 'spades-10':[],
 'hearts-a':[[[7,6,39,43],[112,154]]]
};
export const TB_CARD_REPAIRS=Object.freeze(Object.keys(specs).map(n=>'cards/'+n+'.png'));
export async function correctTarabishCard(name,data){
 if(name==='cards/back-tartan.png')return sharp(data).resize(158,209,{fit:'fill'}).png().toBuffer();
 const patches=specs[name.slice(6,-4)];if(!patches)return data;
 const layers=[];
 if(name==='cards/spades-10.png'){
  for(const [left,top,width,height] of [[69,114,31,35],[42,132,31,35],[96,134,31,35]]){
   const raw=await sharp(data).extract({left:53,top:16,width:38,height:18}).resize(width,height,{fit:'fill'}).ensureAlpha().raw().toBuffer();
   for(let j=0;j<height;j++)for(let i=0;i<width;i++)raw[(j*width+i)*4+3]=Math.round(255*Math.min(1,Math.min(i,j,width-1-i,height-1-j)/4));
   layers.push({input:raw,raw:{width,height,channels:4},left,top});
   const pip=await sharp(data).extract({left:46,top:36,width:25,height:28}).ensureAlpha().raw().toBuffer();
   for(let i=0;i<pip.length;i+=4){const light=(pip[i]+pip[i+1]+pip[i+2])/3;pip[i+3]=Math.round(255*Math.max(0,Math.min(1,(175-light)/120)));pip[i]=18;pip[i+1]=19;pip[i+2]=19;}
   layers.push({input:pip,raw:{width:25,height:28,channels:4},left:left+3,top:top+3});
  }
 }
 for(const [[left,top,width,height],[x,y]] of patches){
  const raw=await sharp(data).extract({left,top,width,height}).ensureAlpha().raw().toBuffer();
  for(let j=0;j<height;j++)for(let i=0;i<width;i++){const edge=Math.min(i,j,width-1-i,height-1-j);raw[(j*width+i)*4+3]=Math.round(raw[(j*width+i)*4+3]*Math.min(1,edge/2));}
  layers.push({input:raw,raw:{width,height,channels:4},left:x,top:y});
 }
 return sharp(data).composite(layers).png().toBuffer();
}
