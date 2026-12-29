import {readConfig,loadBindings} from "./config.mjs";
import {createAwardAuthority420} from "./award-authority.mjs";
import {createAwardNativeReader420,readAwardNativeConfig420} from "./award-native.mjs";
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
import {bindCanonicalPublication420} from "./creative-publication.mjs";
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
 if(config.production){const m=qualified.authorities?.moderation,s=qualified.authorities?.communitySource;if(typeof m?.authorizeCommunityDecision!=="function"||typeof m?.authorizeCommunityReview!=="function"||typeof s?.account!=="function"||typeof s?.creator!=="function"||typeof s?.recording!=="function")throw Error("COMMUNITY_AUTHORITY_REQUIRED");}
 const communityBound=config.production?Object.freeze({...qualified,authorities:Object.freeze({...qualified.authorities,moderation:Object.freeze({...qualified.authorities.moderation,strictSources:true})})}):qualified;
 const chartBound=config.production?Object.freeze({...communityBound,domainDependencies:Object.freeze({...communityBound.domainDependencies,canonicalChartSource:creativeReader.chartSource({listenerKey:Buffer.from(process.env.HZ_STATE_KEY??"","hex"),attestorRef:supplied.playback.attestorRef,authority:supplied.chartAuthority,startBlock:Number(process.env.HZ_CHART_START_BLOCK??"0")})})}):communityBound;
 const awardKeys=config.production?JSON.parse(process.env.HZ_AWARD_AUTHORITY_KEYS_JSON??"null"):null;
 const awardNative=config.production?createAwardNativeReader420(config,readAwardNativeConfig420(config,process.env,awardKeys)):null;
 const awardAuthority=config.production?createAwardAuthority420(config,supplied.awardAuthority,awardKeys,{nativeReader:awardNative}):null;
 const awardBound=config.production?Object.freeze({...chartBound,domainDependencies:Object.freeze({...chartBound.domainDependencies,awardAuthority})}):chartBound;
 const bindings=bindProductionDomains(config,bindProductionRegistry(config,bindPostgresRuntime420(config,bindCanonicalPublication420(config,bindResourcePrivateStorage420(config,awardBound,readers,Buffer.from(process.env.HZ_STATE_KEY??"","hex")),readers,creativeReader),process.env),process.env));
 host=await createHost420(config,bindings);
 await host.start();
 console.log("420Hz service listening");
 const shutdown=async()=>{const timeout=setTimeout(()=>process.exit(1),15000);timeout.unref();try{await host.stop();clearTimeout(timeout)}catch{process.exitCode=1}};
 process.once("SIGTERM",shutdown);process.once("SIGINT",shutdown);
}catch{console.error("420Hz startup rejected: incomplete configuration or unavailable canonical dependencies");if(host)await host.stop().catch(()=>{});process.exitCode=1}
