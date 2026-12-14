# Dependency-aware BnB Runtime Slice qualification

The existing required runtime job remains the qualification entry point. It classifies the exact PR base/head comparison; it does not infer scope from the PR title.

* Reviewed communication-client changes: actual R15 tests, shared authorization and security tests, PostgreSQL baseline, browser syntax/accessibility and existing guest/host browser journeys.
* Reviewed transport changes: the above plus message privacy, delivery, notification and retention tests.
* Reviewed notification delivery changes: the above plus durable outbox and consumer tests.
* Unknown paths, deleted files, workflow/classifier changes, shared-file changes outside the reviewed communication region, unavailable comparisons, advanced base and manual dispatch: full Runtime Slice.

Shared API and HTML changes are only scoped if the bytes outside their exact reviewed regions are identical. The classifier tests run in either mode. The existing security gate and browser smoke are not removed. Migrations, production configuration, deployment, storage and shared infrastructure retain full qualification until separately classified and reviewed.

Focused qualification does not constitute a full release certificate; full runtime qualification remains required for integrated release acceptance. Scope artifacts record exact head/base, selected groups and changed paths; they are decisions, not passing tests. Retain prior unaffected evidence and archive new receipts under the repository-wide qualification policy.

The CI change itself must receive full qualification once. Existing PR runs are not cancelled by this separate change. Future PRs can inherit the reduced workflow only once the classifier and workflow have merged into their base.
