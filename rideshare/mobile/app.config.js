const fs=require('node:fs');
const path=require('node:path');
module.exports=({config})=>{
 const file=process.env.LIFTD_NATIVE_CONFIG_FILE;
 const blocked=['android.permission.ACCESS_BACKGROUND_LOCATION','android.permission.FOREGROUND_SERVICE_LOCATION','android.permission.READ_CONTACTS','android.permission.RECORD_AUDIO','android.permission.READ_PHONE_STATE','android.permission.READ_EXTERNAL_STORAGE','android.permission.WRITE_EXTERNAL_STORAGE','android.permission.RECEIVE_BOOT_COMPLETED','android.permission.SCHEDULE_EXACT_ALARM'];
 const basic={...config,android:{...config.android,allowBackup:false,blockedPermissions:blocked},plugins:[ './plugins/with-secure-android-manifest', ['expo-secure-store',{configureAndroidBackup:true}],['expo-location',{locationAlwaysAndWhenInUsePermission:false,locationAlwaysPermission:false,isIosBackgroundLocationEnabled:false,isAndroidBackgroundLocationEnabled:false,isAndroidForegroundServiceEnabled:false}]]};
 if(!file)return {...basic,extra:{...basic.extra,nativeQualification:process.env.LIFTD_NATIVE_QUALIFICATION==='1'},android:{...basic.android,blockedPermissions:[...blocked,'android.permission.ACCESS_FINE_LOCATION','android.permission.ACCESS_COARSE_LOCATION','android.permission.POST_NOTIFICATIONS']}};
 const raw=fs.readFileSync(path.resolve(file),'utf8');if(Buffer.byteLength(raw)>4096)throw Error('NATIVE_CONFIG_INVALID');const v=JSON.parse(raw);
 if(Object.keys(v).sort().join(',')!=='apiOrigin,environment,releaseSha'||v.environment!=='testnet'||!/^[a-f0-9]{40}$/.test(v.releaseSha))throw Error('NATIVE_CONFIG_INVALID');
 const u=new URL(v.apiOrigin);if(u.protocol!=='https:'||!u.hostname.endsWith('.420integrated.org')||u.port||u.username||u.password||u.pathname!=='/'||u.search||u.hash)throw Error('NATIVE_CONFIG_INVALID');
 return {...basic,name:'LIFTd Testnet',extra:{liftdMode:'controlled-testnet',apiEnabled:true,apiOrigin:u.href,releaseSha:v.releaseSha},android:{...basic.android,permissions:['android.permission.ACCESS_FINE_LOCATION','android.permission.ACCESS_COARSE_LOCATION','android.permission.POST_NOTIFICATIONS']},ios:{...basic.ios,infoPlist:{...basic.ios.infoPlist,NSLocationWhenInUseUsageDescription:'Use your location once to choose a pickup point. No background tracking.'}},plugins:[...basic.plugins,['expo-notifications',{}]]}
};
