# TB-11 — Production deployment and final acceptance

Status: IN PROGRESS — TB-10 formally closed at `04be19c794818a2bb7b767fde38b82627c553802`. No live activation or qualification claimed yet.

Production activation is authorized by exact TB-10 qualification and archive evidence. Backend production mode requires the canonical rules identity, Go 1.26.12, authenticated room/session/rule/communications authority, timing constraints from migration 031 and least-privilege moderation storage from 032. Readiness requires real database connectivity and an active authoritative bot worker. Disabled and restricted modes remain fail-closed.

Frontend publication must preserve the canonical package, add only Tarabish runtime assets and catalogue integration, verify all bytes, retain the package and deploy without rebuilding. Verify canonical HTTPS routes, desktop/tablet/mobile guest matches, and authenticated room, game, social, reconnect/history/rematch behaviour. Production closure requires actual live gameplay, not deployment status alone.
