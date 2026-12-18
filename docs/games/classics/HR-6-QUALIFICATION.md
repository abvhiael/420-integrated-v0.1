# HR-6 — Authoritative online multiplayer

Status: CLOSED (restricted acceptance; public release remains gated).

- PR #1717; qualified head `f2665237d89e15a2d1dbb0e8978242d14fec48a4`; merge commit `4ffa181a91b8b95a7965aa1ff95dbcb6153aa2f2`.
- Backend run 50215171559, job 154869027229: PASS, race-enabled rules tests and build.
- Integration run 50215171508, job 154869026631: PASS; TestHR6AuthenticatedBrowser (564.59 s), TestHR6PostgreSQLMultiplayer (0.72 s).
- Four-seat mixed match (two humans, two bots), authenticated lobby and seat assignment, private projections, invalid action rejection, duplicate acknowledgement, chat, match completion, history and rematch; PostgreSQL migration replay, journal verification and session reconstruction.
- Evidence: artifacts 17190727975 and 17191401999, retained in [permanent qualification archive](https://chatgpt.com/library/d/6b24b74a4a5c81919274c8be935c6a33). Original download digests matched GitHub; independently retrieved archived copies matched byte-for-byte, SHA-256, ZIP integrity and head.txt. Full job logs and metadata retained alongside this record.
- Localhost fixture TLS handshake warnings did not prevent successful acceptance. No production release authorization; HR-5 wallet-free local mode remains separate. Online acceptance uses ordered private pass submissions with atomic exchange and a 100-point target. The browser test covers two human and two computer seats; process reconstruction is not an independent service-process crash test.
- 51 unrelated workflows excluded from acceptance. No additional qualification reruns requested for closure.
