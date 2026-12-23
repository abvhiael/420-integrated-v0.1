// Verify the real Pages build output, not only the standalone config helper.
// Usage: node scripts/verify-account-social-output.mjs disabled|enabled
import assert from 'node:assert/strict';
import {readFile} from 'node:fs/promises';
import {resolve} from 'node:path';
import {fileURLToPath} from 'node:url';
import {validateRuntimeConfig,BACKGAMMON_RELEASE_EVIDENCE,DOMINOES_RELEASE_EVIDENCE,ROLLIN_STONED_RELEASE_EVIDENCE,GO_FISH_RELEASE_EVIDENCE,HEARTS_RELEASE_EVIDENCE,GO_RELEASE_EVIDENCE} from '../core/runtime-config.js';
import {resolveClassicBuildFlags} from './account-social-build-config.mjs';

// Independently derive expected output from operator inputs, never from dist.
export function verifyAccountSocialOutput(source,generated,mode,env={}){
 if(mode!=='disabled'&&mode!=='enabled')throw Error('Expected disabled or enabled mode');
 const enabled=mode==='enabled';
 const flags=resolveClassicBuildFlags({account:env.BG_ACCOUNT_SOCIAL_ACTIVATION,
  rooms:env.BG_CLASSIC_ROOMS_ACTIVATION,communications:env.BG_CLASSIC_COMMUNICATIONS_ACTIVATION,
  pages:env.CF_PAGES,branch:env.CF_PAGES_BRANCH});
 const rooms=enabled&&flags.rooms==='true';
 const communications=rooms&&flags.communications==='true';
 const chessFlag=env.BG_CHESS_ACTIVATION;
 if(chessFlag!==undefined&&!['true','false'].includes(chessFlag))throw Error('BG_CHESS_ACTIVATION must be exactly true or false');
 const chess=chessFlag==='true'||(chessFlag===undefined&&env.CF_PAGES==='1'&&env.CF_PAGES_BRANCH==='main'&&communications);
 if(chess&&!communications)throw Error('Chess requires authenticated Classic rooms and communications');
 assert.equal(source.features.chessRestricted,false,'Canonical Chess default must remain disabled');
 const saladFlag=env.BG_WORD_SALAD_ACTIVATION;
 if(saladFlag!==undefined&&!['true','false'].includes(saladFlag))throw Error('Invalid BG_WORD_SALAD_ACTIVATION');
 const salad=saladFlag==='true'||(saladFlag===undefined&&env.CF_PAGES==='1'&&env.CF_PAGES_BRANCH==='main'&&communications);
 if(salad&&!communications)throw Error('Word Salad requires authenticated Classic rooms and communications');
 assert.equal(source.features.wordSaladProduction,false,'Canonical Word Salad default must remain disabled');
 const ckFlag=env.BG_CHECKERS_ACTIVATION;
 if(![undefined,'','disabled','restricted-acceptance'].includes(ckFlag))throw Error('Invalid BG_CHECKERS_ACTIVATION');
 const checkers=ckFlag==='restricted-acceptance';
 if(checkers&&!communications)throw Error('Checkers requires authenticated Classic rooms and communications');
 assert.equal(source.features.checkersProduction,false,'Canonical Checkers production must remain disabled');
 assert.equal(source.features.checkersRestricted??false,false,'Canonical Checkers restricted activation must remain disabled');
 const bgMode=env.BG_BACKGAMMON_ACTIVATION??((env.CF_PAGES==='1'&&env.CF_PAGES_BRANCH==='main'&&communications&&env.BG_BACKGAMMON_RELEASE_AUTHORIZATION===BACKGAMMON_RELEASE_EVIDENCE)?'production':'disabled');
 if(!['disabled','restricted-acceptance','production'].includes(bgMode))throw Error('Invalid Backgammon activation');
 const bgProduction=bgMode==='production',bgRestricted=bgMode==='restricted-acceptance';
 if(bgProduction&&(!communications||!env.BG_SOCIAL_API_URL||env.BG_BACKGAMMON_RELEASE_AUTHORIZATION!==BACKGAMMON_RELEASE_EVIDENCE||(env.CF_PAGES==='1'&&env.CF_PAGES_BRANCH!=='main')))throw Error('Unauthorized Backgammon production');
 if(bgRestricted&&(!communications||source.environment==='production'))throw Error('Unauthorized Backgammon restricted acceptance');
 const dmMode=env.BG_DOMINOES_ACTIVATION??'disabled';
 if(!['disabled','restricted-acceptance','production'].includes(dmMode))throw Error('Unauthorized Dominoes activation');
 const dmProduction=dmMode==='production';
 if(dmProduction&&(!communications||!env.BG_SOCIAL_API_URL||env.BG_DOMINOES_RELEASE_AUTHORIZATION!==DOMINOES_RELEASE_EVIDENCE||bgRestricted||(env.CF_PAGES==='1'&&env.CF_PAGES_BRANCH!=='main')))throw Error('Unauthorized Dominoes production');
 const dmRestricted=dmMode==='restricted-acceptance';
 if(dmRestricted&&(!communications||!env.BG_SOCIAL_API_URL||source.environment==='production'||bgProduction||(env.CF_PAGES==='1'&&env.CF_PAGES_BRANCH==='main')))throw Error('Unauthorized Dominoes restricted acceptance');
 assert.equal(source.features.dominoesProduction,false,'Canonical Dominoes production must remain disabled');
 assert.equal(source.features.dominoesRestricted,false,'Canonical Dominoes restricted activation must remain disabled');
 const ceMode=env.BG_CRAZY_EIGHTS_ACTIVATION??'disabled';
 if(!['disabled','restricted-acceptance'].includes(ceMode))throw Error('Invalid Crazy Eights activation');
 const ceRestricted=ceMode==='restricted-acceptance';
 if(ceRestricted&&(!communications||!(env.BG_SOCIAL_API_URL||source.socialApiUrl)||source.environment==='production'||bgProduction||dmProduction||(env.CF_PAGES==='1'&&env.CF_PAGES_BRANCH==='main')))throw Error('Unauthorized Crazy Eights restricted acceptance');
 const euMode=env.BG_EUCHRE_ACTIVATION??'disabled';
 if(!['disabled','restricted-acceptance'].includes(euMode))throw Error('Invalid Euchre activation');
 const euRestricted=euMode==='restricted-acceptance';
 if(euRestricted&&(!communications||!(env.BG_SOCIAL_API_URL||source.socialApiUrl)||source.environment==='production'||bgProduction||dmProduction||(env.CF_PAGES==='1'&&env.CF_PAGES_BRANCH==='main')))throw Error('Unauthorized Euchre restricted acceptance');
 const rsMode=env.BG_ROLLIN_STONED_ACTIVATION??'disabled';
 if(!['disabled','restricted-acceptance','production'].includes(rsMode))throw Error('Invalid Rollin Stoned activation');
 const rsProduction=rsMode==='production';
 if(rsProduction&&(!communications||!env.BG_SOCIAL_API_URL||env.BG_ROLLIN_STONED_RELEASE_AUTHORIZATION!==ROLLIN_STONED_RELEASE_EVIDENCE||bgRestricted||dmRestricted||ceRestricted||euRestricted||(env.CF_PAGES==='1'&&env.CF_PAGES_BRANCH!=='main')))throw Error('Unauthorized Rollin Stoned production');
 const rsRestricted=rsMode==='restricted-acceptance';
 if(rsRestricted&&(!communications||!(env.BG_SOCIAL_API_URL||source.socialApiUrl)||source.environment==='production'||bgProduction||dmProduction||(env.CF_PAGES==='1'&&env.CF_PAGES_BRANCH==='main')))throw Error('Unauthorized Rollin Stoned restricted acceptance');
 assert.equal(source.features.crazyEightsRestricted??false,false,'Canonical Crazy Eights default must remain disabled');
 const gfMode=env.BG_GO_FISH_ACTIVATION??'disabled';
 if(!['disabled','restricted-acceptance','production'].includes(gfMode))throw Error('Invalid Go Fish activation');
 const gfProduction=gfMode==='production';
 if(gfProduction&&(!rooms||!communications||!env.BG_SOCIAL_API_URL||env.BG_GO_FISH_RELEASE_AUTHORIZATION!==GO_FISH_RELEASE_EVIDENCE||bgRestricted||dmRestricted||ceRestricted||euRestricted||rsRestricted||checkers||(env.CF_PAGES==='1'&&env.CF_PAGES_BRANCH!=='main')))throw Error('Unauthorized Go Fish production');
 const gfRestricted=gfMode==='restricted-acceptance';
 if(gfRestricted&&(!rooms||!communications||!(env.BG_SOCIAL_API_URL||source.socialApiUrl)||source.environment==='production'||bgProduction||dmProduction||rsProduction||(env.CF_PAGES==='1'&&env.CF_PAGES_BRANCH==='main')))throw Error('Unauthorized Go Fish acceptance');
 const hrMode=env.BG_HEARTS_ACTIVATION??'disabled';
 if(!['disabled','restricted-acceptance','production'].includes(hrMode))throw Error('Invalid Hearts activation');
 const hrProduction=hrMode==='production',hrRestricted=hrMode==='restricted-acceptance';
 if(hrProduction&&(!rooms||!communications||!env.BG_SOCIAL_API_URL||env.BG_HEARTS_RELEASE_AUTHORIZATION!==HEARTS_RELEASE_EVIDENCE||bgRestricted||dmRestricted||ceRestricted||euRestricted||rsRestricted||gfRestricted||checkers||(env.CF_PAGES==='1'&&env.CF_PAGES_BRANCH!=='main')))throw Error('Unauthorized Hearts production');
 if(hrRestricted&&(!rooms||!communications||!(env.BG_SOCIAL_API_URL||source.socialApiUrl)||source.environment==='production'||bgProduction||dmProduction||rsProduction||gfProduction||(env.CF_PAGES==='1'&&env.CF_PAGES_BRANCH==='main')))throw Error('Unauthorized Hearts acceptance');
 const goMode=env.BG_GO_ACTIVATION??'disabled';
 if(!['disabled','restricted-acceptance','production'].includes(goMode))throw Error('Invalid Go activation');
 const goProduction=goMode==='production',goRestricted=goMode==='restricted-acceptance';
 if(goProduction&&(!rooms||!communications||!env.BG_SOCIAL_API_URL||env.BG_GO_RELEASE_AUTHORIZATION!==GO_RELEASE_EVIDENCE||bgRestricted||dmRestricted||ceRestricted||euRestricted||rsRestricted||gfRestricted||hrRestricted||checkers||(env.CF_PAGES==='1'&&env.CF_PAGES_BRANCH!=='main')))throw Error('Unauthorized Go production');
 if(goRestricted&&(!rooms||!communications||!(env.BG_SOCIAL_API_URL||source.socialApiUrl)||source.environment==='production'||bgProduction||dmProduction||rsProduction||gfProduction||hrProduction||(env.CF_PAGES==='1'&&env.CF_PAGES_BRANCH==='main')))throw Error('Unauthorized Go acceptance');
 assert.equal(source.features.goProduction??false,false,'Canonical Go production must remain disabled');
 assert.equal(source.features.goRestricted??false,false,'Canonical Go restricted activation must remain disabled');
 const expected={...source,...(goProduction?{environment:'production',socialApiUrl:env.BG_SOCIAL_API_URL,goReleaseAuthorization:GO_RELEASE_EVIDENCE}:{}),...(goRestricted&&env.BG_SOCIAL_API_URL?{socialApiUrl:env.BG_SOCIAL_API_URL}:{}),...(hrProduction?{environment:'production',socialApiUrl:env.BG_SOCIAL_API_URL,heartsReleaseAuthorization:HEARTS_RELEASE_EVIDENCE}:{}),...(hrRestricted&&env.BG_SOCIAL_API_URL?{socialApiUrl:env.BG_SOCIAL_API_URL}:{}),...(gfProduction?{environment:'production',socialApiUrl:env.BG_SOCIAL_API_URL,goFishReleaseAuthorization:GO_FISH_RELEASE_EVIDENCE}:{}),...(gfRestricted&&env.BG_SOCIAL_API_URL?{socialApiUrl:env.BG_SOCIAL_API_URL}:{}),...(bgProduction?{environment:'production',socialApiUrl:env.BG_SOCIAL_API_URL,backgammonReleaseAuthorization:BACKGAMMON_RELEASE_EVIDENCE}:{}),...(dmRestricted?{socialApiUrl:env.BG_SOCIAL_API_URL}:{}),...(dmProduction?{environment:'production',socialApiUrl:env.BG_SOCIAL_API_URL,dominoesReleaseAuthorization:DOMINOES_RELEASE_EVIDENCE}:{}),...(ceRestricted&&env.BG_SOCIAL_API_URL?{socialApiUrl:env.BG_SOCIAL_API_URL}:{}),...(rsProduction?{environment:'production',socialApiUrl:env.BG_SOCIAL_API_URL,rollinStonedReleaseAuthorization:ROLLIN_STONED_RELEASE_EVIDENCE}:{}),...(rsRestricted&&env.BG_SOCIAL_API_URL?{socialApiUrl:env.BG_SOCIAL_API_URL}:{}),features:{...source.features,
  accountSocial:enabled,accountMessaging:enabled,accountGames:enabled,accountXP:enabled,
  classicRooms:rooms,classicCommunications:communications,chessRestricted:chess,checkersRestricted:checkers,wordSaladProduction:salad,accountMonetization:false,backgammonProduction:bgProduction,backgammonRestricted:bgRestricted,dominoesProduction:dmProduction,dominoesRestricted:dmRestricted,crazyEightsRestricted:ceRestricted,euchreRestricted:euRestricted,goFishRestricted:gfRestricted,goFishProduction:gfProduction,heartsProduction:hrProduction,heartsRestricted:hrRestricted,rollinStonedRestricted:rsRestricted,rollinStonedProduction:rsProduction,goProduction,goRestricted}};
 assert.deepEqual(generated,expected,'Built runtime config modified another feature or source field');
 const validated=validateRuntimeConfig(generated).features;
 assert.equal(validated.accountSocial,enabled);
 assert.equal(validated.classicRooms,rooms);
 assert.equal(validated.classicCommunications,communications);
 assert.equal(validated.chessRestricted,chess);
 assert.equal(validated.checkersRestricted,checkers);
 assert.equal(validated.checkersProduction,false);
 assert.equal(validated.wordSaladRestricted,salad);
 assert.equal(validated.backgammonProduction,bgProduction);
 assert.equal(validated.backgammonRestricted,bgProduction||(bgRestricted&&source.socialApiUrl!=null));
 assert.equal(validated.dominoesProduction,dmProduction);
 assert.equal(validated.dominoesRestricted,dmProduction||dmRestricted);
 assert.equal(validated.crazyEightsRestricted,ceRestricted);
 assert.equal(validated.euchreRestricted,euRestricted);
 assert.equal(validated.heartsProduction,hrProduction);
 assert.equal(validated.heartsRestricted,hrProduction||hrRestricted);
 assert.equal(validated.goFishProduction,gfProduction);
 assert.equal(validated.goFishRestricted,gfProduction||gfRestricted);
 assert.equal(validated.rollinStonedProduction,rsProduction);
 assert.equal(validated.rollinStonedRestricted,rsProduction||rsRestricted);
 assert.equal(validated.goProduction,goProduction);
 assert.equal(validated.goRestricted,goProduction||goRestricted);
 return chess;
}
if(process.argv[1]&&fileURLToPath(import.meta.url)===resolve(process.argv[1])){
 const root=resolve(import.meta.dirname,'..');
 const source=JSON.parse(await readFile(resolve(root,'runtime-config.example.json'),'utf8'));
 const generated=JSON.parse(await readFile(resolve(root,'dist/runtime-config.json'),'utf8'));
 const mode=process.argv[2];
 const chess=verifyAccountSocialOutput(source,generated,mode,process.env);
 console.log('Actual BongGoggles dist/runtime-config.json verified:',mode,'Chess:',chess);
}
