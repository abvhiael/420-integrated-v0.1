import {readConfig} from "./config.mjs";
import {postgresOptions,createRuntimePool,backupRuntime420,restoreRuntime420} from "./postgres-runtime.mjs";
import {readFile,writeFile} from "node:fs/promises";
let pool;
try{
 const [action,path]=process.argv.slice(2);
 if(!["backup","restore"].includes(action)||!path||process.argv.length!==4)throw Error("USAGE");
 const config=readConfig(process.env);if(!config.production)throw Error("INVALID_CONFIG");
 const options=postgresOptions(process.env);pool=createRuntimePool(options);
 if(action==="backup")await writeFile(path,await backupRuntime420({pool,config,key:options.key}),{flag:"wx",mode:0o600});
 else {
  const expectedSha256=process.env.HZ_RESTORE_EXPECTED_SHA256,minimumRevision=process.env.HZ_RESTORE_MIN_REVISION;
  if(!/^[0-9a-f]{64}$/.test(expectedSha256??"")||! /^(0|[1-9][0-9]{0,18})$/.test(minimumRevision??""))throw Error("RESTORE_AUTHORIZATION_REQUIRED");
  await restoreRuntime420({pool,config,key:options.key,backup:await readFile(path),expectedSha256,minimumRevision});
 }
 console.log("420Hz runtime "+action+" verified");
}catch{console.error("420Hz runtime backup/restore rejected");process.exitCode=1}
finally{if(pool)await pool.end()}
