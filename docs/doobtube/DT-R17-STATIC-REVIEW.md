# DT-R17 static analysis disposition (final repository review)

The scoped analysis in run 52820092334 examined source b5ca488c24ef54147a6ae9839fb4de1f43f0af9a. Retain its original scanner findings: the review does not suppress them. The Python advisory and redacted secret scans passed; the Go standard-library advisory review identified the need for a patched toolchain. Go vet did not finish because the sparse test-package closure omitted indexer/store.

- Backup export/restore SQL identifier construction: identifiers originate exclusively from checked-in TABLES/COLUMNS schema constants; the snapshot is checked against the exact table and column sets and row data is bound as parameters. No request-supplied identifier is interpolated. Retain restore and migration tests.
- Persistence job SQL construction: query variations depend only on the database dialect and a bounded count of placeholders; all job identifiers, kinds and times are bound as parameters. Retain SQLite and PostgreSQL claim/fence tests. These Bandit observations are reviewed, not erased.
- Discovery signature verification: fixed OpenSSL argument sequence, no shell, bounded temporary files, trusted key digest, and timeout. Harden executable selection to the absolute OS path; qualify discovery again. Deployment must contain the trusted executable at that location.
- SBOM generation: remove the child-process call and read the recorded Go version from the qualification environment instead.
- Secret-reference literals in the server/service code are configuration labels, not secret material. No production credential is embedded in those literals.
- Require Go 1.26.12 or newer compatible patched toolchain for the app-owned Go release edge, subject to a fresh advisory check. A source-only scan does not establish the toolchain of a deployed image.

Final reconciliation: scoped Go vet and patched advisory checks subsequently completed (runs 52821899784 and 52822438069); patched Go 1.26.12 reported zero reachable advisories. Python static observations remain retained and dispositioned above; Python dependency, redacted secret and JavaScript checks passed. Final gateway-only Go vet passed run 52827298016; no external dependencies changed. No live isolation, deployed image or full-repository security certification is claimed.
