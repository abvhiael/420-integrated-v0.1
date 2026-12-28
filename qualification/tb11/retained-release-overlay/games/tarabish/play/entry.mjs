import {mountTable} from "./table.mjs";
import {createLocalHost} from "./local-session.mjs";
let storage;try{storage=globalThis.localStorage;}catch{}
mountTable(document.querySelector("#tb-shell"),{host:createLocalHost({storage})});
