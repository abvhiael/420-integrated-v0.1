# RANDOM-AUDIT-5.3 Gate A security status

Gate A remains open. Production authorization is disabled in the provider inventory and release gate. The controlled-testnet service limits proof requests to the configured private development chain and pins its genesis identity.

| Review area | Implemented control | Qualification still required |
| --- | --- | --- |
| Native secret arithmetic | Pinned Constantine BN254 build. DKG, scalar validation and DLEQ use the native backend. Qualification exercises known answers, differential arithmetic, statistical timing and the deployed EVM verifier. | Verify the native build and linked library identities in the deployed image. |
| Committee and custody | Members authenticate each other with pinned mutual TLS, exchange encrypted contributions and sign a common transcript. The remote witness protects journal and custody state against local rollback. | Verify live restart, interrupted transactions, threshold availability, separate witness recovery and retention controls for retired exchange keys. |
| Authorization and economics | Proof generation checks the chain, request, route, code identities and current dual-signature approval. The router's existing settlement and VOID policy stay in force. | Bind genuine testnet identities and owner approvals, exercise authenticated live RPC, then verify the live request lifecycle and recovery. |

Separate AI-assisted reviews cover the implementation. Governance approval requires the named owner and the actual qualification evidence. Record review and qualification artifacts against the exact evaluated source before closing Gate A.
