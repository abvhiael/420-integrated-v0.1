import {readConfig,loadBindings} from "./config.mjs";
import {bindProductionRegistry,registryOptions} from "./registry.mjs";
import {bindProductionDomains} from "./domains.mjs";
import {bindPostgresRuntime420} from "./postgres-runtime.mjs";
import {readCreativeConfig,createCreativeReader420} from "./creative-reader.mjs";
import {createHost420} from "./host.mjs";
let host;
try{
 const config=readConfig(process.env);
 if(config.production)registryOptions(config,process.env);
 const creativeReader=config.production?createCreativeReader420(config,readCreativeConfig(config,process.env)):null;
 const supplied=await loadBindings(config,Object.freeze({creativeReader}));
 const qualified=config.production?Object.freeze({...supplied,checkDependencies:async c=>{await creativeReader.verifyDeployment();return await supplied.checkDependencies(c)===true}}):supplied;
 const bindings=bindProductionDomains(config,bindProductionRegistry(config,bindPostgresRuntime420(config,qualified,process.env),process.env));
 host=await createHost420(config,bindings);
 await host.start();
 console.log("420Hz service listening");
 const shutdown=async()=>{const timeout=setTimeout(()=>process.exit(1),15000);timeout.unref();try{await host.stop();clearTimeout(timeout)}catch{process.exitCode=1}};
 process.once("SIGTERM",shutdown);process.once("SIGINT",shutdown);
}catch{console.error("420Hz startup rejected: incomplete configuration or unavailable canonical dependencies");if(host)await host.stop().catch(()=>{});process.exitCode=1}
