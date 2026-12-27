# TB-01 — Tarabish artwork foundation

Status: implementation candidate; repository CI and full shared publication qualification pending. No gameplay activation.

Source baseline: 34965d3b184cc9141a09523bec82f36c2ea67b1d. The approved Celtic logo and Cape Breton tavern wallpaper are unchanged. The 94 source PNGs total 9,837,229 bytes. The authoritative manifest pins their Git blob identities, dimensions, sizes and SHA-256 values. Eleven one-byte directory markers are not artwork.

Publication uses the existing build and static qualification pipeline. Ninety PNGs are eligible for publication; four sample panels remain reference-only and are never used to render scores, trump, trick count or chat. The runtime manifest records source and published checksums. All 36 card faces and the normalized tartan back use a 158 × 209 transparent PNG canvas. The seven face repairs correct all four missing Nine pips, malformed Spade glyphs and the Ace of Hearts corner index while preserving the original source masters.

The approved catalogue logo is registered, with the existing planned/non-playable state unchanged. The independent Tarabish asset/module budgets do not expand prior game allowances. No gameplay engine or backend changes are in scope.

Local isolated publication and readback succeeded against the original uploaded assets (94 source PNGs, 90 runtime PNGs). Full repository build and catalogue regression require the exact candidate checkout. The local Sharp version was 0.34.1; the repository's pinned Sharp version is 0.35.6, so local output byte counts are diagnostic only. Do not treat this candidate as qualified or closed until the repository checks pass.
