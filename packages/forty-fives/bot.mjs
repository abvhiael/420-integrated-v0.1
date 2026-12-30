import {dispatch} from './engine.mjs';
import {observeForBot} from './bot-observation.mjs';
import {chooseBotAction} from './bot-policy.mjs';
export {observeForBot,chooseBotAction};
export {difficulties} from './bot-policy.mjs';
// Authority adapter: only the sanitized observation crosses into policy.
export function playBotTurn(state,difficulty='standard',seed=0){return dispatch(state,chooseBotAction(observeForBot(state,state.active),difficulty,seed));}
