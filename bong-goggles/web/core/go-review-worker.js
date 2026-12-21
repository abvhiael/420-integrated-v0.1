import {goReviewFrame,goReviewSGF,goReviewCoordinate} from './go-review.js';
import {replay} from './go-engine.js';
import {chooseGoMove} from './go-bot.js';
self.onmessage=({data:m})=>{try{
 if(m.type==='frame')self.postMessage({id:m.id,frame:goReviewFrame(m.record,m.index)});
 else if(m.type==='sgf')self.postMessage({id:m.id,sgf:goReviewSGF(m.record)});
 else if(m.type==='analysis'){
  const f=goReviewFrame(m.record,m.index);if(!m.record.terminal||f.phase!=='active')throw Error('Analysis is available for active positions in completed games only');
  const s=replay(m.record.config,m.record.history.slice(0,m.index)),a=chooseGoMove(s,'medium',0).action;
  self.postMessage({id:m.id,analysis:'Computer suggestion (heuristic, not authoritative): '+(a.type==='pass'?'Pass':goReviewCoordinate(a.point))});
 }else throw Error('Unknown review operation');
 }catch(e){self.postMessage({id:m.id,error:String(e.message??e)})}};
