# 420AppStore discovery and Wallet launch

| Surface | Contents |
| --- | --- |
| `/v1/apps/curated` and curated browser cards | Genesis product descriptions, expression status and guides. |
| `/v1/apps`, search, categories and **Registered apps** | The current active application-profile version from the finalized catalogue. The browse page groups curated and active Registry entries. The Registered apps page includes the full active Registry listing. |
| `/v1/app-history`, `/v1/app-history/{serviceId}`, optional `?version=N`, and **Historical versions** | Finalized application records that are inactive or superseded. Historical responses contain Registry provenance and status. |
| `/v1/apps/{serviceId}` | Registry detail and history links. A current active release may offer the supported HTTPS 420Wallet review page. |

AppStore's release operator configures `APPSTORE_WALLET_RECEIVER_URL` as the HTTPS URL ending in `/appstore-launch.html` and `APPSTORE_LAUNCH_POLICY` as a JSON file with schema `420-appstore-launch-v1`, numeric `chainId` and `releases`. Each release contains a bytes32 Registry `serviceId`, numeric `version`, approved HTTPS `origin` and exact HTTPS `url`. Use canonical URLs with an explicit path and no query or fragment. Wallet's own `runtime-config.json` publishes `appstoreLaunch` with independently approved copies of these fields, plus `registryAddress`, `registryRuntimeHash` and `genesisHash`. Its `network.rpcUrl` must support browser JSON-RPC and canonical block-hash selectors. Set `maxFinalizedLag` when the approved network needs a threshold other than 32 finalized blocks. The allowed interval is 0 to 256 blocks.

The AppStore checks for the receiver page marker before advertising a handoff. The link fragment carries chain, service, version, exact destination and finalized checkpoint. Wallet checks the link against its own release policy, verifies network and checkpoint through its read RPC, and resolves the latest canonical Registry service and application profile. It also verifies the Registry and implementation runtime hashes. The review page uses only public RPC reads. An explicit Continue click rechecks the release and chain before website navigation. The page has no signing, granting, spending or confirmation interface.

| Condition | Outcome |
| --- | --- |
| Deprecated or inactive | Discovery omits the inactive release. History remains readable. Wallet blocks continuation from an older AppStore page. |
| Superseded | The old version moves to history. Wallet rejects its saved link, even before the catalogue refreshes. |
| Wrong chain or genesis | Wallet blocks continuation. |
| Changed destination, including another path at the approved origin | Wallet blocks continuation. |
| Stale, unfinalized or replaced checkpoint | Wallet asks the user to refresh AppStore. |
| Missing handler or release approval | AppStore leaves the launch control unavailable. An opened but unconfigured Wallet receiver leaves Continue disabled. |
| Signing, grant, spend or automatic confirmation fields | Wallet rejects the handoff. The receiver's only available action is explicit website navigation. |

The local Anvil qualification uses the current ProtocolRegistry, real Indexer ingestion, AppStore composition and the production Wallet resolver. Browser rendering and additional rejection cases run in the AppStore and Wallet test suites. Publishing release pins and checking the hosted Wallet receiver on the approved network belong to testnet qualification.
