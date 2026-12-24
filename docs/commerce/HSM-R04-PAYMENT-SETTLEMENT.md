# HSM-R04 — Payment and Market settlement

**Closure:** Effective on verified authorized merge. Exact qualified implementation `c632e6600926064561e7894909ed6806c52c5e15`.

## Authority and payment lifecycle

Canonical Pay order creation pins adapter identity and code hash, reserves the derived invoice ID and binds exact merchant, buyer, settlement asset and amount. Guarded invoices require atomic checkout; legacy registration/settlement cannot substitute. Cancellation tombstones the invoice before releasing stock, including cancellation before publication. Paid or in-flight payout cannot be cancelled. Permissionless Market reconciliation derives the canonical payment ID from the finalized checkout index and requires no second transfer. Refund delivery is verified against Pay accounting, and refund or dispute state cannot consume or release stock through the wrong path. The browser uses one native checkout transaction and reports broadcast as non-final. Existing generic Pay paths remain available.

## Qualification and static review

87 direct Solidity tests (12 units, 59-file dependency closure), two ABI tests (49 signatures), 51 Commerce backend tests, 29 browser/Wallet tests, three callback tests and eight consumer/recovery tests passed (180 total). Five separate 100,000-input hardening fuzz campaigns passed. Original Commerce run had two missing compiled artifact failures; its 49 passing tests were retained and only the two failed checks and outstanding browser/build checks were run. Initial hardening run had 13 high Slither diagnostics; the raw report remains intact. Exact per-function/detector review and targeted callback tests passed, zero unreviewed high diagnostics; this is not a claim of zero raw high findings or blanket analyzer suppression. Redacted secret scanning and locked dependency auditing passed.

## Shared V4 local deployment

Exact Pay source closure and resident source blobs reconciled without replacing historical V3 authority evidence or signing V4. All 14 residents independently materialized twice; matching manifests and runtime commitments, two local EVM rehearsals, eight token templates per rehearsal, and checksum verification passed. The native quote source and Market adapter require appropriate approved Registry and governance bindings for live operation. No live deployment, real funds movement, existing deployed state migration, or Genesis release activation is asserted.

## Permanent evidence and CI

Seven original ZIP files, including both failed workflow jobs, are archived with complete job logs, run/job/artifact metadata, member hashes and repository-wide archive checksum manifest under `qualification/hsm-r04/`. The Dice dependency gate passed and its implementation job was skipped. Only affected Pay/Market/Commerce security and V4 qualification is reused at exact source identity; ordinary workflow qualification remains required for unrelated changes. HSM-R05 retains its distinct refund/cancellation scope.

## Supplemental PR closeout

Pay SDK 18/18, Swap deployment binding 1/1, affected LIFTd Pay/Wallet consumer 10/10 and CI-policy unit tests 6/6 passed. Exact Explorer scope normalization preserved the entire retained job and post-merge trigger; CI policy inventory passed. Original redundant native checkout and invoice-builder PR runs and unrelated Backgammon run were cancelled. Broad LIFTd run had two failures in unchanged eligibility and missing Registry artifacts; not claimed as passing and not part of HSM-R04. Supplemental raw logs, run/job metadata and verified ZIPs are retained in `qualification/hsm-r04/pr-closeout/`. Core 180 test count is unchanged.
