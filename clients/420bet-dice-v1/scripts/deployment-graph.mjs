import fs from 'node:fs';
import path from 'node:path';
import { encodeDeployData, zeroAddress } from 'viem';

const contracts = [
  ['auth', 'BetAuthorization420', d => [d.capabilityRegistry]],
  ['modules', 'BetModuleRegistry420', d => [d.auth]],
  ['profiles', 'BetProfileRegistry420', d => [d.auth]],
  ['access', 'BetAccessPolicy420', d => [d.auth, d.profiles]],
  ['operators', 'BetOperatorRegistry420', d => [d.auth]],
  ['games', 'BetGameRegistry420', d => [d.auth, d.modules, d.profiles]],
  ['accounting', 'VaultAccounting420', d => [d.auth]],
  ['queue', 'WithdrawalQueue420', d => [d.auth]],
  ['economics', 'BetEconomics420', d => [d.auth, d.operators, d.asset]],
  ['vault', 'BankrollVault420', d => [d.vaultId, d.asset, d.auth, d.accounting, d.queue, d.withdrawalCooldown]],
  ['risk', 'RiskManager420', d => [d.auth, d.profiles, d.accounting]],
  ['registry', 'BetRegistry420', d => [d.auth]],
  ['wagerRouter', 'WagerRouter420', d => [
    d.auth, d.games, d.modules, d.operators, d.profiles, d.access, d.economics, d.risk, d.registry, d.vault,
  ]],
  ['randomness', 'RandomnessRouter420', d => [d.auth, d.profiles, d.registry]],
  ['dice', 'DiceV2420', d => [d.registry, d.randomness, d.gameId, d.gameVersionId, d.rulesetId, d.houseEdgeBps]],
  ['settlement', 'SettlementEngine420', d => [d.auth, d.registry, d.risk, d.vault, d.economics]],
  ['diceView', 'DiceV1View420', d => [d.registry, d.randomness, d.dice]],
];

export const diceDeploymentSources = contracts.map(([, name]) => `src/bet/${name}.sol`);

export async function deployDiceGraph(inputs, artifact, deploy) {
  const addresses = { ...inputs };
  const plan = contracts.map(([key, name, makeArgs]) => {
    try {
      const compiled = artifact(name, name);
      if (!/^0x(?:[0-9a-f]{2})+$/i.test(compiled.bytecode)) throw new Error('invalid deployment bytecode');
      encodeDeployData({ ...compiled, args: makeArgs(addresses) });
      // Earlier nodes are represented by ABI-valid addresses until deployment.
      addresses[key] = zeroAddress;
      return { key, name, makeArgs, compiled };
    } catch (error) {
      throw new Error(`Dice deployment preflight failed for ${name}: ${error.shortMessage ?? error.message}`, { cause: error });
    }
  });

  const deployed = {};
  for (const { key, name, makeArgs, compiled } of plan) {
    deployed[key] = await deploy(name, compiled, makeArgs(addresses));
    addresses[key] = deployed[key].address;
  }
  return deployed;
}

export function loadDiceArtifact(directory, file, contract, canonical = false) {
  const folder = path.join(directory, `${file}.sol`);
  const candidates = fs.readdirSync(folder).filter(name =>
    name === `${contract}.json` || (name.startsWith(`${contract}.`) && name.endsWith('.json')),
  );
  const required = canonical
    ? ['randomnessRegistry', 'profileRegistry', 'routeRegistry', 'requestPersistentRandomness']
    : ['bindCanonicalAuthority', 'bindCanonicalProfile', 'authorization', 'wagerRegistry'];
  const incompatible = canonical ? 'bindCanonicalAuthority' : 'requestPersistentRandomness';
  const matches = candidates.map(name => JSON.parse(fs.readFileSync(path.join(folder, name), 'utf8')))
    .filter(candidate => {
      if (contract !== 'RandomnessRouter420') return true;
      const methods = new Set(candidate.abi.filter(entry => entry.type === 'function').map(entry => entry.name));
      return required.every(name => methods.has(name)) && !methods.has(incompatible);
    });
  if (matches.length !== 1) throw new Error(`ambiguous or missing artifact for ${contract} in ${folder}`);
  const { abi, bytecode } = matches[0];
  const object = bytecode?.object;
  if (!object) throw new Error(`missing bytecode for ${contract}`);
  return { abi, bytecode: object.startsWith('0x') ? object : `0x${object}` };
}
