# GO-10 — Production publication

Status: DEFERRED — wallet-free production release complete; Neon-dependent authenticated production qualification deferred until January 2027.

Repository-owner release authorization: explicit GO-10 assignment dated 2026-12-21; existing BC-0.12 evidence v2 policy. GO-9 merge 78604fe391ca3afa27b23a37c802f25066f31fe3, closure f67d3e5759e4943586be67906a17b41ccdd61f34. Rules go v1 SHA-256 86ccdc6c1867beb68b20e4a2b6744877bef7e30a4b0823e89c52a54f9619f9ee; activation token go10:78604fe391ca3afa27b23a37c802f25066f31fe3:3111e6fe1be4eb1ae95c725db89549707919eb5bc2d5a35f9f166eb9bb374326:9b6a77ce96302eaf3a5b85844c20336f198e1c68446292547b658c7a30d3ce81.

Production Neon project patient-night-81272367 / br-dark-cloud-becyw66f (main) returned HTTP 402 quota exceeded; branch state archived. Do not restart the shared Render service until production database access is restored and migrations 001–020 plus least-privilege readiness are verified. Existing live deployment dep-dcip4cmtlv9c738itf3g at 9db4f0635ddf6402c4eb8d74c554c203220012f9 is not a Go deployment. No new database grants or migrations claimed.

Local publication is independent of online release. Publish approved static Go title with online disabled if production backend is not healthy/qualified; preserve all existing Pages flags. For online activation require Render service Go 1.26.12 (GOTOOLCHAIN), SOCIAL420_GO_MODE=production and exact SOCIAL420_GO_RELEASE_AUTHORIZATION; verify startup DB preflight, canonical adapter and worker, then activate Pages Go flag only. Never replace existing environment variables.

Monitoring: inspect Render service health and Go readiness endpoint; alert on failure, DB connectivity, GO-4 bot worker errors and sustained 5xx; verify production catalogue, artwork checksums and local play. Rollback: set BG_GO_ACTIVATION=disabled in Pages and redeploy; local remains playable. Disable SOCIAL420_GO_MODE and redeploy only once DB health and shared service rollback safety verified. Preserve earlier known live deployment ID and Pages previous deployment. No automated production two-account match or recovery claimed without evidence. GO-3 authorized Article 7 exception retained.

Release gates run 50837626875: actual Go 1.26.12 service build and TestGO10ProductionAuthorization PASS, two JavaScript release-gate tests PASS. Archive SHA-256 `98fb3a9a1e9073c43e1d2cdc236038d918a3dd09302ece37489c764208ceaa24`, four independent internal checksums verified, candidate `8afc80f7f744e959e80157af77e665a2d89a4e6f`.
Neon compute start returned HTTP 423 quota exceeded, request 54d69461-09a6-44ab-9ebb-11dfbdb9a6b7. Existing Render app logs repeatedly report BC-0.6 deadline sweep unavailable. No destructive restore, plan upgrade, deployment or grant bypass attempted.

Merged PR [#1739](https://github.com/abvhiael/420-integrated-v0.1/pull/1739) at `98eefe325a352be4094ae2b9cf8f1ef5390e9f85`. Render GOTOOLCHAIN=go1.26.12 saved with deploy=false; the previous running service was not restarted. Neon project metadata reports quota reset at 2027-01-01T00:00:00Z. Local production publication [run #50838530080](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50838530080) uses the merged commit with online Go disabled; live wallet-free acceptance subsequently passed; see below.

## Live publication acceptance — 2026-12-21

Run [50838530080](https://github.com/abvhiael/420-integrated-v0.1/actions/runs/50838530080) completed successfully. Exact merged candidate 98eefe325a352be4094ae2b9cf8f1ef5390e9f85 published at https://ea72e916.bonggoggles.pages.dev and verified at the production domain. All 74 assets, catalogue Play link, two guest actions and browser-local recovery passed. Both original ZIPs are permanently retained in GO-10-evidence/run-50838530080; byte sizes, outer SHA-256, Git blob identities, eight internal checksums and cross-archive screenshot SHA-256 independently verified. No qualification rerun.

Fresh production SQL connectivity probe again returned HTTP 402 quota exceeded; compute remains idle. Quota reset is reported as 2027-01-01T00:00:00Z. No paid plan change, destructive restore, backend deployment or online activation attempted. GO-10 remains OPEN for production database availability, migration/grants readiness, authenticated activation, live multiplayer and recovery verification, and formal closure.

## Owner-authorized deferral — 2026-12-21

The owner directed that Neon database qualification be deferred until after the New Year. The wallet-free production release is complete, merged, live, and independently verified; its original evidence is permanently retained at archive commit `ae639cf54922271fac87d90dcf18562c5247b73e` (archive operation #50848777370). Retain all successful GO-1–GO-10 evidence. Do not rerun successful qualification or republish the local game solely because the database is unavailable.

Resume no earlier than January 1, 2027, after confirming actual quota reset and SQL connectivity. Carry forward only the database-dependent requirements: production database migrations and least-privilege grants, patched Render service deployment and readiness, authenticated Go production activation, live multiplayer/rooms/chat/history/rematch and recovery acceptance, authenticated evidence archival, and final full GO-10 closure. No production online release or database recovery is claimed. Keep online Go disabled until those readiness gates pass. No billing changes or retries are authorized by this deferral.
