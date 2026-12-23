# COMP-R06 — API, SDK and receipt hardening

Repository implementation, subject to scoped qualification. Operational evaluation requires the independent recovery gate, including when the entire gate configuration is absent. Protected interfaces require independently authorized service identity with exact tenant, audience, route and request binding, and a final authority recheck. The runtime broker uses its mutually authenticated TLS authorize-service exchange. Generic assessment returns execution_authorized=false; informational guidance is not a signed execution receipt.

Exact JSON decoding rejects duplicate members, case aliases, unknown members, trailing data and null scalar values. Managed authority replies require complete nonoptional schemas. Bounded SDK requests/responses use an explicitly approved HTTPS origin and scoped per-request credential provider; static SDK Token is rejected. Redirects, proxies and ambient cookies are not authority.

RM06 action receipt v1 retains action-specific fields. RM08 regional approval v2 adds environment, audience, domain, jurisdiction, publication scope, sequence, revocation epoch, dependency, policy, review, facts and exact request bindings. Both routes check current authority before and after signing and cap expiry by authority limits. Regional approval is not commercial execution authorization. Legacy regional v1 is not accepted by the updated consumer.

Migration 10 adds insert-only, RLS-protected hashed challenge reservations shared across the two receipt routes and runtime instances. Existing migration digests remain unchanged. Rebind runtime privileges after migration. Shared capacity limits fail closed. Challenge retention capacity, safe restoration of replay history after disaster recovery, and operational issuer provisioning are not certified here; COMP-R11 and C09 remain open.

DOOBr configuration versions doobr-compliance-configuration/v2 and doobr-public-discovery-configuration/v3 require approved_origin and the latter requires explicit publication scope, environment, domain, jurisdiction and minimum sequence/epoch. Credential files must be absolute, regular, private, service-owner-readable and not symlinks; reread per request with no token cache. Both consumers reject unapproved destination and redirects and enforce exact signed authority. Public projection still omits private identity and does not imply legal permission.

No deployment or live legal approval is claimed by repository qualification. Production authority, credentials and external C09/C10 gates remain separate.
