// Apply only to a disposable qualification checkout. No SDK/React Native
// major upgrade, no npm audit fix --force, and no installation scripts.
import {readFileSync,writeFileSync} from 'node:fs';
const path=new URL('../mobile/package.json',import.meta.url),p=JSON.parse(readFileSync(path,'utf8'));
p.overrides={...p.overrides,
 'cross-spawn':'7.1.1',
 'node-forge':'1.4.4',
 'image-size':'2.0.3',
 'postcss':'8.5.23',
 'tar':'8.0.2',
 'ws@6':'6.2.7','ws@7':'7.5.14','ws@8':'8.23.0',
 'semver@6':'6.3.2','semver@7':'7.8.6',
 'terser':'5.51.3',
 'minimatch@>=7':'11.0.8',
 'glob@>=9':'14.0.6',
 'uuid':'11.1.1'
};
writeFileSync(path,JSON.stringify(p,null,2)+'\n');
