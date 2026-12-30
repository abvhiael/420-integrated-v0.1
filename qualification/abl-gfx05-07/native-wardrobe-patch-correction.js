// Native-resolution source-patch correction for GFX-05.07.
// Exact source geometry and alpha are retained. Source rectangles are sampled from the matching canonical neutral.
// Rectangles use [x0,y0,x1,y1] (exclusive end). Feather is only inside the target patch.
// No changes to canvas, pose, silhouette, anatomy or unrelated pixels.
function restorePatch(dst,src,sr,dr,feather=4){
 const [sx,sy,ex,ey]=sr,[dx,dy,fx,fy]=dr;
 const sw=ex-sx,sh=ey-sy,dw=fx-dx,dh=fy-dy;
 if(sw<=0||sh<=0||dw<=0||dh<=0||sx<0||sy<0||ex>src.w||ey>src.h||dx<0||dy<0||fx>dst.w||fy>dst.h)throw Error("patch bounds");
 let changed=0;
 for(let y=0;y<dh;y++)for(let x=0;x<dw;x++){
  let u=Math.max(0,Math.min(sw-1,(x+.5)*sw/dw-.5)),v=Math.max(0,Math.min(sh-1,(y+.5)*sh/dh-.5));
  let i=Math.floor(u),j=Math.floor(v),a=u-i,b=v-j,ii=Math.min(i+1,sw-1),jj=Math.min(j+1,sh-1);
  let p0=((sy+j)*src.w+sx+i)*4,p1=((sy+j)*src.w+sx+ii)*4,p2=((sy+jj)*src.w+sx+i)*4,p3=((sy+jj)*src.w+sx+ii)*4;
  let off=((dy+y)*dst.w+dx+x)*4;
  if(dst.pixels[off+3]<250||Math.min(src.pixels[p0+3],src.pixels[p1+3],src.pixels[p2+3],src.pixels[p3+3])<250)continue;
  let opacity=Math.min(1,(x+1)/feather,(y+1)/feather,(dw-x)/feather,(dh-y)/feather);
  for(let c=0;c<3;c++){let q=(src.pixels[p0+c]*(1-a)+src.pixels[p1+c]*a)*(1-b)+(src.pixels[p2+c]*(1-a)+src.pixels[p3+c]*a)*b;let old=dst.pixels[off+c];dst.pixels[off+c]=Math.round(old*(1-opacity)+q*opacity);if(dst.pixels[off+c]!==old)changed++}
 }
 return changed;
}
function verifyCorrection(original,decoded,patches){if(original.w!==decoded.w||original.h!==decoded.h)throw Error("dimension drift");let changes=0;for(let y=0;y<original.h;y++)for(let x=0;x<original.w;x++){let i=(y*original.w+x)*4;if(original.pixels[i+3]!==decoded.pixels[i+3])throw Error("alpha drift");let diff=false;for(let c=0;c<3;c++)if(original.pixels[i+c]!==decoded.pixels[i+c])diff=true;if(diff){changes++;if(!patches.some(r=>x>=r[0]&&x<r[2]&&y>=r[1]&&y<r[3]))throw Error("nonlocal modification")}}return changes}
