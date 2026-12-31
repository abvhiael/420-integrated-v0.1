import test from 'node:test';import assert from 'node:assert/strict';
import {fortyFivesReleaseMode,FF_RELEASE_EVIDENCE} from '../scripts/forty-fives-local-publish.mjs';
const env={CF_PAGES:'1',CF_PAGES_BRANCH:'main',BG_ACCOUNT_SOCIAL_ACTIVATION:'true',BG_SOCIAL_API_URL:'https://bonggoggles-social.onrender.com',BG_FORTY_FIVES_ACTIVATION:'production-online',BG_FORTY_FIVES_RELEASE_AUTHORIZATION:FF_RELEASE_EVIDENCE};
test('FF-11 production online is explicitly authorized and fail-closed',()=>{
 assert.equal(fortyFivesReleaseMode({production:true,env:{CF_PAGES:'1',CF_PAGES_BRANCH:'main'}}),'production-local');
 assert.equal(fortyFivesReleaseMode({production:false,env:{}}),'disabled');
 assert.equal(fortyFivesReleaseMode({production:true,env}),'production-online');
 for(const change of [{BG_FORTY_FIVES_RELEASE_AUTHORIZATION:''},{BG_ACCOUNT_SOCIAL_ACTIVATION:'false'},{BG_CLASSIC_ROOMS_ACTIVATION:'false'},{BG_CLASSIC_ROOMS_ACTIVATION:'invalid'},{BG_CLASSIC_COMMUNICATIONS_ACTIVATION:'false'},{BG_CLASSIC_COMMUNICATIONS_ACTIVATION:'invalid'},{BG_SOCIAL_API_URL:'https://invalid.example'},{CF_PAGES_BRANCH:'preview'},{CF_PAGES:'0'},{BG_FF09_RESTRICTED:'1'}])assert.throws(()=>fortyFivesReleaseMode({production:true,env:{...env,...change}}));
 assert.throws(()=>fortyFivesReleaseMode({production:false,env}));
 assert.equal(fortyFivesReleaseMode({production:true,env:{...env,BG_FORTY_FIVES_ACTIVATION:'production-local'}}),'production-local');
});
