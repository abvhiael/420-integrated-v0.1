# SP-1 — Spades artwork integrity and publication

Status: implementation candidate; exact-checkout qualification pending.

Source inventory: 248e57b9ea1382a3572442dfc87c3d61b9fcf20c. All 166 PNGs: 52 faces, one back, logo, wallpaper, 111 UI assets. No gameplay or catalogue activation is authorized.

Manifest pins each filename, Git blob and size and the SHA-256 digest of the sorted per-file checksum list. The validators derive the individual checksums. Cards are 250 × 350; only the wallpaper is opaque. Only the burgundy table mat is admitted. Source placeholders a and ui/a are excluded.

Local visual review: all four suits represented A through K; 12 visually distinguishable cannabis-themed courts (single-ended illustrations, not exact mirrored Bicycle reproductions). Blank player panel contains no names, bid or trick values. The 36 numerical cards passed local connected-component pip count. Static Pass artwork is not authorization to pass a bid. Exact checkout verification must bind the reviewed local artwork to repository bytes.

Independent limits: 16 MiB compressed, 48 MiB decoded RGBA; exact totals 13,064,852 and 36,641,176 bytes. Manifest ≤48 KiB; runtime references ≤2 KiB. Existing budgets unchanged.

Qualification: npm run build; node scripts/qualify-web.mjs; node scripts/qualify-spades-art.mjs; sha256sum -c qualification/sp1/SHA256SUMS from repository root. Permanent evidence readback and formal acceptance remain pending.
