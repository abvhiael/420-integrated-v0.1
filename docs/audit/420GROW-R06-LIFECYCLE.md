# GROW-R06 — Plant lifecycle, genetics and cultivation records

Local functional qualification passed; exact integration pending; overall release remains NO_GO.

- Plant registration begins in SEED or CLONE; lifecycle transitions retain the approved state graph and optimistic revision.
- Tenant-wide authorized plant writers may register reported cultivar metadata. Catalog metadata is shared within the tenant; scoped plant records, lineage endpoints and history remain facility/zone restricted. Genetics registration is not independent genetic verification.
- Clone registration atomically creates the child and parent edge, inherits the parent's cultivar, and records the authenticated actor and UTC time. Explicit lineage links require both endpoints visible, appropriate initial child state, matching cultivar for clone parent and no cycle; new clone records have at most one clone parent.
- Migration 0017 preserves earlier records and explicitly labels missing historical actor/timestamp provenance instead of fabricating values. New transition history and lineage records are immutable. Runtime direct plant/event writes are replaced by an attested constrained function rechecking current membership under the R05 tenant lock.
- The private workspace exposes plant identity, current revision, cultivar registry, both lineage endpoints, transition history, observed cultivation records and bounded filter queries. Nutrient/irrigation/environment entries retain approved metric and unit validation, actor and source, event occurrence and database recording timestamps, idempotency and notes.
- Occurrence accepts explicit RFC3339 offsets; UTC is displayed. Blank occurrence uses server time. Browser local datetime inputs convert to UTC. Five-minute future tolerance and two-year historical bound are preserved. No autonomous dosing, equipment actuation, or independently verified physical delivery is introduced.
- Default projections are bounded to 100 records; history queries are bounded to 500 records and a 366-day interval. Full pagination remains R09. No live deployment or physical qualification is claimed.

## Qualification evidence

Initial run 52018735663 passed 52 Go unit tests/subtests, nine migration assertions, real lifecycle and private dashboard regression. Corrective run 52019015584 passed the isolated gateway matrix, corrected browser contract, build and Chromium. Two formatting-only changes are independently checked against gofmt during integration. Permanent archives: `63164d1076452552132fdca0521d05cfb4d22b35` (24 entries) and `603aff8160bcde07eaa60ecb2f04843898851221` (23 entries). Initial failures and corrective evidence retained; no successful application suite rerun. Release remains NO_GO pending live R16 and subsequent acceptance.
