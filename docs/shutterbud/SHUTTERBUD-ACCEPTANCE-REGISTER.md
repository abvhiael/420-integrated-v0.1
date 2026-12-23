# SB-01 acceptance register

Candidate only; no claim of passed CI, deployment, merged or closed status. Evidence must match exact implementation commit and be archived and independently checked before closure.

| ID | Acceptance criterion | Implementation evidence | Qualification |
| --- | --- | --- | --- |
| SB01-A | Pinned SmokeSignals and BongGoggles source audit | audit.json | Pending exact-head CI |
| SB01-B | Frozen product, service ownership and economic architecture | SHUTTERBUD-ARCHITECTURE.md | Pending exact-head CI |
| SB01-C | Application identifiers, workspace and deployment topology | manifest.json; architecture | Pending exact-head CI |
| SB01-D | Frontend/backend/worker/database roles and API ownership | architecture; component README files | Pending exact-head CI |
| SB01-E | Wallet-free ordinary participation; Wallet-authorized settlement | manifest.json; architecture | Pending exact-head CI |
| SB01-F | Canonical roadmap and acceptance register | SHUTTERBUD-ROADMAP.md; SHUTTERBUD-ACCEPTANCE-REGISTER.md | Pending exact-head CI |
| SB01-G | Focused CI with fail-closed configuration and negative tests | .github/workflows/sb01-foundation.yml; qualification | Pending exact-head CI |
| SB01-H | Unqualified financial and external services disabled | manifest.json; policy.mjs; tests | Pending exact-head CI |

Closure: focused CI success; inspect logs, archive SHA-256 evidence; independently read back; verify main ancestry and authorized integration; formally close. No deployment or external transactions in SB-01.
