import {readConfig} from "./config.mjs";
import {postgresOptions,createRuntimePool,migrateRuntime420} from "./postgres-runtime.mjs";
let pool;
try{
 const config=readConfig(process.env);if(!config.production)throw Error("production configuration required");
 const options=postgresOptions(process.env);pool=createRuntimePool(options);
 await migrateRuntime420({pool,config,key:options.key});
 console.log("420Hz runtime migration verified");
}catch{console.error("420Hz runtime migration rejected");process.exitCode=1}
finally{if(pool)await pool.end()}
