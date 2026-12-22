import {chooseComputerAction,fallbackAction} from './mahjong-computer.js';
self.onmessage=({data})=>{const {id,observation,difficulty,seed}=data;try{self.postMessage({id,command:chooseComputerAction(observation,difficulty,seed)});}catch{self.postMessage({id,command:fallbackAction(observation),fallback:true});}};
