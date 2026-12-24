# This fixture is restricted to the runner-local disposable chain.
set -euo pipefail
export SB15_ANVIL_RPC=http://127.0.0.1:8545
export SS12_ANVIL_RPC="$SB15_ANVIL_RPC"
export SS12_ROOT="$RUNNER_TEMP/sb15-pay-contracts"
export SB15_PAY_DEPLOYMENT="$RUNNER_TEMP/sb15/pay-deployment.json"
anvil --host 127.0.0.1 --port 8545 --chain-id 31337 --silent > "$RUNNER_TEMP/sb15-anvil.log" 2>&1 &
pid=$!
trap 'kill "$pid" 2>/dev/null || true' EXIT
for i in $(seq 1 30); do cast chain-id --rpc-url "$SB15_ANVIL_RPC" && break; sleep 1; done
test "$(cast chain-id --rpc-url "$SB15_ANVIL_RPC")" = 31337
python3 smoke-signals/integrations/economics/ss12_deploy_pay.py > "$SB15_PAY_DEPLOYMENT"
root="$RUNNER_TEMP/sb15-registry-contract"
mkdir -p "$root/src/media" "$root/src/system" "$root/src/interfaces"
cp contracts/src/media/MediaStreamRegistry420.sol "$root/src/media/"
cp contracts/src/system/SystemAccess.sol "$root/src/system/"
cp contracts/src/interfaces/I420System.sol "$root/src/interfaces/"
printf '[profile.default]\nsrc = "src"\nsolc_version = "0.8.24"\nevm_version = "cancun"\noptimizer = true\n' > "$root/foundry.toml"
wallet="$(cast rpc --rpc-url "$SB15_ANVIL_RPC" eth_accounts | python3 -c 'import sys,json;print(json.load(sys.stdin)[0])')"
forge create --root "$root" --rpc-url "$SB15_ANVIL_RPC" --unlocked --from "$wallet" --broadcast --json src/media/MediaStreamRegistry420.sol:MediaStreamRegistry420 --constructor-args "$wallet" > "$RUNNER_TEMP/sb15/registry-deployment.json"
export SB15_REGISTRY="$(python3 -c 'import sys,json;print(json.load(open(sys.argv[1]))["deployedTo"])' "$RUNNER_TEMP/sb15/registry-deployment.json")"
