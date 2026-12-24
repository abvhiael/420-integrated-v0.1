set -euo pipefail
export SB16_RPC=http://127.0.0.1:8545
export SB16_DEPLOYMENT="$RUNNER_TEMP/sb16/deployment.json"
anvil --host 127.0.0.1 --port 8545 --chain-id 31337 --silent > "$RUNNER_TEMP/sb16-anvil.log" 2>&1 &
pid=$!
trap 'kill "$pid" 2>/dev/null || true' EXIT
for i in $(seq 1 30); do cast chain-id --rpc-url "$SB16_RPC" && break; sleep 1; done
test "$(cast chain-id --rpc-url "$SB16_RPC")" = 31337
root="$RUNNER_TEMP/sb16-contracts"
mkdir -p "$root/src"
cp -r contracts/src/trust contracts/src/arbitration "$root/src/"
mkdir -p "$root/src/system" "$root/src/interfaces"
cp contracts/src/system/SystemAccess.sol "$root/src/system/"
cp contracts/src/interfaces/I420System.sol contracts/src/interfaces/ITrust420.sol "$root/src/interfaces/"
printf '[profile.default]\nsrc = "src"\nsolc_version = "0.8.24"\nevm_version = "cancun"\noptimizer = true\n' > "$root/foundry.toml"
wallet="$(cast rpc --rpc-url "$SB16_RPC" eth_accounts | python3 -c 'import sys,json;print(json.load(sys.stdin)[0])')"
deploy(){ forge create --root "$root" --rpc-url "$SB16_RPC" --unlocked --from "$wallet" --broadcast --json "$@" | python3 -c 'import sys,json;print(json.load(sys.stdin)["deployedTo"].lower())'; }
send(){ cast send --rpc-url "$SB16_RPC" --unlocked --from "$wallet" "$@" >/dev/null; }
hex32(){ printf '0x'; printf '%064d' 0 | tr 0 "$1"; }
issuer="$(deploy src/trust/TrustIssuerRegistry420.sol:TrustIssuerRegistry420 --constructor-args "$wallet")"
trustPolicy="$(deploy src/trust/TrustPolicyRegistry420.sol:TrustPolicyRegistry420 --constructor-args "$wallet")"
signals="$(deploy src/trust/TrustSignalRegistry420.sol:TrustSignalRegistry420 --constructor-args "$issuer" "$trustPolicy")"
aggregator="$(deploy src/trust/TrustAggregator420.sol:TrustAggregator420 --constructor-args "$signals" "$trustPolicy")"
send "$trustPolicy" 'setMetric(bytes32,bytes32,bytes32,bytes32,bool)' "$(hex32 2)" "$(hex32 6)" "$(hex32 7)" "$(hex32 a)" true
send "$issuer" 'setIssuer(bytes32,address,bytes32,bool)' "$(hex32 b)" "$wallet" "$(hex32 c)" true
send "$trustPolicy" 'setIssuerAuthorization(bytes32,bytes32,bool)' "$(hex32 2)" "$(hex32 b)" true
send "$signals" 'submitSignal((bytes32,bytes32,bytes32,bytes32,bytes32,int256,bytes32,uint64))' "($(hex32 d),$(hex32 1),$(hex32 3),$(hex32 2),$(hex32 b),17,$(hex32 e),1)"
arbPolicy="$(deploy src/arbitration/ArbitrationPolicyRegistry420.sol:ArbitrationPolicyRegistry420 --constructor-args "$wallet")"
cases="$(deploy src/arbitration/ArbitrationCaseRegistry420.sol:ArbitrationCaseRegistry420 --constructor-args "$wallet" "$arbPolicy")"
rulings="$(deploy src/arbitration/ArbitrationRulingRegistry420.sol:ArbitrationRulingRegistry420 --constructor-args "$cases")"
send "$cases" 'bindRulingRegistry(address)' "$rulings"
send "$arbPolicy" 'setPolicy(bytes32,address,address,uint64,uint64,uint8,bool)' "$(hex32 8)" "$wallet" "$wallet" 60 60 1 true
printf '{"aggregator":"%s","cases":"%s","rulings":"%s"}\n' "$aggregator" "$cases" "$rulings" > "$SB16_DEPLOYMENT"
cast rpc --rpc-url "$SB16_RPC" anvil_mine 0x45 0x0 >/dev/null
