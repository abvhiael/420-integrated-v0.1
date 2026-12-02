// BG-2.3: source pixel geometry surveyed from exact 2242x1348 PNG.
export const BOARD=Object.freeze({width:2242,height:1348,blob:'287e35c37b13a544af211a0f9bbc6b3dcd0a586c',src:'/assets/games/backgammon/backgammon-board.png'});
// Half-resolution survey: left base, right base, base y, tip x, tip y.
const survey=[[130,198,572,171,371],[198,266,572,239,371],[266,333,572,301,371],[333,399,572,365,371],[399,466,572,431,371],[466,530,572,497,371],[625,690,572,657,371],[690,755,572,718,371],[755,820,572,782,371],[820,885,572,845,371],[885,950,572,909,371],[950,1012,572,972,371],[927,985,67,964,252],[867,927,67,902,252],[807,867,67,839,252],[745,807,67,779,252],[684,745,67,716,252],[622,684,67,655,252],[460,522,67,493,252],[398,460,67,429,252],[335,398,67,365,252],[272,335,67,301,252],[209,272,67,238,252],[145,209,67,174,252]];
export const POINTS=Object.freeze(survey.map(([l,r,y,tx,ty],index)=>{
 const center=(l+r)/2,dir=Math.sign(ty-y);
 const stack=Array.from({length:15},(_,i)=>{const d=29+Math.min(i,4)*29+Math.max(0,i-4)*3;return Object.freeze({x:Math.round(2*(center+(tx-center)*d/Math.abs(ty-y))),y:2*(y+dir*d)});});
 return Object.freeze({index,printed:index+1,quadrant:Math.floor(index/6),polygon:Object.freeze([[2*l,2*y],[2*r,2*y],[2*tx,2*ty]].map(Object.freeze)),stack:Object.freeze(stack)});
}));
const rect=(x,y,w,h)=>Object.freeze({x:2*x,y:2*y,width:2*w,height:2*h});
export const REGIONS=Object.freeze({bar:rect(548,141,48,336),barSlots:Object.freeze([rect(551,344,41,128),rect(551,145,41,128)]),off:Object.freeze([rect(39,366,51,175),rect(1027,81,49,168)]),spareOff:Object.freeze([rect(48,81,51,168),rect(1037,366,49,175)]),dice:Object.freeze([rect(178,269,66,66),rect(864,269,66,66)]),cube:Object.freeze([rect(30,263,66,78),rect(1022,263,72,78),rect(550,280,47,58)])});
export function orient(p,seat=0){if(![0,1].includes(seat))throw new RangeError('seat');return seat?{x:BOARD.width-p.x,y:BOARD.height-p.y}:{x:p.x,y:p.y};}
export function orientRect(r,seat=0){return {...r,...orient(seat?{x:r.x+r.width,y:r.y+r.height}:r,seat)};}
export function pointAnchor(index,depth=0,seat=0){if(!Number.isInteger(index)||!POINTS[index]||!Number.isInteger(depth)||depth<0||depth>14)throw new RangeError('point/depth');return orient(POINTS[index].stack[depth],seat);}
export function pointPolygon(index,seat=0){if(!POINTS[index])throw new RangeError('point');return POINTS[index].polygon.map(([x,y])=>orient({x,y},seat));}
export function regionAnchor(r,depth=0,seat=0){if(!Number.isInteger(depth)||depth<0||depth>14)throw new RangeError('depth');return orient({x:r.x+r.width/2,y:Math.round(r.y+r.height*(.13+depth*.74/14))},seat);}
export function pointAt(x,y,seat=0){const p=orient({x,y},seat);for(const q of POINTS){const v=q.polygon;const signs=v.map((a,i)=>{const b=v[(i+1)%3];return(b[0]-a[0])*(p.y-a[1])-(b[1]-a[1])*(p.x-a[0]);});if(signs.every(n=>n>=0)||signs.every(n=>n<=0))return q.index;}return null;}
export function boardOverlay(position,seat=0,legal=[]){
 const items=[];const add=(p,kind,size,attr)=>items.push('<g transform="translate('+p.x+' '+p.y+')" '+attr+'><image href="'+BOARD.src.replace('backgammon-board.png',kind+'.png')+'" x="'+(-size/2)+'" y="'+(-size/2)+'" width="'+size+'" height="'+size+'"/></g>');
 const highlights=legal.map(i=>'<polygon data-destination="'+i+'" points="'+pointPolygon(i,seat).map(p=>p.x+','+p.y).join(' ')+'" fill="#f5c84b" fill-opacity=".25" stroke="#f5c84b" stroke-width="3"/>').join('');
 const checker=s=>s===0?'backgammon-checker-green-top':'backgammon-checker-ivory-top';
 position.points.forEach((n,i)=>{if(!Number.isInteger(n)||Math.abs(n)>15)throw new RangeError('count');for(let d=0;d<Math.abs(n);d++)add(pointAnchor(i,d,seat),checker(n>0?0:1),112,'data-point="'+i+'" data-depth="'+d+'"');});
 for(const [key,regions] of [['bar',REGIONS.barSlots],['off',REGIONS.off]])for(let s=0;s<2;s++){const n=position[key][s];if(!Number.isInteger(n)||n<0||n>15)throw new RangeError(key);for(let d=0;d<n;d++)add(regionAnchor(regions[s],d,seat),checker(s),key==='bar'?75:90,'data-'+key+'="'+s+'" data-depth="'+d+'"');}
 for(const [i,die] of (position.dice??[]).entries()){if(i>1||!Number.isInteger(die)||die<1||die>6)throw new RangeError('die');const r=REGIONS.dice[i];add(orient({x:r.x+r.width/2,y:r.y+r.height/2},seat),'backgammon-die-'+die,110,'data-die="'+i+'"');}
 if(position.cube){const {value,owner}=position.cube;if(![1,2,4,8,16,32,64].includes(value)||![-1,0,1].includes(owner))throw new RangeError('cube');const r=REGIONS.cube[owner===-1?2:owner];if(value===1){const p=orient({x:r.x+r.width/2,y:r.y+r.height/2},seat);items.push('<g data-cube="true" transform="translate('+p.x+' '+p.y+')"><rect x="-40" y="-40" width="80" height="80" rx="8" fill="#e5d5ad" stroke="#352817" stroke-width="4"/><text text-anchor="middle" y="16" font-size="48" fill="#352817">1</text></g>');}else add(orient({x:r.x+r.width/2,y:r.y+r.height/2},seat),'backgammon-doubling-cube-'+value,88,'data-cube="true"');}
 return '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 2242 1348" style="display:block;width:100%;height:auto" role="img" aria-label="Backgammon board coordinate preview"><image href="'+BOARD.src+'" width="2242" height="1348"'+(seat?' transform="rotate(180 1121 674)"':'')+'/>'+highlights+items.join('')+'</svg>';
}
