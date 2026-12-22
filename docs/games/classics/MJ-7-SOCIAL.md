# MJ-7 — Rooms, chat, history and rematches

**OPEN — implementation and qualification in progress.**

Reuse the existing four-seat public/private room, mutual-friend invite, block, rate-limit and room chat authority. Ready means all four seats are admitted humans or configured bots, as frozen in MJ-6; no client can add or replace active seats. A disconnected human may resume the original seat; only claim deadlines expire. Explicit abandonment requires every original human's consent, preserves the canonical engine and append-only settlement records, ends scheduled work without assigning a winner, and permits a new consent-based rematch. No automated seat takeover. Rematches use one private lobby per terminal source match, preserve the original roster and difficulty, require new human consent, and start a fresh secure match. Declining cancels the rematch lobby rather than allowing substitution. Statistics count terminal completed matches only for wins/losses/draws; tied top scores are draws; abandoned matches are tracked separately. Special-hand counts derive from canonical matched limits, including Green Goddess. No replay of concealed holdings is exposed.

Production activation remains gated. Optional achievement integration not claimed. Final qualification and archival pending.
