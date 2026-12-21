import assert from 'node:assert/strict';

// This narrowly scoped publication transform retains every executable character and
// line terminator. Source and its explanatory comments stay intact in Git.
// Fail closed if Go later adopts syntax that would require a JS lexer.
export function compactGoEngine(source){
 assert.equal(typeof source,'string');
 assert.ok(!source.includes('`')&&!source.includes('/*')&&!/\\[\r\n\u2028\u2029]/u.test(source)&&!/[\u2028\u2029]/u.test(source),'Go publication requires review of multiline syntax');
 const comments=/^[ \t]*\/\/[^\r\n]*/gm;
 for(const match of source.matchAll(comments))assert.ok(!/[@#]\s*source(?:Mapping)?URL|@license|@preserve|copyright|SPDX/i.test(match[0]),'Go publication cannot strip directives or legal notices');
 const result=source.replace(comments,'');
 const before=source.split('\n'),after=result.split('\n');
 assert.equal(before.length,after.length,'Go publication line count');
 for(let i=0;i<before.length;i++)assert.equal(after[i],/^[ \t]*\/\//.test(before[i])?before[i].endsWith('\r')?'\r':'':before[i],'Go publication changed executable line '+(i+1));
 return result;
}
