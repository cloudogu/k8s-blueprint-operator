# k8s-blueprint-operator Changelog
All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]
### Added
- [#166] Install, upgrade and remove V3 dogus via blueprint, configured by `values` and `mappedValues`
  - requires `k8s-blueprint-operator-crd` >= 3.3.0

### Changed
- [#164] Support coexistence with V3 dogus
  - requires `k8s-dogu-operator-crd` >= 3.0.0
- [#164] Events are published via the `events.k8s.io/v1` API
- [#168] Keep `mainLogLevel` of installed V3 dogus while the debug mode is active
- [#168] Treat the debug mode phase `Failed` as active, for V2 and V3 dogus

## [v3.4.1] - 2026-12-04
### Changed
- [#161] Update makefiles to v11.2.0, golangci-lint to v2.15.0 and ces-build-lib to 6.1.0
- [#161] Migrate mockery configuration to mockery v3 and regenerate mocks

### Security
- [#161] Update to Go 1.27.4 and golang.org/x/net to v0.62.0

## [v3.4.0] - 2026-09-03
### Changed
- [#159] Component version constraint to support component `k8s-dogu-operator-crd` v3

## [v3.3.1] - 2026-08-27
### Added
- [#157] add blueprint format docs from k8s-blueprint-lib

## [v3.3.0] - 2026-04-09
### Added
- [#154] Ignore missing CAS dependency if `manager.env.authRegistrationEnabled` is set to `true` in the Helm values.
- [#154] Ignore missing Postfix dependency if `manager.env.disablePostfixDependencyCheck` is set to `true` in the Helm values.

## [v3.2.0] - 2026-03-25
### Removed
- [#152] remove outdated ingress-nginx related code
  - additionalIngressAnnotations are no longer supported
## [v3.1.1] - 2026-02-17
### Security
- [#150] Fix Golang stdlib CVE-2025-68121

## [v3.1.0] - 2026-01-05
### Added
- [#148] Support specifying a storage class for dogu volumes

## [v3.0.2] - 2025-11-13
### Fixed
- [#146] Fix setting config if config is not set with reference.

## [v3.0.1] - 2025-11-12

### Fixed
- [#144] Fix error when checking if a restore is in progress, but the Restore CRD is not installed.

## [v3.0.0] - 2025-10-30

*Breaking Change ahead!*

> This version requires the component `k8s-ces-gateway` to be installed.

### Added
- [#121] Added use case to check if dogus actually use the desired version and config before completing the blueprint
- [#135] Support for the blueprint mask custom resource.
- [#129] Reconciliation of the blueprint on changes of dogu-crs, ces-configMaps and ces-secrets
- [#131] Ignore loglevel changes while debug-mode is active
- [#131] Do not reconcile blueprint if a restore is in progress
- [#136] Support non-sensitive config references with config maps and secrets

### Changed
- [#119] *breaking* sensitive dogu config can now only be referenced with secrets
    - it was not safe to have these values in clear text in the blueprint
- [#119] we now support blueprint v2 CRs
- [#121] all health checks are now non-blocking
- [#121] there are in general no steps anymore, which will block the reconciliation loop beyond some HTTP-Requests
- [#121] *breaking* blueprints will now be executed as a continuous process
    - the operator will now detect changes and will enforce the content of the blueprint
- [#121] *breaking* the current state will now be reflected via conditions instead of the `statusPhase` field
- [#121] *breaking* events were reworked, some events are now more general, some events got removed completely
    - Note, that events are for humans. You should not compute them for automation as they have no consistency guarantees.
- [#121] Upgrade to Golang v1.25.1
- [#121] Upgrade Makefiles to v10.4.0
- [#121] *breaking* merge proxy config dogu action into one to simplify the status
- [#133] updated and added docs for the operator
- [#136] Prevent sensitive configs in global config

### Removed
- [#119] *breaking* no support for v1 blueprint CRs anymore
    - make sure to persist your blueprints before upgrading
    - you need to transform your blueprints to the new v2 format yourself
- [#121] remove maintenance mode
  - remove dependency to k8s-service-discovery (maintenance-mode was the reason for this dependency)
- [#121] *breaking* dogus will not be restarted by the blueprint operator anymore
    - this is now the responsibility of the dogu operator
- [#121] *breaking* remove the ability to apply components (including self upgrade)
  - Ecosystem-Core-Chart has now the resonsibility of components
- [#121] *breaking* remove watching the health state of components in the ecosystem

### Fixed
- [#141] fix nilpointer with missing blueprint mask

## [v2.8.0] - 2025-09-15
### Changed
- [#125] ignore nginx dependencies

### Removed
- [#125] component-dependency for component-oprator-crd
  - it is replaced by a helm capabilities-check for the component CRD

## [v2.7.0] - 2025-07-17
### Fixed
- [#117] configuring operator log-level

### Added
- [#117] add metadata mapping for logLevel

## [v2.6.0] - 2025-06-05

### Added
- [#113] blueprints now support additionalMounts for configMaps and secrets in dogus
- [#113] additionalMounts now get validated with explanations for possible problems

### Changed
- [#114] Dependency: minimum version of `k8s-dogu-operator-crd` is now 2.8.0
  - because we now set the new `minDataVolumeSize` field instead of `dataVolumeSize`
- [#113] Dependency: minimum version of `k8s-Blueprint-operator-crd` is now 1.3.0
- because we now need the additional mounts fields for dogus
- [#113] update to go 1.24.3
- [#113] extract Blueprint-CRD into bluerpint-lib
- [#113] extract Blueprint-k8s rest client into blueprint-lib
- [#113] update k8s.io/client-go to v0.33.0
- [#113] Moved blueprint format docs to [crd repository](https://github.com/cloudogu/k8s-blueprint-lib)

## [v2.5.0] - 2025-04-22
### Changed
- [#110] Set resource requests and limits to sensible defaults

## [v2.4.1] - 2025-04-17
### Changed
- [#109] Use retry for upfront health checks
   - blueprints will now not fail immediately if a dogu or component is not yet healthy, no workaround needed anymore

## [v2.4.0] - 2025-03-31
### Added
- [#107] Add additional print columns and aliases to CRDs

## [v2.3.1] - 2025-02-26
### Changed
- [#103] Extract blueprint structs and associated functionality and move it into blueprint-lib 
  - only that code was extracted that handles JSON parsing and superficial conversion in order to enable other modules to parse different blueprint versions.

### Fixed
- Fix autogeneration boilerplate text to match with the current make target `generate-deepcopy`

### Security
- Fix CVE-2024-45338 from golang.org/x/net

## [v2.3.0] - 2025-01-27
### Added
- [#105] Proxy support for the dogu registry. The proxy will be used from the secret `ces-proxy` which will be created by the setup.

## [v2.2.2] - 2024-12-19
### Fixed
- [#101] Fix CVE-2024-45337

## [v2.2.1] - 2024-12-18
### Fixed
- [#99] Service account creation fails because of dogu restarts
  - before restarting, we now wait for all dogus to get healthy

## [v2.2.0] - 2024-12-05
### Added
- [#97] Add a `deny-all` network-policy, to block all incoming traffic

### Removed
- [#97] Remove RBAC-Proxy along with k8s-metrics-service, because metrics are currently no used and all incoming traffic is blocked by the network-policy
- [#97] Remove unused WebHookServer

## [v2.1.1] - 2024-11-28
### Fixed
- [#95] Fix a bug of the dogu config state diff where multiple dogus replaced the whole diff.

## [v2.1.0] - 2024-11-22
### Changed
- [#87] Use ces-commons-lib for common errors and common types
- [#87] Use remote-dogu-descriptor-lib
- [#87] Use retry-lib
- [#93] deactivate operator leader election

### Security
- [#93] Remove RBAC permissions that seem unnecessary for the execution of the operator
  - this is an operational security measure

## [v2.0.1] - 2024-11-06
### Fixed
- [#81] Forbid component downgrades because the component operator can't handle this operation.
- [#81] Remove dogu configuration from removed dogus via the blueprint mask.
- [#81] Refactor DoguConfigDiff and remove code duplication for sensitive dogu config

## [v2.0.0] - 2024-10-29
### Changed
- Update module to v2
- [#85] Make imagePullSecrets configurable via helm values and use `ces-container-registries` as default.
- [#81] migrate etcd access to ecosystem config to k8s-config
- [#81] create configmaps and secrets for dogu config if the dogu is not yet installed
- [#81] give operator permissions to see configmaps and secrets
- [#81] use maintenance mode implementation from k8s-registry-lib
- [#81] use dogu v2 implementation
- [#81] small refactorings on configDiff implementation
- [#81] update various dependencies
- [#81] use go 1.23

### Fixed
- [#81] fix go-linter to support go 1.23
- [#81] fix superfluous response headers in tests

### Removed
- [#81] remove encryption for sensitive dogu config
- [#81] remove etcd from default list of required components

## [v1.1.0] - 2024-09-18
### Changed
- [#79] Relicense to AGPL-3.0-only

## [v1.0.0] - 2024-03-22
### Added
- [#59] Restart dogus if needed by config changes.

## [v0.2.1] - 2024-03-20
### Fixed
- [#74] Fix ldap-mapper dependency check by ignoring registrator Dogu.

## [v0.2.0] - 2024-03-20
### Added
- [#71] Add optional volume mount for self-signed certificate for the dogu registry.

## [v0.1.0] - 2024-03-20
### Added
General:
- [#1] Initially set up operator and Blueprint CRD
- [#4] Set up domain model
- [#4] Add static validation of blueprint specs
- [#4] Add dynamic validation of blueprints via dogu specification
- [#4] Process Blueprint CRs in cluster
- [#4] Calculate effective blueprint
- [#7] Create diff between effective blueprint and cluster state
- [#12] implement maintenance mode
- [#15] Check if required components are installed
- [#15] Check component health
- [#17] add health checks before and after applying the blueprint
- [#22] Add `dryRun` option. If `dryRun` is active the blueprint procedure stops before applying resources to the cluster and remains in the actual state. One can set the option to false and continue at this state.
- [#66] Write Event to Blueprint CR if parsing the Blueprint or Blueprint Mask fails

Dogu-specific:
- [#4] introduce flag `allowDoguNamespaceSwitch` for dogu namespace switch
- [#9] Check dogu health
- [#11] apply new dogu states based on blueprint
- [#20] Add exception for `nginx` dogu dependency validation. Map this dependency to `nginx-ingress` and `nginx-static`.
- [#30] Implement dogu namespace switch.
- [#55] Add dogu specific config for the volume size and the reverse proxy.

Component-specific:
- [#19] Create component differences between effective blueprint and cluster state
- [#14] Apply new component states based on blueprint.
- [#61] Add process for safe self upgrades of the blueprint operator
- [#62] Add component specific property map to configure attributes like deployNamespace or helm values in k8s.

Config-specific:
- [#42] Implement config repositories
- [#48] Save config diff in cluster
- [#39] Encrypt sensitive data
- [#36] Set registry configuration for dogu and global config.
- [#38] Censor all sensitive configuration data after applying the blueprint
- [#45] Set registry configuration for encrypted values.

### Fixed
- [68] Make dogu config or sensitiveConfig not required if one of them is specified.

