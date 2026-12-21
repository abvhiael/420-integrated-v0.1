// Applied by every Expo prebuild, not just qualification. Fail closed.
const {withAndroidManifest}=require('expo/config-plugins');
module.exports=config=>withAndroidManifest(config,c=>{
 const apps=c.modResults.manifest.application;
 if(!Array.isArray(apps)||apps.length!==1||!apps[0].$)throw Error('ANDROID_APPLICATION_MANIFEST_INVALID');
 const a=apps[0].$;
 a['android:usesCleartextTraffic']='false';
 a['android:allowBackup']='false';
 return c;
});
