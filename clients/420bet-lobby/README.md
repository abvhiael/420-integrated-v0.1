# 420Bet unified lobby — BET-AUDIT-6.1

Standalone Vite browser shell for discovery, category filtering and immersive navigation. Run `npm install && npm run dev` from this directory, `npm test` for catalogue tests and `npm run build` for a production bundle.

The lobby does **not** implement game logic, authentication, wallet signing, funding, betting, odds or settlement. Original clients remain authoritative. The repository has a Vite Dice client (`clients/420bet-dice-v1`), a standalone fantasy browser build (`clients/420bet-fantasy/daily`) and a Python sportsbook client (`clients/420bet-sports`); no public production route is assumed for any of them.

For an operator-controlled same-origin deployment, set `window.BET_LOBBY_CONFIG = { routes: { dice: '/games/dice/' }, status: { dice: 'preview' } }` before `src/main.js` executes, by adding a configuration script to the host page. URLs must be same-origin root paths; no default routes are enabled. The status setting is a discovery/launch hint only, **not** wagering authorization. Deployment must independently authorize eligible sessions and validate all transactions server-/chain-side. Do not mark games available solely because a bundle exists.

Returning to the lobby removes the embedded game iframe. **Active funded game sessions must not be launched through this initial embedded integration until the respective game client implements and verifies safe exit/session recovery.** Later stages 6.2–6.11 own that wiring. This shell does not silently execute exits, refunds, settlements or wallet operations.

No prediction market catalogue entries. User decision: BET-AUDIT-6.9 cancelled; retain numbering. Artwork uses CSS placeholders, never substitutes for canonical uploaded game artwork.

## Browse-only previews
All 13 tiles open a full-screen, view-only preview even without a configured game route. These are labelled placeholder screens, **not** completed individual game interfaces. When an approved same-origin route is configured, the lobby embeds that existing client. Neither case enables wagering through the lobby. The Return to Lobby control always remains available. Full game-screen previews require the dedicated 6.3–6.8 interfaces to be connected or rendered safely in non-transactional mode.

## Current view-only source adaptations
The Dice tile now opens an offline layout adaptation of `clients/420bet-dice-v1/src/shell.ts` (wallet/session, bet controls, result and history), and Fantasy opens an offline adaptation of `clients/420bet-fantasy/daily/web/index.html` (lineup, standings and challenges). The presentations are **not the full running original clients**; their transactional scripts and RPC dependencies cannot safely run without a configured environment. Every input/action in these adaptations is disabled. Source implementation remains untouched. Other games retain explicit upcoming-screen placeholders pending frontend work in BET-AUDIT-6.3–6.8. The preview implementations must be revisited as the authentic client interfaces become safely embeddable. No tests have been dispatched for this update.

## 6.2 Wallet identity and player transaction history

The lobby can identify a connected EIP-1193 account and chain when a wallet is explicitly connected. It does not inspect wallets on page load. The Connect Wallet action requests `eth_requestAccounts` and subsequent scoped identity refreshes use `eth_accounts`; account/chain/disconnect events invalidate the previous identity. This is **not** wagering authorization, a deposit, a transaction signer, or an account-based authentication proof. Individual games retain their established capability, wallet signing, settlement, and testnet gating.

### BET-R7 public finalized wager history

The lobby reads one wallet, chain and game per request from the same-origin `/api/420bet/player-history` route. Wallet connection selects the query scope. Any caller may look up publicly indexed wager events regardless of who owns the address. The response contains public acceptance and settlement provenance only. Private account details, credentials, poker cards, and off-chain session records require a separate authenticated and authorized service. This route does not receive credentials or read private storage.

The service binds each result to the public wager ID and immutable game/version. A canonical GameRegistry registration and same-receipt WagerRegistry/Router acceptance establish the player and version. A later same-receipt WagerRegistry/SettlementEngine pair establishes settlement, including when submitted by a keeper. Shared emitters and shared transaction hashes are supported. Unconfirmed, failed and unsupported transactions do not appear as wager activity. Up to 100 events are returned with their transaction hash, registry emitter, log index, block hash, genesis hash and pinned finalized checkpoint.

Run `npm run serve:history` with these settings.

| Setting | Required value |
| --- | --- |
| `BET_HISTORY_RELEASE_MANIFEST` | Path to a trusted, operator-published JSON manifest with `schema: "420bet-public-history-v1"`, `status: "PROMOTED"`, numeric `chainId`, `genesisHash`, `checkpoint: {number, hash}` and a nonempty `versions` array. Use a decimal string for the checkpoint height. |
| `versions[]` | `game` is the lobby slug. `gameId` and `gameVersionId` are the immutable on-chain IDs. Set `gameRegistry`, `wagerRegistry`, `wagerRouter` and `settlementEngine` to the approved emitters for that version. Multiple versions may use the same emitters. |
| `BET_HISTORY_INDEXER_DATABASE_URL` | A server-only connection to the 420Indexer PostgreSQL database using a role with SELECT access to `idx_checkpoints`, `idx_blocks`, `idx_canonical_history`, `idx_transactions`, `idx_receipts` and `idx_logs`. The Indexer must have retained genesis, game registrations and the relevant wager history. |
| `BET_HISTORY_HOST` / `BET_HISTORY_PORT` | Defaults to `127.0.0.1:8787`. The existing Vite proxy forwards the history path in development. |

Publish the manifest after verifying the designated chain, registry versions and deployed emitters. One PostgreSQL statement binds canonical history, successful receipts and event positions to the same database snapshot. A missing or changed pinned hash produces HTTP 503. Update the manifest to a newer approved finalized checkpoint to expose later events. The browser rejects mixed checkpoint or genesis values within a response.

On the official testnet, connect the same-origin route to the read-only service, apply the host's public API rate limits and verify live indexed acceptance and keeper-settlement receipts for each admitted version. This change includes no deployed connection string, approved live manifest or public service activation.

## BET-AUDIT-6.3 — Eight casino practice frontends

The eight casino tiles now open interactive, full-screen browser-only practice rooms instead of inert placeholders: Dice (under/over threshold), Keno (80 numbers, up to 10 picks, 20-number draw), Plinko (12 rows/13 buckets), Reference Slots (5 reels/4 rows, 7 symbol IDs), single-zero Roulette (0–36), Blackjack (simulated hand hit/stand), Mines (25-cell grid/1–24 mines and practice cash-out), and Crash (auto-cashout target only). All preserve a persistent Return to Lobby control. The application never calls a wallet or network from the practice engines and never awards balance, token, wagering or settlement credit.

**Practice is intentionally not the canonical resolver.** It uses independent simulated entropy and simplified presentation without importing approved paytables, wager hashes, payout calculations, resolved chain randomness or game economy. Visible results are clearly simulated. Treat no practice outcome, balance, win/loss assertion, or animation as proof of published on-chain behavior, precise RTP or winning stake. The canonical contract rules and parameters remain in `contracts/src/bet/*V1420.sol`; operator-controlled real gameplay must use independently qualified clients/canonical contracts and existing testnet approvals. Dice's existing transaction-capable client remains unchanged and can be integrated behind appropriate session and safe-exit gates later. This change does not activate any testnet transaction route.

Affected qualification: `npm test`, `npm run build` in `clients/420bet-lobby`; tests cover all eight practice state machines, dimensions and controls, no-wallet/no-transaction constraints, and existing lobby navigation. External official testnet/browser-provider/custody and funded wagers stay on the canonical 420Bet testnet work roadmap, not in the practice game mode.

## Neon Dice visual refresh

The Dice practice page now has an isolated cinematic UI layer (`src/dice-neon.js` plus scoped CSS in `src/style.css`). The page retains the canonical 0000–9999 practice-roll range, threshold controls, win-side feedback, recent simulated rolls, and **no transaction or wallet calls**. The lobby wordmark is text-only rather than using the provisional clover logo.

Two artwork assets belong in these **exact repository paths**:

- `clients/420bet-lobby/public/assets/420bet/dice/neon-smoke-wallpaper.webp` (1920×1080 full-screen smoke wallpaper)
- `clients/420bet-lobby/public/assets/420bet/dice/neon-dice.png` (transparent-edged two-dice overlay)

The UI uses a CSS gradient fallback until assets are committed. Uploading these exact files is an artwork-only change and does not activate any game economy or transaction route. Neither file is present in this PR until verified; do not claim asset integration complete before upload. Rendering and viewport tests should be rechecked once the PNG/WebP assets are committed.

## BET-R6 funded Dice entry

The host may add a separate funded Dice link after it approves and promotes a Dice V2 deployment. Publish the Dice client at the same-origin `/games/dice/` path with its generated `config.js`. Build that client with `npm run build -- --base /games/dice/`. Run `npm run manifest:config -- /path/to/promoted-dice.json` from the Dice client to generate the config and print the deployment SHA-256.

Supply the selected chain and exact deployment digest in the trusted lobby host configuration before the lobby loads.

```js
window.BET_LOBBY_CONFIG = {
  fundedRelease: {
    schema: '420bet-lobby-funded-v1',
    status: 'PROMOTED',
    products: {
      dice: {
        path: '/games/dice/',
        chainId: approvedChainId,
        deploymentSha256: approvedDeploymentSha256,
      },
    },
  },
};
```

Only Dice V2 has this funded adapter. The standard Dice tile and the casino, Video Poker, fantasy, sportsbook, and poker routes continue to use their existing practice, preview, or read-only clients. The host configuration is a release pin. Wallet identity and on-chain capability remain separate checks. Publish real values only after governance approves the release and verifies the deployment against the designated testnet.

Dice keeps pending placement and the latest accepted wager in browser storage scoped to chain, account, router and game version. Returning to the lobby and reopening funded Dice with that identity reloads the canonical receipt and game state. A browser refresh or connection failure can leave a submission pending. Resume it in Dice and supply the matching hash from the wallet if the tab closed before saving the hash. Keep the journal until the wallet and chain resolve the submission. The lobby exit never submits, cancels, voids or settles a wager.
