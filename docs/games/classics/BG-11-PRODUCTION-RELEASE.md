# BG-11 production release configuration

Release authorization: repository owner, assigned BG-11.1–11.4. Qualified baseline BG-9 head 064d215949b886f631d2162db5179ce817eee71a, PR #1563. BG-10.2 closure 787c6f8b10f1dd80640a06f0eae75ba7d5f27b29; original archive SHA-256 6022dd0387daf5257df72024374d8335726e7ef9d03ec5e90841a88f93c1fed7. Canonical rules v4 hash a90d2d46306434d70c11d0a3d8113e20c4fd349add7a416acc7b27f68dde125a.

## Authorized configuration (apply after qualification and merge)
Render service bonggoggles-social (srv-dc0iijm1egvs7382fkag), branch main:
- SOCIAL420_BACKGAMMON_MODE=production
- SOCIAL420_BACKGAMMON_RELEASE_AUTHORIZATION=bg11:064d215949b886f631d2162db5179ce817eee71a:6022dd0387daf5257df72024374d8335726e7ef9d03ec5e90841a88f93c1fed7
- Existing authenticated rooms, sessions, rules and communications must remain restricted-acceptance; database readiness and grants are checked at startup.

Cloudflare Pages bonggoggles, production main:
- BG_BACKGAMMON_ACTIVATION=production
- BG_BACKGAMMON_RELEASE_AUTHORIZATION=same evidence identifier
- BG_SOCIAL_API_URL=https://bonggoggles-social.onrender.com
- Existing account, rooms and communications activation flags must be true.

Authorization identifier is public release metadata, not a credential. Only trusted deployment operators may set service environment variables. Apply backend first, verify health and registration, then frontend. Do not set live production variables before successful qualification and merge. Rollback independently by setting respective Backgammon mode to disabled and deploying; do not modify other game flags or shared services. This document records approved configuration, not a claim that live deployment has occurred.
