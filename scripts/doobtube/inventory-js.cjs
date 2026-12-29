// Audit-only AST extraction; application modules are never executed.
const fs = require("node:fs");
const path = require("node:path");
const acorn = require(path.resolve(process.argv[2]));
if (acorn.version !== "8.15.0") throw Error("Expected pinned Acorn 8.15.0");
const source = fs.readFileSync(0,"utf8");
const ast = acorn.parse(source,{ecmaVersion:"latest",sourceType:process.argv[3].endsWith(".cjs")?"script":"module",locations:true,allowHashBang:true});
const symbols=[],imports=[],route_literals=[];
function walk(n,scope=[]){
  if(!n || typeof n !== "object" || !n.type) return;
  let next=scope, name;
  if(["FunctionDeclaration","ClassDeclaration","FunctionExpression","ClassExpression"].includes(n.type)) name=n.id?.name;
  if(n.type==="MethodDefinition") name=n.key?.name??n.key?.value;
  if(n.type==="VariableDeclarator" && ["ArrowFunctionExpression","FunctionExpression","ClassExpression"].includes(n.init?.type)) name=n.id?.name;
  if(name){next=[...scope,name];symbols.push({name:next.join("."),kind:n.type,line:n.loc.start.line});}
  if(["ImportDeclaration","ExportNamedDeclaration","ExportAllDeclaration","ImportExpression"].includes(n.type)&&n.source?.type==="Literal") imports.push({module:n.source.value,line:n.loc.start.line});
  if(n.type==="CallExpression"&&n.callee?.name==="require"&&n.arguments[0]?.type==="Literal") imports.push({module:n.arguments[0].value,line:n.loc.start.line});
  if(n.type==="Literal"&&typeof n.value==="string"&&n.value.startsWith("/v1/")) route_literals.push({path:n.value,line:n.loc.start.line});
  for(const v of Object.values(n)){if(Array.isArray(v))v.forEach(x=>walk(x,next));else if(v?.type)walk(v,next);}
}
walk(ast);
process.stdout.write(JSON.stringify({symbols,imports,route_literals}));
