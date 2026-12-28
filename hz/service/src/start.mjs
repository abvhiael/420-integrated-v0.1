import {readConfig,loadBindings} from "./config.mjs";
import {bindProductionRegistry,registryOptions} from "./registry.mjs";
import {bindProductionDomains} from "./domains.mjs";
import {bindPostgresRuntime420} from "./postgres-runtime.mjs";
import {readCreativeConfig,createCreativeReader420} from "./creative-reader.mjs";
import {createHost420} from "./host.mjs";
import {createCanonicalReaders420} from "./canonical-readers.mjs";
import {bindCanonicalPlayback420} from "./playback-adapter.mjs";
import {bindCanonicalAuthorization420} from "./authorization.mjs";
import {bindCanonicalCompute420} from "./compute-execution.mjs";
import {bindResourcePrivateStorage420} from "./resource-private-storage.mjs";
let host;
try{
 const config=readConfig(process.env);
 if(config.production)registryOptions(config,process.env);
 const creativeReader=config.production?createCreativeReader420(config,readCreativeConfig(config,process.env)):null;
 const readers=config.production?createCanonicalReaders420(config,process.env):null;
 const supplied=await loadBindings(config,Object.freeze({creativeReader,...readers}));
 const computeBound=await bindCanonicalCompute420(config,supplied,readers,process.env);
 const authorizationBound=bindCanonicalAuthorization420(config,computeBound,readers,process.env);
 const playbackBound=config.production?bindCanonicalPlayback420(config,authorizationBound,readers,creativeReader):authorizationBound;
 const qualified=config.production?Object.freeze({...playbackBound,checkDependencies:async c=>{await creativeReader.verifyDeployment();return await creativeReader.verifyPlaybackAttestor(supplied.playback.attestorRef)===true&&await playbackBound.checkDependencies(c)===true}}):supplied;
 const bindings=bindProductionDomains(config,bindProductionRegistry(config,bindPostgresRuntime420(config,bindResourcePrivateStorage420(config,qualified,readers,Buffer.from(process.env.HZ_STATE_KEY??"","hex")),process.env),process.env));
 host=await createHost420(config,bindings);
 await host.start();
 console.log("420Hz service listening");
 const shutdown=async()=>{const timeout=setTimeout(()=>process.exit(1),15000);timeout.unref();try{await host.stop();clearTimeout(timeout)}catch{process.exitCode=1}};
 process.once("SIGTERM",shutdown);process.once("SIGINT",shutdown);
}catch{console.error("420Hz startup rejected: incomplete configuration or unavailable canonical dependencies");if(host)await host.stop().catch(()=>{});process.exitCode=1}
