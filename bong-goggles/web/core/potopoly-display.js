// PT-14: fixed backing-store and texture bounds; zoom only the board, never the page.
export function lowDevice(win=globalThis){const n=win.navigator;return (Number.isFinite(n?.deviceMemory)&&n.deviceMemory<=4)||(Number.isFinite(n?.hardwareConcurrency)&&n.hardwareConcurrency<=2);}
export function mountDisplay(root,onQuality=()=>{}){
 const win=root.ownerDocument.defaultView,view=root.querySelector('.pt-board-viewport'),zoom=root.querySelector('#pt-board-zoom'),quality=root.querySelector('#pt-render-quality');
 let low=lowDevice(win);
 zoom.addEventListener('change',()=>{view.dataset.zoom=zoom.value;});
 quality.addEventListener('change',()=>{low=quality.value==='auto'?lowDevice(win):quality.value==='low';root.dataset.renderQuality=low?'low':'full';onQuality(low);});
 view.dataset.zoom=zoom.value;root.dataset.renderQuality=low?'low':'full';
 return Object.freeze({get low(){return low;}});
}
export function setCanvasResolution(canvas,width,height,low=false){
 const w=Math.ceil(width*(low?.5:1)),h=Math.ceil(height*(low?.5:1));
 if(canvas.width!==w)canvas.width=w;if(canvas.height!==h)canvas.height=h;
 const ctx=canvas.getContext('2d');ctx.setTransform(w/width,0,0,h/height,0,0);return ctx;
}
export function boundedTexture(win,img,max=128){
 const width=img.naturalWidth,height=img.naturalHeight,scale=Math.min(1,max/Math.max(width,height));
 const canvas=win.document.createElement('canvas');canvas.width=Math.max(1,Math.round(width*scale));canvas.height=Math.max(1,Math.round(height*scale));
 canvas.getContext('2d').drawImage(img,0,0,canvas.width,canvas.height);return canvas;
}
