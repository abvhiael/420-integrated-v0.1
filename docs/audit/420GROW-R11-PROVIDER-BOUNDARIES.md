# GROW-R11 — 420AI, 420Compute and private media

Local implementation candidate; qualification pending. Overall release NO_GO.

## Authority and capability disposition

The actual canonical 420AI worker (`services/420ai-provider`) requires a canonical approved request, encrypted input commitment, canonical Compute job assignment, receipt key and settled-result commitment. Grow does not possess or provision that authority; it cannot safely substitute a general inference URL or fake receipt. No authenticated Grow-specific Media/Storage ingestion, private-object authorization, image metadata sanitizer or retention/deletion lifecycle is provisioned. Photographic processing therefore remains disabled, not partially enabled. There is no raw photo upload, provider callback, private object URL, autonomous actuator, Wallet operation or Compute submission route in Grow. Deployment rejects any non-deferred external mode; the authenticated session reports explicit DEFERRED_FAIL_CLOSED for AI, Compute, private media and Storage. The client rejects any purported enabled capability. Local queued references are not provider jobs. No outbound provider or storage traffic is claimed.

## Implemented boundaries

- One configured advisory adapter must authenticate before a private projection is read; a result-only verifier cannot dispatch data. The same adapter must verify the precise nonce/digest-bound request and response and canonical proof. The result is admitted only for the original scope, requester, source, affirmative consent and fresh job. Provider/receipt errors fail closed. The nonce/digest contract is an internal adapter boundary, not a substitute for the canonical signed/encrypted provider protocol; no production adapter is installed.
- Consent and request remain local, scoped and auditable. Result persistence locks consent before the job, rejects withdrawn or stale results and atomically completes exactly one job. Review must follow result creation, carry a human actor/reason and be advisory only.
- Private advice views distinguish local queued reference, recorded historical provider/model (not live attestation), job ID, human review and current deployment capability. No operational mutation is authorized.
- Existing migration bytes, runtime privileges, private tenant isolation and canonical services remain unchanged. Runtime role may read historical results and create scoped human reviews, but cannot write provider results, consent or jobs directly.
- No metadata sanitization or remote retention is asserted: raw photographic processing is explicitly disabled. Future activation must independently verify authorized Media and Storage ingress, re-encoding/EXIF and location stripping, content/type limits, private access, retention/deletion, canonical 420AI/Compute provider identity, scoped approval and encrypted request/result receipt verification. No automatic enable switch or mock fallback exists. No queued request may be transmitted merely because live credentials are later configured; fresh scoped consent and canonical approval required.

## Qualification scope

Only assistance, affected private HTTP/auth/action/projection/startup, real PostgreSQL runtime permissions and consent/result/review, browser contract and Chromium notice; local fixtures are not live providers. No unrelated service or private domain suites.
