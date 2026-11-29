# Repository agent instructions

For all implementation, audit, security qualification, merge and deployment work, follow [the repository-wide qualification policy](docs/qualification-policy.md). Qualify the exact implementation PR HEAD once. Archive and verify evidence on the separate `qualification-evidence` branch; never add evidence-only commits to a qualified implementation branch. Preserve all required gates and branch protections. Do not claim completion until qualification, evidence integrity and applicable deployment have been verified. Historical archives stay intact.

Apply dependency-aware qualification before every implementation. Preserve required security and shared-consumer gates; do not launch unrelated expensive tests for cosmetic or game-local changes. Use component-owned publication and the qualification policy's conservative scope rules.
