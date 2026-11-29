import test from 'node:test';
import assert from 'node:assert/strict';
import {checkersBoardGeometry,checkersVisualActions,checkersTransition,checkersPreviewState} from '../core/checkers-board.js';
import {SQUARES,BOARD_SIZE} from '../core/checkers-art.js';
const state=(pieces,patch={})=>({...checkersPreviewState(),board:Array.from({length:64},(_,i)=>pieces[i]??''),...patch});
test('CK-4.1 exact surveyed bounds and rotation at desktop tablet mobile widths',()=>{
 for(let i=0;i<64;i++){
  const s=SQUARES[i],a=checkersBoardGeometry(i),b=checkersBoardGeometry(i,'black');
  assert.equal(a.x,s.x);assert.equal(a.y,s.y);
  assert.equal(a.x+b.x,BOARD_SIZE[0]);assert.equal(a.y+b.y,BOARD_SIZE[1]);
  for(const width of [320,390,768,1366,1920]){
   const scale=width/BOARD_SIZE[0];assert.ok(a.pieceWidth*scale<a.width*scale);
   assert.ok(a.pieceHeight*scale<a.height*scale);
   assert.ok(Math.abs(a.pieceWidth-a.pieceHeight)<1e-8);
  }
 }
 assert.throws(()=>checkersBoardGeometry(64));assert.throws(()=>checkersBoardGeometry(0,'invalid'));
});
test('CK-4.1 compulsory captures and continuation presentation',()=>{
 const a=state({17:'b',21:'b',26:'r',44:'r',62:'R'});
 assert.deepEqual(checkersVisualActions(a),[{type:'move',from:17,to:35}]);
 const b=state({35:'b',21:'b',44:'r',62:'R'},{revision:1,continuation:35});
 assert.deepEqual(checkersVisualActions(b),[{type:'move',from:35,to:53}]);
 assert.deepEqual(checkersTransition(a,b),{type:'move',from:17,to:35,removed:26,promoted:false});
 const c=state({53:'b',21:'b',62:'R'},{revision:2,turn:'red'});
 assert.deepEqual(checkersTransition(b,c),{type:'move',from:35,to:53,removed:44,promoted:false});
 assert.equal(checkersTransition(a,c),null);
 assert.equal(checkersTransition(b,a),null);
});
test('CK-4.1 both colors promote and kings move backward',()=>{
 const a=state({42:'b',51:'r',1:'R'});
 const b=state({60:'B',1:'R'},{revision:1,turn:'red'});
 assert.deepEqual(checkersTransition(a,b),{type:'move',from:42,to:60,removed:51,promoted:true});
 const c=state({10:'r',62:'B'},{turn:'red'});
 const d=state({1:'R',62:'B'},{revision:1,turn:'black'});
 assert.deepEqual(checkersTransition(c,d),{type:'move',from:10,to:1,removed:null,promoted:true});
 assert.ok(checkersVisualActions(state({35:'B',62:'R'})).some(m=>m.to<35));
 assert.deepEqual(checkersVisualActions({...d,phase:'finished',turn:null,winner:'red'}),[]);
 assert.equal(checkersTransition(a,{...b,board:a.board}),null);
});
