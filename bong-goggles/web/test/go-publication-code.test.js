import test from 'node:test';
import assert from 'node:assert/strict';
import {readFile} from 'node:fs/promises';
import {compactGoEngine} from '../scripts/go-publication-code.mjs';

test('Go publication retains all executable source and line terminators',async()=>{
 const source=await readFile(new URL('../core/go-engine.js',import.meta.url),'utf8');
 const output=compactGoEngine(source);
 assert.ok(Buffer.byteLength(output)<Buffer.byteLength(source));
 assert.equal(output.split('\n').length,source.split('\n').length);
 assert.deepEqual(output.split('\n').filter(x=>x.trim()),source.split('\n').filter(x=>x.trim()&&!/^\s*\/\//.test(x)));
 const canonical=await import('../core/go-engine.js');
 const published=await import('data:text/javascript;base64,'+Buffer.from(output).toString('base64'));
 assert.deepEqual(Object.keys(published),Object.keys(canonical));
 assert.deepEqual(published.create(),canonical.create());
});
test('Go publication rejects unsupported multiline syntax and directives',()=>{
 for(const source of ['const s=`literal\n// text`','/*\n// text\n*/','// @license Example','//# sourceMappingURL=x'])assert.throws(()=>compactGoEngine(source));
 assert.equal(compactGoEngine('const s="// keep";\n// remove\nexport {s};\n'),'const s="// keep";\n\nexport {s};\n');
});
