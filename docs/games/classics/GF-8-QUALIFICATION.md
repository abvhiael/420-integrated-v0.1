# GF-8 — adversarial security

Pending dedicated qualification. GF-6 and GF-7 accepted implementation retained. Tests enforce seat-private card projections, Pond secrecy, request validation, server randomness, bounded bots, concurrent command serialization, journal and history integrity, chat isolation, authentication removal and deployed CSP. Dedicated PostgreSQL matrix covers 2–4 seats and all three formats; Chromium covers three seat/format configurations. Evidence retained separately following successful qualification.

Server-side authentication acceptance uses actual database expiry, upstream token revocation through the established identity broker fixture, and server logout while retaining the original browser credential. Eight protected routes must deny access; authoritative game state and chat must remain unchanged, and a separate valid credential must still play. Native PostgreSQL 16 provisioning avoids Docker Hub rate limits. Acceptance remains pending workflow execution.
