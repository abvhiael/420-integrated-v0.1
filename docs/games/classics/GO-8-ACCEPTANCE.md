# GO-8 — Scoring agreement and game review

Status: IMPLEMENTATION CANDIDATE — qualification pending. Production activation unchanged.

Uses the canonical GO-3 Japanese scoring, Article 7 confirmation, bilateral acceptance and journal transition rules. Scoring presentation shows authoritative classification, effective prisoners, komi, neutral and seki intersections and acceptance state. Completed online matches expose only the authenticated seat's already validated journal; review never submits match commands. Local review and completed online review use a separate worker and isolated board, canonical replay, captured coordinates, SGF export and optional heuristic AI analysis. Online timeout result remains server-authoritative.

Outstanding: focused frontend, actual PostgreSQL concurrency/restart and authenticated Chromium acceptance; evidence archive, reconciliation and formal closure.
