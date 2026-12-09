import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import { spawn, spawnSync } from 'node:child_process';
import { fileURLToPath } from 'node:url';
import {
  createPublicClient,
  createWalletClient,
  getAddress,
  http,
  keccak256,
  parseEther,
  toBytes,
  zeroAddress,
} from 'viem';
import { mnemonicToAccount } from 'viem/accounts';

import { deployDiceGraph, diceDeploymentSources, loadDiceArtifact } from './deployment-graph.mjs';

const here = path.dirname(fileURLToPath(import.meta.url));
const clientDir = path.resolve(here, '..');
const repoRoot = path.resolve(clientDir, '..', '..');
const contractsDir = path.join(repoRoot, 'contracts');
const outDir = path.join(contractsDir, 'out');
const canonicalOut = path.join(contractsDir, 'out-local-canonical-randomness');
const localDir = path.join(repoRoot, 'testnet', 'apps', '420bet', 'local');
const manifestPath = path.join(localDir, 'dice-v1.deployment.json');
const rpcUrl = process.env.DICE_LOCAL_RPC ?? 'http://127.0.0.1:8545';
const port = new URL(rpcUrl).port || '8545';
const chainId = Number(process.env.DICE_LOCAL_CHAIN_ID ?? '31337');
const mnemonic = process.env.DICE_LOCAL_MNEMONIC ?? 'test test test test test test test test test test test junk';
const keepAlive = process.argv.includes('--keep-alive');

const deployer = mnemonicToAccount(mnemonic, { addressIndex: 0 });
const player = mnemonicToAccount(mnemonic, { addressIndex: 1 });
const publicClient = createPublicClient({ transport: http(rpcUrl) });
const wallet = createWalletClient({ account: deployer, transport: http(rpcUrl) });

const id = (value) => keccak256(toBytes(value));
const COMPONENT_BET = id('420.BET.CORE');
const VAULT = id('420BET.VAULT.CADC.1');
const MODULE = id('420BET.MODULE.DICE');
const MODULE_V2 = id('420BET.MODULE.DICE.V2');
const GAME = id('420BET.GAME.DICE');
const GAME_V2 = id('420BET.GAME.DICE.V2');
const OPERATOR = id('420BET.OPERATOR.1');
const RANDOMNESS = id('profile/randomness/v1');
const RISK = id('profile/risk/v1');
const SETTLEMENT = id('profile/settlement/v1');
const ACCESS = id('profile/access/v1');
const RULESET = id('ruleset/dice/v2');
const houseEdgeBps = 100; // Local fixture only.
const FEE_SCHEDULE = id('420BET.FEES.DICE.V2.ZERO');

const ACTION = Object.fromEntries([
  'VAULT_REGISTER','VAULT_RECORD_DEPOSIT','VAULT_SETTLE_WAGER','VAULT_RESERVE_LIABILITY','VAULT_RELEASE_LIABILITY',
  'PROFILE_REGISTER','MODULE_REGISTER','MODULE_APPROVE','OPERATOR_REGISTER','OPERATOR_ACTIVATE','GAME_REGISTER','GAME_ACTIVATE',
  'ACCESS_CONFIGURE','ACCESS_RECORD','ECONOMICS_CONFIGURE','ECONOMICS_BIND','ECONOMICS_FINALIZE','ECONOMICS_FUND',
  'RISK_CONFIGURE','RANDOMNESS_CONFIGURE','LP_DEPOSIT','VAULT_ESCROW_STAKE','RISK_RESERVE','WAGER_RECORD','RISK_RELEASE',
  'WAGER_SETTLE_RECORD','PLACE','RANDOMNESS_REQUEST','RANDOMNESS_FULFILL','SETTLE'
].map((name) => [name, id(`BET_${name}`)]));

function run(command, args, options = {}) {
  const result = spawnSync(command, args, { cwd: repoRoot, stdio: 'inherit', ...options });
  if (result.status !== 0) throw new Error(`${command} ${args.join(' ')} failed with ${result.status}`);
}

const artifact = (file, contract, directory = outDir) => loadDiceArtifact(directory, file, contract, directory === canonicalOut);

async function waitForRpc() {
  for (let attempt = 0; attempt < 100; attempt += 1) {
    try { if (await publicClient.getChainId()) return; } catch {}
    await new Promise((resolve) => setTimeout(resolve, 100));
  }
  throw new Error(`Anvil did not become ready at ${rpcUrl}`);
}

async function deploy(file, contract, args = [], directory = outDir) {
  return deployArtifact(contract, artifact(file, contract, directory), args);
}

async function deployArtifact(contract, a, args) {
  const hash = await wallet.deployContract({ abi: a.abi, bytecode: a.bytecode, args });
  const receipt = await publicClient.waitForTransactionReceipt({ hash });
  if (receipt.status !== 'success' || !receipt.contractAddress) throw new Error(`${contract} deployment had no contract address`);
  const address = getAddress(receipt.contractAddress);
  console.log(`deployed ${contract}: ${address}`);
  return { ...a, address };
}

async function write(target, functionName, args = []) {
  const hash = await wallet.writeContract({ address: target.address, abi: target.abi, functionName, args });
  const receipt = await publicClient.waitForTransactionReceipt({ hash });
  if (receipt.status !== 'success') throw new Error(`${functionName} reverted`);
  return receipt;
}

async function read(target, functionName, args = []) {
  return publicClient.readContract({ address: target.address, abi: target.abi, functionName, args });
}

let anvil;
try {
  // Build exactly the local Dice deployment inventory and its imported dependencies.
  // A global forge build on every PR compiles >1,000 unrelated files and can exhaust CI runners.
  if (chainId !== 31337) throw new Error('local proof fixture restricted to chain 31337');
  run('forge', ['build', 'src/bet/local/DiceLocalMocks420.sol', ...diceDeploymentSources], { cwd: contractsDir });
  run('forge', ['build', 'src/randomness/RandomnessRouter420.sol', 'src/bet/local/DiceLocalCanonicalVerifier420.sol', '--out', canonicalOut], { cwd: contractsDir });
  anvil = spawn('anvil', ['--port', port, '--chain-id', String(chainId), '--mnemonic', mnemonic, '--silent'], {
    cwd: repoRoot,
    stdio: keepAlive ? 'inherit' : 'ignore',
    detached: keepAlive,
  });
  await waitForRpc();
  if ((await publicClient.getChainId()) !== chainId) throw new Error('unexpected Anvil chain id');

  const caps = await deploy('DiceLocalMocks420', 'DiceLocalCapabilityRegistry420', [deployer.address]);
  const token = await deploy('DiceLocalMocks420', 'DiceLocalToken420');
  const graphInputs = {
    capabilityRegistry: caps.address, asset: token.address, withdrawalCooldown: 86400n,
    vaultId: VAULT, gameId: GAME, gameVersionId: GAME_V2, rulesetId: RULESET, houseEdgeBps,
  };
  await assert.rejects(deployDiceGraph(graphInputs, (file, name) => {
    const compiled = artifact(file, name);
    if (name !== 'SettlementEngine420') return compiled;
    return { ...compiled, abi: compiled.abi.map(entry => entry.type === 'constructor'
      ? { ...entry, inputs: entry.inputs.slice(0, -1) }
      : entry) };
  }, () => assert.fail('constructor mismatch must stop all graph broadcasts')), /preflight failed for SettlementEngine420/);

  const {
    auth, modules, profiles, access, operators, games, accounting, queue, economics, vault, risk,
    registry, wagerRouter, randomness, dice, settlement, diceView,
  } = await deployDiceGraph(graphInputs, artifact, deployArtifact);
  assert.equal(getAddress(await read(wagerRouter, 'economics')), economics.address);
  assert.equal(getAddress(await read(settlement, 'economics')), economics.address);

  const scopeVault = await read(auth, 'scopeForVault', [VAULT]);
  const scopeRandomness = await read(auth, 'scopeForProfile', [RANDOMNESS]);
  const scopeRisk = await read(auth, 'scopeForProfile', [RISK]);
  const scopeSettlement = await read(auth, 'scopeForProfile', [SETTLEMENT]);
  const scopeAccess = await read(auth, 'scopeForProfile', [ACCESS]);
  const scopeModule = await read(auth, 'scopeForModule', [MODULE, MODULE_V2]);
  const scopeOperator = await read(auth, 'scopeForOperator', [OPERATOR]);
  const scopeGame = await read(auth, 'scopeForGame', [GAME, GAME_V2]);
  const scopeGameVersion = await read(auth, 'scopeForGameVersion', [GAME_V2]);

  const allow = async (principal, action, scope) => write(caps, 'setAllowed', [principal, COMPONENT_BET, action, scope, true]);

  await allow(deployer.address, ACTION.VAULT_REGISTER, scopeVault);
  await write(accounting, 'registerVault', [VAULT, token.address]);
  await allow(vault.address, ACTION.VAULT_RECORD_DEPOSIT, scopeVault);
  await allow(vault.address, ACTION.VAULT_SETTLE_WAGER, scopeVault);
  await allow(risk.address, ACTION.VAULT_RESERVE_LIABILITY, scopeVault);
  await allow(risk.address, ACTION.VAULT_RELEASE_LIABILITY, scopeVault);

  for (const [profileId, profileType, scope] of [
    [RANDOMNESS, id('RANDOMNESS'), scopeRandomness],
    [RISK, id('RISK'), scopeRisk],
    [SETTLEMENT, id('SETTLEMENT'), scopeSettlement],
    [ACCESS, id('ACCESS'), scopeAccess],
  ]) {
    await allow(deployer.address, ACTION.PROFILE_REGISTER, scope);
    await write(profiles, 'registerProfile', [profileId, profileType, id(`manifest:${profileId}`), id(`artifact:${profileId}`)]);
  }

  await allow(deployer.address, ACTION.ACCESS_CONFIGURE, scopeAccess);
  await write(access, 'configurePolicy', [ACCESS, token.address, zeroAddress, [], 0n, 0n, 0n, id('access-policy')]);

  await allow(deployer.address, ACTION.MODULE_REGISTER, scopeModule);
  await allow(deployer.address, ACTION.MODULE_APPROVE, scopeModule);
  await write(modules, 'registerModule', [MODULE, MODULE_V2, dice.address, id('module-manifest'), id('module-code')]);
  await write(modules, 'approve', [MODULE_V2]);

  await allow(deployer.address, ACTION.OPERATOR_REGISTER, scopeOperator);
  await allow(deployer.address, ACTION.OPERATOR_ACTIVATE, scopeOperator);
  await write(operators, 'registerOperator', [OPERATOR, deployer.address, id('operator-manifest')]);
  await write(operators, 'activate', [OPERATOR]);

  await allow(deployer.address, ACTION.GAME_REGISTER, scopeGame);
  await allow(deployer.address, ACTION.GAME_ACTIVATE, scopeGame);
  await write(games, 'registerGame', [{
    gameId: GAME,
    gameVersionId: GAME_V2,
    moduleVersionId: MODULE_V2,
    rulesetId: RULESET,
    randomnessProfileId: RANDOMNESS,
    riskProfileId: RISK,
    settlementProfileId: SETTLEMENT,
    accessPolicyId: ACCESS,
    manifestHash: id('game-manifest'),
    productClass: 1,
    gameMode: 1,
    registeredAt: 0n,
    status: 0,
    exists: false,
  }]);

  await allow(deployer.address, ACTION.ECONOMICS_CONFIGURE, scopeGameVersion);
  await write(economics, 'configureFeeSchedule', [{
    scheduleId: FEE_SCHEDULE,
    gameVersionId: GAME_V2,
    protocolFeeBps: 0,
    operatorFeeBps: 0,
    protocolRecipient: zeroAddress,
    manifestHash: id('dice-zero-fee-v2'),
    exists: false,
  }]);

  await allow(deployer.address, ACTION.RISK_CONFIGURE, scopeRisk);
  await write(risk, 'configureProfile', [{
    profileId: RISK,
    maxStakePerWager: parseEther('200'),
    maxGrossPayoutPerWager: parseEther('600'),
    maxReservedLiabilityPerWager: parseEther('500'),
    maxReservedLiabilityPerGame: parseEther('800'),
    maxReservedLiabilityPerVault: parseEther('800'),
    maxReservedLiabilityPerCorrelationKey: parseEther('600'),
    manifestHash: id('risk-terms'),
    exists: false,
  }]);

  await allow(deployer.address, ACTION.RANDOMNESS_CONFIGURE, scopeRandomness);
  await write(randomness, 'configureProfile', [{
    profileId: RANDOMNESS,
    method: 1,
    primaryProvider: deployer.address,
    fallbackProvider: zeroAddress,
    fallbackDelay: 100n,
    securityLevelHash: id('security'),
    domainSeparator: id('dice-randomness-domain'),
    manifestHash: id('randomness-manifest'),
    exists: false,
  }]);

  const canonicalRegistry = await deploy('RandomnessRegistry','RandomnessRegistry',[deployer.address],canonicalOut);
  const canonicalRoutes = await deploy('RandomnessRouteRegistry420','RandomnessRouteRegistry420',[deployer.address],canonicalOut);
  const canonicalProfiles = await deploy('RandomnessProfileRegistry420','RandomnessProfileRegistry420',[deployer.address],canonicalOut);
  const verifier = await deploy('DiceLocalCanonicalVerifier420','DiceLocalCanonicalVerifier420',[],canonicalOut);
  const canonical = await deploy('RandomnessRouter420','RandomnessRouter420',[canonicalProfiles.address,canonicalRoutes.address,canonicalRegistry.address],canonicalOut);
  await write(canonicalRoutes,'setRoute',[RANDOMNESS,deployer.address,verifier.address,id('420.RANDOM.METHOD.NATIVE_THRESHOLD_VRF.V1'),id('fixture-stake'),id('fixture-route'),true]);
  await write(canonicalProfiles,'setProfile',[RANDOMNESS,RANDOMNESS,'0x'+'00'.repeat(32),100,604800,2,0,id('fixture-profile'),true]);
  await write(canonicalRegistry,'bindRouter',[canonical.address]);
  await allow(deployer.address,ACTION.RANDOMNESS_CONFIGURE,await read(auth,'scopeGlobal'));
  if(getAddress(await read(canonicalRegistry,'randomnessRouter'))!==canonical.address||getAddress(await read(canonical,'randomnessRegistry'))!==canonicalRegistry.address)throw Error('canonical reciprocal deployment mismatch');
  if(getAddress(await read(randomness,'authorization'))!==auth.address)throw Error('betting artifact identity mismatch');
  if(!await read(auth,'isAuthorized',[deployer.address,ACTION.RANDOMNESS_CONFIGURE,await read(auth,'scopeGlobal'),0n]))throw Error('global randomness capability missing');
  await publicClient.simulateContract({address:randomness.address,abi:randomness.abi,functionName:'bindCanonicalAuthority',args:[canonicalRegistry.address,canonical.address],account:deployer.address});
  await write(randomness,'bindCanonicalAuthority',[canonicalRegistry.address,canonical.address]);
  await write(randomness,'bindCanonicalProfile',[RANDOMNESS,RANDOMNESS]);
  if(getAddress(await read(randomness,'canonicalRouter'))!==canonical.address||getAddress(await read(randomness,'canonicalRegistry'))!==canonicalRegistry.address||await read(randomness,'canonicalProfile',[RANDOMNESS])!==RANDOMNESS) throw new Error('canonical randomness binding failed');
  await allow(deployer.address, ACTION.LP_DEPOSIT, scopeVault);
  await write(token, 'mint', [deployer.address, parseEther('1000')]);
  await write(token, 'approve', [vault.address, parseEther('1000')]);
  await write(vault, 'depositToken', [parseEther('1000')]);

  await allow(wagerRouter.address, ACTION.ACCESS_RECORD, scopeAccess);
  await allow(wagerRouter.address, ACTION.ECONOMICS_BIND, scopeGameVersion);
  await allow(wagerRouter.address, ACTION.VAULT_ESCROW_STAKE, scopeVault);
  await allow(wagerRouter.address, ACTION.RISK_RESERVE, scopeVault);
  await allow(wagerRouter.address, ACTION.WAGER_RECORD, scopeVault);
  await allow(settlement.address, ACTION.ECONOMICS_FINALIZE, scopeGameVersion);
  await allow(settlement.address, ACTION.RISK_RELEASE, scopeVault);
  await allow(settlement.address, ACTION.VAULT_SETTLE_WAGER, scopeVault);

  await allow(player.address, ACTION.PLACE, scopeGame);
  await write(token, 'mint', [player.address, parseEther('100')]);

  await write(settlement, 'bindDiceWagerRouter', [wagerRouter.address]);
  await write(games, 'activate', [GAME_V2]);
  fs.mkdirSync(localDir, { recursive: true });
  const sourceCommit = spawnSync('git', ['rev-parse', 'HEAD'], { cwd: repoRoot, encoding: 'utf8' }).stdout.trim();
  const manifest = {
    schema: '420bet-dice-v1-deployment-v1',
    status: 'PROMOTED',
    target: 'LOCAL_ANVIL',
    chain: {
      id: chainId,
      name: '420Bet DiceV1 Local Anvil',
      rpcUrl,
      nativeCurrency: { name: '420', symbol: '420', decimals: 18 },
    },
    contracts: {
      dice: dice.address,
      diceView: diceView.address,
      wagerRouter: wagerRouter.address,
      accessPolicy: access.address,
      economics: economics.address,
      vault: vault.address,
      asset: token.address,
      betAuthorization: auth.address,
    },
    ids: { gameId: GAME, gameVersionId: GAME_V2, operatorId: OPERATOR },
    economics: { feeScheduleId: FEE_SCHEDULE, protocolFeeBps: 0, operatorFeeBps: 0 },
    promotion: {
      deployer: deployer.address,
      sourceCommit,
      deployedAt: new Date().toISOString(),
    },
    local: {
      player: player.address,
      playerMnemonicIndex: 1,
      capabilityRegistry: caps.address,
      token: token.address,
      settlementEngine: settlement.address,
      randomnessRouter: randomness.address,
      canonicalRandomnessRouter: canonical.address,
      canonicalRandomnessRegistry: canonicalRegistry.address,
      canonicalRandomnessProfileId: RANDOMNESS,
      proofFixtureOnly: true,
      wagerRegistry: registry.address,
    },
  };
  fs.writeFileSync(manifestPath, `${JSON.stringify(manifest, null, 2)}\n`);
  console.log(`promoted local manifest: ${manifestPath}`);

  run('node', [path.join(clientDir, 'scripts', 'smoke-rpc.mjs'), manifestPath], { cwd: clientDir });
  run('node', [path.join(clientDir, 'scripts', 'manifest-to-config.mjs'), manifestPath], { cwd: clientDir });
  console.log('420Bet DiceV1 local deployment harness PASS');
  console.log(`player address: ${player.address}`);
  console.log(`browser config: ${path.join(clientDir, 'public', 'config.js')}`);

  if (keepAlive) {
    console.log(`Anvil left running at ${rpcUrl} (pid ${anvil.pid})`);
    anvil.unref();
  }
} finally {
  if (anvil && !keepAlive && !anvil.killed) anvil.kill('SIGTERM');
}
