# GF-7 — Session continuity and recovery

GF-6 baseline: 16076066f0f329f50194314080f6927f943ff85b. GF-7 acceptance pending PR #1700.

The authoritative database persists the complete rule frame and action journal. Commands bind authenticated actor, request ID, expected sequence and rules revision. Retries reuse the same request identity; stale or conflicting commands cannot overwrite committed state. Browser recovery revalidates principal and room membership, reloads the authoritative projection and reconciles pending commands without exposing opponent hands. A temporary disconnect is not a resignation. Explicit authenticated resignation uses the existing terminal lifecycle; rematch creation is idempotent and preserves the configured series format. Bot scheduling resumes from durable authoritative state. Room chat is scoped to membership and reloads from the server.

Qualification requires actual process restart, authenticated browser recovery across 2–4 seats and all three configured formats, and explicit durable transfer, Pond draw and book transitions with duplicate and stale retries. Browser-local play and production activation remain unchanged. Preserve 20 successful baseline workflows; the unrelated EU9 capacity failure is not GF-7 acceptance evidence. Final acceptance and archive references will be recorded on the PR without triggering archival CI.
