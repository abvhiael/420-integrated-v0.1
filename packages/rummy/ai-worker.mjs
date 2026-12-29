import {decide} from './ai.mjs';
self.onmessage=({data})=>{try{self.postMessage({id:data.id,action:decide(data.observation,data.level,data.seed)})}catch{self.postMessage({id:data.id,error:'AI_FAILED'})}};
