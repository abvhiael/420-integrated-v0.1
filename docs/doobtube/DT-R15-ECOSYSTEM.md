# DT-R15 — Ecosystem interoperability and V1 product scope

Adopted scope remains the frozen DOOBTUBE-1/2 product and authority model. No new application identity, payment, media ownership or Storage ledger.

| Boundary | Classification | Implementation / rule |
| --- | --- | --- |
| DoobTube copy/open | Adopted | Canonical root watch route on approved DoobTube origin; revalidate current exact publication. PUBLIC and UNLISTED direct links only; PRIVATE/withdrawn denied. |
| SmokeSignals | Adopted optional public reference consumer | Existing community source uses current Media /v1/ecosystem-shares; exact public publication reference and canonical route only. No video bytes, storage locator, ownership, user identity or contribution/reward authority transferred. Legacy READY assets without a qualified DoobTube watch route are not advertised as playable. Unlisted never appears in public preview. |
| BongGoggles | Existing catalogue/navigation and common 420ID presentation; no direct import adopted | Link-only navigation; no video upload, achievement import or social ownership duplication. |
| ShutterBud | Link-only interoperability; no direct video import adopted | SB-17 photography grants and reward mechanisms are application-specific, not video sharing grants. No photo-source consent, payout or impression may be inferred from a DoobTube link. |
| Wallet and 420ID | Adopted existing account-only optional panel | Canonical client is byte-identical to services/420id/app-gateway/client.mjs at baseline; account presentation is separate from verified Wallet capability. No new sign-in authority or forced profile. |
| Search | Adopted | Existing current Media visibility filter, no private/unlisted or deleted projection. |
| Notifications | Adopted in-app pull only | Existing owner consent and current Media reads; bind notice to selected wallet/creator/subscription revision and canonical asset/version; no arbitrary destination URLs, external mail/push or promotional consent. |
| 420Messenger | Direct integration not adopted | User may manually copy eligible reference into a separate conversation. No conversation creation, auto-send, recipient lookup, private attachment or encryption service adopted. Future native sharing needs separate explicit adoption and participant/consent/encryption/visibility qualification. |
| Attention/Cannaseur | Not adopted | No proof collection, impression reporting, rewarded viewing, campaign admission, creator rewards or sponsor funding. Existing opt-in, shared canonical proof and funding controls in other apps do not grant DoobTube admission. |
| Ads/sponsorship/creator monetization | Deferred, explicit scope amendment needed | No advertising, sponsored ranking, tips, paid subscription, pay-per-view, token gating, creator payouts or custody. Media's Pay/Compute remains transitive. |
| Comments/reactions/playlists | Comments/reactions deferred by product freeze; playlists not adopted | No new comment, reaction, public/private playlist or social graph authority. Manual link sharing and creator subscriptions remain available. |
| Other possible additions | Not adopted unless separately scoped | Personalized recommendations, native cross-app publishing, analytics telemetry and commercial links are not enabled by this milestone. |

Policy references: docs/DOOBTUBE-PRODUCT-SCOPE.md (DT-ACCOUNT, DT-SOCIAL and DT-MONEY); docs/DOOBTUBE-DEPENDENCIES-TRUST.md; docs/smoke-signals/SS-13-COMMUNITIES.md; docs/shutterbud/SB-17-ECOSYSTEM.md; docs/shutterbud/SB-09-ECONOMICS.md; services/420id/app-gateway/catalogue.json. Prior DT-R04 and DT-R12/13/14 evidence remains applicable to unchanged account, owner notification and visibility boundaries. No deployment, live origin, marketing authorization, financial authority or transfer of Storage ownership is asserted.
