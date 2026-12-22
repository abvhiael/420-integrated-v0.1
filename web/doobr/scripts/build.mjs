import {mkdirSync,copyFileSync,cpSync,rmSync} from 'node:fs';
import path from 'node:path';import {fileURLToPath} from 'node:url';import './qualify.mjs';
const root=path.resolve(path.dirname(fileURLToPath(import.meta.url)),'..'),out=path.join(root,'dist');
rmSync(out,{recursive:true,force:true});mkdirSync(out,{recursive:true});
for(const name of ['index.html','consumer.html','courier.html','retailer.html','operations.html','404.html','styles.css','coverage.mjs','coverage-ui.mjs','consumer.mjs','courier.mjs','journey.mjs','retailer.mjs','status-ui.mjs','_headers'])copyFileSync(path.join(root,name),path.join(out,name));
copyFileSync(path.join(root,'index.html'),path.join(out,'coverage.html'));
cpSync(path.join(root,'assets'),path.join(out,'assets'),{recursive:true});
console.log('RM16 static informational shell built; private workspace and regulated routes excluded.');
