# A12 authorization qualification matrix
The dedicated real CapabilityRegistry suite composes Resource, Store and collateral interactions and checks state after each handler action. Existing qualified assertions remain in their original owners:
- Default denial, principal/component/action/scope, provider/node/service isolation: ResourceIdentifierDomains420, ResourceGenesis420, new A12.
- Offer/session/receipt integrity: ResourceGenesis420, new A12.
- Grant lifecycle, economic bounds, atomic consumption: CapabilityRegistry420, ResourceGenesis420, new A12.
- Smart account ownership, session keys, recovery and epoch: ResourceSmartAccountOwnership420, ResourceSessionPermissions420, ResourceAccountLifecycle420.
- Governance, emergency controls: ResourceGovernanceAdministration420, ResourceGovernanceNegative420, ResourceEmergencyBehaviour420, new A12.
- Dependency integrity: ResourceDeploymentBinding420, new A12.
- Custody/accounting: ResourceCollateralInvariant420, ResourceProviderCollateral420, ResourceCollateralPolicy420, new A12.
The new workflow runs both existing CI and hardening profiles (2048 x 256 and 4096 x 384), fail-on-revert retained. Legacy storage boolean mocks are not used for the new suite; their existing tests do not invoke the extended session grant interface.
