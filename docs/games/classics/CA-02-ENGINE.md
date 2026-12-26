# CA-02 — Deterministic Canasta rules engine (BC-17)

Status: implementation candidate, qualification pending. No gameplay activation.

Independent ES-module and Go implementations use the frozen CA-01 v1.0.0 profile. Unique physical card identities, secure Fisher–Yates shuffle, deterministic fixture constructor, atomic transitions, frozen and blocked pile handling, multi-meld opening, special cards, temporary partnerships, score journal, hand rotation, match results and private projections are exposed. The engine accepts typed, versioned commands; the account-social service must bind the acting seat to the authenticated room participant in CA-05. Permission expiry is a trusted version-bound transition; durable deadlines and disconnect scheduling belong to CA-05. Raw authority state and replay journals contain the deck and must never be sent to clients; only the seat projection is public.

Qualification: eleven independent JSON fixture files, JavaScript and Go actual-output comparison, full-state SHA-256 hashes, private projection checks, accepted/rejected command checks, scoring, and three complete zero-score match trajectories. See `qualification/ca02/` after qualification. No unrelated tests or application deployment are required for this isolated engine milestone. CA-03–CA-10 remain gated.
