# CK-2.2 canonical Checkers engine

English draughts, 8×8 row-major squares 0–63, playable when (row+column) is odd. Seat 0 Black starts in rows 0–2; seat 1 Red in rows 5–7. Empty string denotes vacancy; b/r men, B/R kings. Men advance/capture forward; kings move or jump one diagonal step or one opposing piece in either direction. Captures compulsory; no longest-path constraint. Jump continuation locks the same piece. Each jump removes exactly one opponent piece. Reaching the king row ends the turn immediately. No flying kings.

The canonical board determines remaining material; captured counts refer to losses by color, calculated as 12 minus remaining. Promotion does not change material. Capture enumeration returns all maximal paths in deterministic square/direction order, with ordered landing squares, removed squares and promotion status. Paths during continuation start at the locked piece. Budget exhaustion returns an error, never a partial list.

## Final automatic draw policy

- Third occurrence of the same board and side to move, at completed turn boundaries.
- 80 consecutive completed half-turns (40 moves per side) with neither capture nor uncrowned-piece movement. Either event resets the counter and repetition window. A jump chain counts as one completed turn; intermediate positions are not repetition candidates.
- Victory by elimination or immobilization takes precedence, then repetition, then no-progress.
- Agreement requires a final-step offer and explicit acceptance by the opponent. Moving declines the offer.
- Either authenticated participant can resign at any active point; only resignation bypasses turn ownership. The opponent wins. Terminal actions are rejected.

## State and history

The existing ten-field public projection remains compatible. The private rules manifest changes to english-draughts@1.1.0; shared adapter hashes bind the specification. No production sessions were activated under the earlier manifest. Each accepted action, including individual jumps and resignation, is canonicalized and journaled with seat, sequence and before/after state hashes. Replay starts from sealed genesis and verifies every transition. The repetition window is not the full journal. Production activation remains disabled; this stage does not implement player interface or AI.

