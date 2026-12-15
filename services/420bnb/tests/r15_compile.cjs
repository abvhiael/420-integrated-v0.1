// Compile source dependencies from the checkout, without a network import callback.
const fs = require("node:fs");
const path = require("node:path");
const solc = require("solc");
const output = process.argv[2];
if (!solc.version().startsWith("0.8.24+")) throw Error("Expected solc 0.8.24");
const root = path.resolve("contracts/src") + path.sep;
function read(file) {
  if (!fs.realpathSync(file).startsWith(root)) throw Error("Unexpected Solidity import");
  return fs.readFileSync(file, "utf8");
}
const files = fs.readdirSync("contracts/src/messenger").filter(f => f.endsWith(".sol"))
  .map(f => "messenger/" + f).concat(["apps/ProtocolRegistry.sol",
    "system/CapabilityRegistry420.sol", "accounts/SmartAccountFactory420.sol"]);
const sources = {};
for (const file of files) {
  const key = "contracts/src/" + file;
  sources[key] = {content: read(key)};
}
const settings = {optimizer:{enabled:true,runs:200},evmVersion:"cancun",
  outputSelection:{"*":{"*":["evm.bytecode.object"]}}};
const result = JSON.parse(solc.compile(JSON.stringify({language:"Solidity",sources,settings}),
  {import:file => ({contents:read(file)})}));
for (const issue of result.errors || []) if (issue.severity === "error") throw Error(issue.formattedMessage);
fs.mkdirSync(output,{recursive:true});
for (const group of Object.values(result.contracts)) {
  for (const [name,contract] of Object.entries(group)) {
    fs.writeFileSync(path.join(output,name+".bin"),contract.evm.bytecode.object,{flag:"wx"});
  }
}
