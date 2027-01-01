import test from "node:test";
import assert from "node:assert/strict";
import fs from "node:fs";
import {createApiClient} from "../api-client.js";
test("notification preferences and opening use current same-origin authority",async()=>{
 const calls=[];
 const api=createApiClient({apiBase:"/api/puffbuddies/v1",fetchImpl:async(url,opts)=>{calls.push({url,opts});return {ok:true,status:200,json:async()=>({authorityGeneration:1})}}});
 await api.notifications();await api.notificationPreferences();await api.saveNotificationPreferences({matches:false,messages:true,account:true,safety:true});await api.openNotification("a".repeat(64));
 assert.equal(calls.length,4);
 for(const x of calls){assert.equal(x.opts.credentials,"same-origin");assert.equal(x.opts.cache,"no-store")}
 assert.equal(JSON.parse(calls[3].opts.body).notificationId,"a".repeat(64));
 assert.ok(calls[2].opts.headers["Idempotency-Key"]);assert.ok(calls[3].opts.headers["Idempotency-Key"]);
});
test("browser renders current non-authoritative notification actions and clears hidden views",()=>{
 const app=fs.readFileSync(new URL("../app.js",import.meta.url),"utf8");
 for(const token of ["clearNotices","notificationRequest","api.openNotification","item.authoritative!==false","visibilitychange","result.route"])assert.ok(app.includes(token),token);
 const html=fs.readFileSync(new URL("../index.html",import.meta.url),"utf8");
 for(const token of ["notification-unread","notification-preferences","load-notification-preferences"])assert.ok(html.includes(token),token);
});
