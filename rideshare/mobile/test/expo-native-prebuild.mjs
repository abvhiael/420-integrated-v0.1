// SDK 54 CLI expects node-tar 6/7 writable extraction streams. Keep the
// security-qualified tar 8.0.2 dependency, using its supported file interface.
// Only the exact locked CLI function is adapted, in disposable node_modules.
import {readFileSync,writeFileSync} from 'node:fs';
import {createRequire} from 'node:module';
import {spawnSync} from 'node:child_process';
import {dirname,join} from 'node:path';
import ts from 'typescript';
const require=createRequire(import.meta.url);
const expoRoot=dirname(require.resolve('expo/package.json'));
const cliRoot=dirname(createRequire(join(expoRoot,'package.json')).resolve('@expo/cli/package.json'));
const cli=JSON.parse(readFileSync(join(cliRoot,'package.json'),'utf8'));
const lock=JSON.parse(readFileSync(new URL('../package-lock.json',import.meta.url),'utf8'));
if(cli.version!=='54.0.27'||lock.packages['node_modules/expo/node_modules/@expo/cli'].version!==cli.version||lock.packages['node_modules/tar'].version!=='8.0.2')throw Error('UNREVIEWED_EXPO_NATIVE_TOOLCHAIN');
const path=join(cliRoot,'build/src/utils/npm.js'),source=readFileSync(path,'utf8');
const ast=ts.createSourceFile(path,source,ts.ScriptTarget.Latest,true,ts.ScriptKind.JS);
const fn=ast.statements.find(s=>ts.isFunctionDeclaration(s)&&s.name?.text==='extractNpmTarballAsync');
if(!fn?.body)throw Error('EXPO_EXTRACTOR_NOT_FOUND');
const previous=fn.body.getText(ast);
if(!previous.includes('LIFTD_TAR8_COMPATIBILITY')){
 if(!previous.includes('pipeline(')||!previous.includes('fileList')||!previous.includes('onentry')||!previous.includes('checksumAlgorithm')||!previous.includes('hash.digest'))throw Error('EXPO_EXTRACTOR_CHANGED');
 const body=String.raw`{
    // LIFTD_TAR8_COMPATIBILITY: preserve checksum, path transformer, filters
    // and strip semantics. Do not weaken tar path safety or install scripts.
    const fs = require('node:fs'), fsp = require('node:fs/promises');
    const path = require('node:path'), os = require('node:os');
    const { pipeline } = require('node:stream/promises');
    const { Transform } = require('node:stream');
    const crypto = require('node:crypto');
    const { cwd, strip, name, fileList = [], filter } = props;
    await fsp.mkdir(cwd, { recursive:true });
    const dir=await fsp.mkdtemp(path.join(os.tmpdir(),'liftd-expo-'));
    const archive=path.join(dir,'template.tgz'), hash=crypto.createHash(props.checksumAlgorithm ?? 'md5');
    let size=0;
    try {
      await pipeline(stream,new Transform({transform(chunk,encoding,cb){size+=chunk.length;if(size>100*1024*1024)return cb(Error('EXPO_TEMPLATE_TOO_LARGE'));hash.update(chunk);cb(null,chunk)}}),fs.createWriteStream(archive,{flags:'wx',mode:0o600}));
      await require('tar').extract({file:archive,cwd,filter,onEntry:require('./createFileTransform').createEntryResolver(name),strip:strip ?? 1},fileList);
      return hash.digest('hex');
    } finally {await fsp.rm(dir,{recursive:true,force:true});}
 }`;
 writeFileSync(path,source.slice(0,fn.body.getStart(ast))+body+source.slice(fn.body.end));
}
const platform=process.argv[2];if(!['android','ios'].includes(platform))throw Error('NATIVE_PLATFORM_REQUIRED');
const result=spawnSync(process.execPath,[join(cliRoot,'build/bin/cli'),'prebuild','--platform',platform,'--no-install'],{cwd:new URL('../',import.meta.url),stdio:'inherit',env:{...process.env,CI:'1'}});
if(result.status!==0)process.exit(result.status??1);

// Expo SDK 54 does not copy android.usesCleartextTraffic into the generated
// application manifest. Make the prohibition explicit before Gradle merging.
// The release APK audit independently verifies the actual merged result.
if(platform==='android'){
 const manifest=new URL('../android/app/src/main/AndroidManifest.xml',import.meta.url);
 let xml=readFileSync(manifest,'utf8');
 const applications=[...xml.matchAll(/<application\b[^>]*>/g)];
 if(applications.length!==1)throw Error('ANDROID_APPLICATION_MANIFEST_INVALID');
 const tag=applications[0][0],attrs=[...tag.matchAll(/\bandroid:usesCleartextTraffic\s*=\s*["'][^"']*["']/g)];
 if(attrs.length>1)throw Error('ANDROID_CLEARTEXT_ATTRIBUTE_DUPLICATE');
 const secure=attrs.length?tag.replace(attrs[0][0],'android:usesCleartextTraffic="false"'):tag.replace('<application','<application android:usesCleartextTraffic="false"');
 xml=xml.replace(tag,secure);
 writeFileSync(manifest,xml);
}
