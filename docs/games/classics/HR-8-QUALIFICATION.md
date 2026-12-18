# HR-8 — Security and adversarial qualification

Status: CLOSED (restricted repository acceptance; public release remains gated).

- PR #1722; qualified head `458308eda25ad594697473c37ff296677d7b1511`; merge commit `9e70053a9bbd76f14bdc114987f9732e4b630668`.
- HR-8 adversarial security run 50338078867, job 155283042157: PASS. Seven dedicated tests: adversarial rules, bot isolation/budget, snapshot tampering, release gate, server session invalidation, PostgreSQL concurrency, four independently authenticated Chromium seats.
- Original multiplayer regression 50332878406 failed with bot decision deadline; PostgreSQL acceptance passed. Correction f72d0de9d3c10ee6c80aa8224bedaa6575ffa43c separates authority preparation from remaining policy budget, retains 50/125/300 ms policy ceilings and 1000/10000/100000 compute limits, rejects expired-on-entry deadlines and cancellation, retains deterministic paired decisions and legal membership, and rechecks the database turn deadline before applying. Workflow YAML corrected in final head.
- HR-8 focused bot correction run 50338079389, job 155283043099: PASS. TestHR8HeartsBotDeadline (4.31 s), TestHR8HeartsBotCanonicalPolicyParity (2.63 s), TestHR8BotIsolationAndBudget (0.20 s), TestHR6AuthenticatedBrowser (708.62 s).
- HR-7 lifecycle regression run 50338078859, job 155283041920: PASS. Cosmetic GF-7 display-name prefix retained; Hearts-specific acceptance.
- HR-6 backend regression run 50338079173, job 155283042441: PASS.
- HR-6 authenticated multiplayer regression run 50338078850, job 155283041437: PASS. TestHR6AuthenticatedBrowser (558.70 s), TestHR6PostgreSQLMultiplayer (0.70 s). Both complete Chromium matches used four seats, two humans and two bots.
- Original final-head artifacts 17246127459, 17246912411, 17245931532, 17246605655 and 17246601742 retained in [permanent qualification archive](https://chatgpt.com/library/d/6b256a221d0881918c010e178ed23784). Actual independent Library readback: all five byte-for-byte comparisons, GitHub ZIP SHA-256 digests, ZIP CRC checks, exact head.txt identities and all 21 internal manifest entries passed. Complete final-head job logs and artifact metadata retained alongside this record.
- Previous successful qualification results remain preserved. 34 unrelated workflows excluded from closure evaluation. No additional tests requested for closure. Public release remains gated; this is repository acceptance, not live production acceptance.
