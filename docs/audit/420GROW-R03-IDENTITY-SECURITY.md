# GROW-R03 — Identity, authentication and session security

**State:** implementation committed; qualification pending. **Priority:** P0. R01 and R02 evidence remains historical exact-source evidence; this milestone changes only the private authentication dependency boundary. Grow remains consumer-only, without any Genesis service ID, Wallet signing, chain-write, payment or public-record authority.

## Definitive architecture

The private workspace requires three independently checked facts: (1) native TLS 1.3 with the exact operator-CA-verified client leaf, a single canonical Grow SPIFFE tenant/member SAN and current certificate validity; (2) the actual confidential AUTH-13 app gateway for the pinned application `420grow`, at `https://grow.420integrated.org`, re-introspecting the central parent/app token on every authenticated private request; (3) an active operator-enrolled tenant membership, certificate fingerprint and explicit app-subject mapping. The opaque UUID returned by 420ID is app-specific, not a global account ID, email, wallet, membership role or tenant selector. Enrollment is out-of-band and cannot be performed by the web runtime. The same account can be separately enrolled in different tenants; the selected tenant is only the verified certificate's tenant, not a request field.

The private Go server mounts the existing confidential gateway and private API on the same native TLS listener; it rejects forwarded-header trust, wrong host and TLS below 1.3 before any route. The public directory remains anonymous and separate in authority; no public directory login or browser display response is trusted by the private API. The gateway's existing trusted-proxy compatibility flag is required by its constructor, but the Grow wrapper never accepts proxy-only requests. No changes to shared 420ID code or other application gateways.

## Session and recovery

- New Grow session issuance requires both credentials and the exact operator mapping; random 256-bit Grow cookie secret hashed at rest, exact app cookie digest separately bound, certificate fingerprint and local/app subjects bound. Cookie is Host-only, Secure, HttpOnly, SameSite Strict. Session expires at the earlier of eight hours and leaf expiry; central account/app expiry, revocation or suspension is rechecked each request.
- New login rotates older Grow sessions for the same member/certificate. Migration 0014 permanently retires all legacy certificate-only cookies. Changes to local membership role/scope/state, certificate enrollment or account mapping irreversibly retire existing sessions; reinstatement requires fresh login. Operator enrollment changes and session issuance serialize by tenant/member advisory lock. Certificate rotation requires enrolling a new leaf and revoking the old one; no automatic re-enrollment.
- Central suspension, revocation, wrong application, wrong subject, expired/invalid token or provider outage denies access; no cached or browser-derived identity. The central introspection API is authoritative for account state and parent session revision. A temporary outage may recover with the same still-valid credential pair; a new 420ID app session cannot revive an older Grow cookie. Local logout revokes the Grow cookie, and the browser also invokes confidential app logout. No other application's session is signed out by Grow.
- Unsafe methods require exact same-origin Origin, unambiguous CSRF proof and cookie, and same-origin Fetch Metadata when present. Private browser routes never allow cross-origin overrides. Every admitted SQL action consumes a tenant/member-scoped request UUID before side effects. Duplicate request IDs remain denied after session rotation. A lost response is an uncertain outcome; refresh authorized records before any new request ID. This is at-most-once admission, not a cross-service exactly-once guarantee. Revocation is enforced on subsequent authentication after the state commits; already authorized in-flight operations may finish. Browser clears private DOM on page hide, expiry, or failed data access; visible data is not a live revocation channel.
- Dedicated cultivation runtime: SELECT only on memberships, certificates and mapping; SELECT/INSERT on sessions and action request ledger, UPDATE(revoked_at) only on sessions. No runtime enrollment, table ownership, BYPASSRLS or privilege escalation. FORCE RLS on all five identity tables; startup verifies privileges. Operator manages lifecycle in isolated transactions with appropriate tenant context.

## Role matrix

| Role | Private read scope | Local action grants |
| --- | --- | --- |
| OWNER | All authorized sections | Ten R02 local actions |
| MANAGER | All authorized sections | Ten R02 local actions |
| TECHNICIAN | Authorized sections including observation | Plant, cultivation, harvest and advisory review |
| REVIEWER | Authorized sections except equipment | Internal inventory export only |
| MAINTAINER | Equipment observation only | No mutation |
| Missing, suspended, revoked, unmapped or mismatched identity | None | None |

Existing facility/zone restrictions and backend domain authorization remain authoritative; a role's section list cannot widen them. No actuation, settlement, Wallet or public publication grant exists.

## Deployment prerequisites (not provisioned)

Use the canonical approved Grow origin on a native TLS-capable ingress; no ordinary Render/Cloudflare TLS termination for private requests. Set `GROW_420ID_MODE=dual-native-tls`, distinct verify-full `GROW_PRIVATE_DATABASE_URL` and `GROW_420ID_DATABASE_URL` databases and runtime roles, independent 32-byte base64url `GROW_420ID_CLIENT_SECRET` and `GROW_420ID_SESSION_KEY`, existing native TLS server and client CA files and static directory. Register only the pinned AUTH-13 Grow callback `https://grow.420integrated.org/420id-api/auth/callback` at the central authority, apply existing gateway schema with operator-only migration credentials, and apply Grow migrations through 0014. Use a reviewed operator enrollment process to establish local membership, verified app-subject mapping and leaf fingerprint; never copy a global identity ID or browser-provided role. Do not publish secrets, client certificates/keys, account mappings or database URLs. Actual DNS/hosting, operator enrollment, central client registration, real browser/device certificates, recovery drill, external provider and live acceptance remain GROW-R04/R16/R17 and V2-16 gates; **NO_GO**.

## Qualification

Use only the Grow private dashboard/server and relevant browser boundary tests, real disposable PostgreSQL, native TLS clients, actual confidential gateway and a controlled fixture for its external central HTTP responses. The fixture exercises protocol exchange/introspection and revocation, not live central 420ID deployment. Retain unchanged R02 consumer-only evidence. No broad AUTH, Resource, Solidity, other apps, games or deployment rehearsals are authorized.
