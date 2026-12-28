import {readConfig,loadBindings} from "./config.mjs";
import {bindProductionRegistry,registryOptions} from "./registry.mjs";
import {bindProductionDomains} from "./domains.mjs";
import {bindPostgresRuntime420} from "./postgres-runtime.mjs";
import {createHost420} from "./host.mjs";
let host;
try{
 const config=readConfig(process.env);
 if(config.production)registryOptions(config,process.env);
 const bindings=bindProductionDomains(config,bindProductionRegistry(config,bindPostgresRuntime420(config,await loadBindings(config),process.env),process.env));
 host=await createHost420(config,bindings);
 await host.start();
 console.log("420Hz service listening");
 const shutdown=async()=>{const timeout=setTimeout(()=>process.exit(1),15000);timeout.unref();try{await host.stop();clearTimeout(timeout)}catch{process.exitCode=1}};
 process.once("SIGTERM",shutdown);process.once("SIGINT",shutdown);
}catch{console.error("420Hz startup rejected: incomplete configuration or unavailable canonical dependencies");if(host)await host.stop().catch(()=>{});process.exitCode=1}
