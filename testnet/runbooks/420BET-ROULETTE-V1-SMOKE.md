# 420Bet RouletteV1 deployment and smoke runbook

This runbook defines the release gate for the first-party RouletteV1 package. It verifies a promoted European single-zero Roulette deployment without granting the frontend, manifest, or smoke tooling any outcome authority.

## 1. Release artifacts

The release package must contain and deploy the qualified contracts:

- `RouletteV1420`
- `RouletteV1View420`
- the shared `WagerRouter420`
- the shared `RandomnessRouter420`
- the shared `SettlementEngine420`
- the shared `BetRegistry420`
- the configured `BankrollVault420`
- the configured `BetAccessPolicy420`
- `BetAuthorization420`

Use `testnet/apps/420bet/roulette-v1.deployment.example.json` only as a schema example. It is intentionally non-promotable placeholder evidence and must never be treated as a live deployment.

## 2. Prepare the release manifest

Populate the single `420bet-roulette-v1-deployment-v1` JSON manifest using the example as a field inventory. Keep addresses and typed IDs in `contracts` and `ids`. Populate `verification` with the genesis hash, finalized checkpoint (decimal block number and hash), Keccak-256 runtime bytecode hashes, successful deployment transaction hashes, and the three funded wager IDs with their placement and settlement transaction hashes.

Include deployment receipts for each runtime in the inventory. For an approved genesis predeploy, omit its deployment receipt and declare the exact address and runtime hash in the independently approved trust policy. For native 420 use the zero stake-asset address and omit its runtime and deployment entries.

Run schema preflight before collecting live evidence:

```bash
python3 scripts/verify-420bet-roulette-release.py roulette-v1.deployment.json
```

Preflight reports only presence and shape, including rejection of the example. The manifest's `PROMOTED` field declares the proposed release. Release automation must consume successful promotion verification before publishing or enabling that release.

## 3. Verify before promotion

The release operator supplies trusted inputs separately from the candidate bytes. Use a designated RPC with archive state, the `finalized` tag, and EIP-1898 block-hash references for codes and calls. The trust policy must contain `chainId`, `genesisHash`, `rpcUrl` and independently qualified `sourceCommit`. Its optional `genesisPredeploys` object maps contract names to `address` and `runtimeHash`. Obtain the expected Ed25519 public key through the approved release authority. The detached signature covers the exact JSON bytes, including the checkpoint and evidence inventory.

```bash
openssl pkeyutl -sign -rawin -inkey "$ROULETTE_SIGNER_KEY" \
  -in roulette-v1.deployment.json -out roulette-v1.deployment.sig

python3 scripts/verify-420bet-roulette-release.py roulette-v1.deployment.json \
  --promote --signature roulette-v1.deployment.sig \
  --public-key "$ROULETTE_TRUSTED_PUBLIC_KEY" --trust "$ROULETTE_TRUST_POLICY" \
  > roulette-v1.verification.json
```

Require exit zero and a `VERIFIED` report bound to the exact manifest SHA-256 before advancing. The report records the designated chain, checkpoint and number of independently identified funded wagers. The verifier checks canonical finality before and after collecting evidence, reads bytecode and bindings at the pinned hash, and checks each receipt block against the canonical chain. It verifies both resolver mappings, active game/module/profile/operator identities, custody and randomness bindings, and authentic placement and economic settlement events for the three recorded wagers.

Target deployments and approval keys must come from release governance. Fixture success exercises the verifier only. The wager smoke below supplies separately reviewed coverage of bet categories, replay and expiry.

## 4. Execute a real wager smoke

Use a funded test wallet or 420 Smart Account with only the scoped `BET_PLACE` capability required for the promoted Roulette game/version and stake limit.

Run at least these live wagers with small stakes:

- one even-money outside bet, such as RED;
- one dozen or column bet;
- one straight-up number bet, preferably including a dedicated straight-zero smoke when practical.

For each wager:

1. derive the parameter hash using the deployed RouletteV1 contract;
2. derive `maxGrossPayout` from `requiredMaxGrossPayout` rather than from UI constants;
3. submit through `WagerRouter420.placeRouletteWager(request, params)` before the deadline, after governance has immutably bound the approved resolver with `WagerRouter420.bindRouletteResolver`; never use generic `placeWager` for Roulette;
4. record the transaction hash and canonical wager ID;
5. confirm stake escrow and exact maximum liability are reserved before randomness exists;
6. request randomness through the configured `RandomnessRouter420` path;
7. confirm the UI/client does not invent or preview a pocket before fulfillment;
8. allow the configured provider to fulfill one canonical root;
9. resolve the pocket through `RouletteV1420`;
10. settle through `SettlementEngine420.settleRoulette(wagerId, params)` with the governance-bound Roulette resolver; never use generic caller-selected `settle` for Roulette;
11. confirm stake escrow and risk liability clear exactly once;
12. confirm economics finalization occurs exactly once;
13. read the wager through `RouletteV1View420` and independently reproduce the same pocket, outcome, payout, params hash and randomness root.

## 5. Canonical roulette assertions

The live smoke must preserve the qualified RouletteV1 rules:

- wheel pockets are exactly `0..36`;
- zero is neither red nor black, neither even nor odd for betting purposes, and is outside low/high, dozens and columns;
- a straight bet wins only its selected pocket and pays 36x gross;
- a dozen or column winner pays 3x gross;
- red/black, odd/even and low/high winners pay 2x gross;
- the contract derives the payout schedule; callers do not supply a payout multiplier;
- the accepted wager's `maxGrossPayout` exactly equals `requiredMaxGrossPayout(stake, params)`;
- one canonical randomness root produces one deterministic pocket;
- replay of the same canonical state reproduces the same result;
- after a wager is VOID, RouletteV1 must not expose a new game outcome;
- after the wager deadline, the Phase B terminal rules remain authoritative: non-VOID economic settlement is forbidden and permissionless deterministic VOID remains the rescue path.

## 6. Failure and retry checks

Before release qualification, exercise at least one controlled failure/retry path on the target environment or an equivalent production-faithful staging deployment:

- repeat the same settlement and confirm it is idempotent;
- attempt a conflicting second settlement and confirm rejection;
- attempt parameter reinterpretation and confirm `ParamsMismatch`/equivalent failure;
- attempt settlement after deadline and confirm only VOID is legal;
- allow an accepted wager to expire without randomness fulfillment and confirm `voidExpired` releases escrow, liability and fee reservation without creating fee claims;
- confirm a late committed randomness proof remains auditable but cannot restore post-deadline economic authority.

## 7. Final release qualification

RouletteV1 is release-qualified only when all of the following are true on the same source head:

- Solidity Contracts is green;
- 420 Integrated Qualification is green;
- 420 Genesis Contract Verification is green, including the Roulette release-manifest validator;
- 420 Genesis Contract Hardening is green, including the Slither high-severity gate;
- the existing 420Bet Dice Client compatibility workflow remains green;
- the signed Roulette manifest passes `verify-420bet-roulette-release.py --promote` at the approved finalized checkpoint;
- a live/staging wager smoke reproduces the canonical result through `RouletteV1View420`.

The authoritative release path is:

`wallet/smart account -> WagerRouter420 -> stake escrow + risk reservation -> RandomnessRouter420 -> RouletteV1420 -> SettlementEngine420 -> RouletteV1View420 -> independently reproducible transcript`

Frontend animation, wheel graphics, client-selected multipliers, or locally generated pockets are never evidence of outcome correctness.

## 8. BET-AUDIT-4.5 release-authorization boundary

This runbook is a **testnet/production acceptance gate**, not evidence that a live environment has been deployed. `bindRouletteResolver` is version-scoped and single-use; the module registry implementation and wager registry must match the approved Roulette resolver before admission. Generic wager entry and generic economic settlement are prohibited for Roulette. The selected 37-pocket rules and 36x/3x/2x gross schedules are executable local rules; live funding, jurisdiction policy and operator/risk approval remain in `docs/420BET-TESTNET-WORK-ROADMAP.md`. Release activation requires the finalized-chain verification report and the approved funded smoke record.

### Finalized deterministic replay

Each signed `verification.wagerReceipts` entry must include integer `kind` (1 straight, 2 red, 3 black, 4 even, 5 odd, 6 low, 7 high, 8 dozen, 9 column) and `selection` (0–36 straight; 1–3 dozen/column; otherwise 0). The release verifier independently recomputes the immutable terms hash, canonical root-derived pocket, European gross return and reserve; compares the pinned resolver, registry terminal record and acceptance/settlement receipts; and rejects any discrepancy. Placeholder examples are not live evidence.
