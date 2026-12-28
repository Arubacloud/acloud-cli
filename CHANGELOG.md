# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

This release will be acloud **2.0.0**: the network commands move to Network V2.

### Changed

- **BREAKING: network commands use Network V2.** `acloud network vpc`,
  `subnet`, `securitygroup`, `securityrule`, `elasticip` and `vpcpeering`
  now call the Network V2 API (`api-version=2.0`, sdk-go `FromNetworkV2()`).
  Command names are unchanged. To manage Network V1 resources, keep using
  acloud 1.x. Network V1 resources still appear in `list`/`get` but cannot be
  changed through V2. `vpntunnel`, `vpnroute` and `loadbalancer` are
  unchanged. Names of Network V2 resources cannot be changed after
  creation, except for security groups: `update --name` exists only on
  `securitygroup`. Flag and argument changes:
  - `vpc create` requires `--cidr`; new `--subnet-prefix-min/max/default` and
    `--billing-period`; `--region` is optional. `vpc update` only changes
    `--tags` (name and address space are immutable).
  - `subnet create <vpc-id>` requires `--cidr`; new `--gateway-mode`
    (`Auto`/`Explicit`/`None`), `--gateway-ip`, `--router-id`, `--dhcp-range`.
    `subnet update` can change the tags, router (`--router-id`,
    `--disconnect-router`), DNS servers and host routes; `--name` was removed.
  - `securitygroup` is project scoped: `create`, `get`, `update`, `delete`
    no longer take a VPC ID (`securitygroup get <securitygroup-id>`).
  - `securityrule` takes the security group only
    (`securityrule create <securitygroup-id>`); new `--ip-version`,
    `--remote-cidr`, `--remote-security-group-id`, `--icmp-type`,
    `--icmp-code`; `--port` accepts `443`, `8000-8080` or `*`. Rules are
    immutable: `securityrule update` was removed.
  - `elasticip create` requires `--vpc-id`, `--router-id` and
    `--internet-gateway-id` (the gateway the IP is allocated on) and accepts
    `--network-interface-id`. `elasticip update` adds `--network-interface-id`
    and `--disassociate` (without them the association is kept); `--name`
    was removed.
  - `vpcpeering` is project scoped: `create --vpc-id --peer-vpc-id`, and
    `get|update|delete <peering-id>`. `update` only changes `--tags`.
- **sdk-go** updated to a Network V2 capable revision.

### Added

- `acloud network router` (`create|get|update|delete|list`, under a VPC;
  `update` changes the tags).
- `acloud network internetgateway` (under a router; Platform or Dedicated
  external network; `update` changes the tags).
- `acloud network networkinterface` (project scoped; subnet, private IP,
  security groups, port security; `update` changes security groups, port
  security and tags).

### Removed

- **BREAKING:** `acloud network vpcpeeringroute`. Network V2 peerings have no
  routes to manage.

### Fixed

- **Docs**: removed `docs/website/docs/it/`, an old copy of six Italian
  example pages inside the English docs. The English build published it at
  the same URLs as the Italian site (`/it/examples/...`), so the page served
  depended on build order, and it was copied into every docs version. The
  Italian site, from `i18n/it/docusaurus-plugin-content-docs/`, is unchanged.

## [1.0.1] - 2026-12-14

### Security

- **Release binaries are built with Go 1.26.12.** `release.yml` pinned Go
  1.24.2 and `go.mod` had no `toolchain` line, so v1.0.0 was built with
  go1.25.0. `go.mod` now requires Go 1.26 with `toolchain go1.26.12`, and
  every workflow takes the Go version from `go.mod` (#256).
- **Dependencies updated**: `sdk-go` v1.0.4 → v1.3.0, `golang.org/x/net`
  v0.65.0, `golang.org/x/text` v0.45.0, `github.com/go-jose/go-jose/v4`
  v4.1.9. With sdk-go v1.3.0, `--debug` output no longer contains secrets
  (passwords, tokens, keys, cloud-init user data and credential headers are
  shown as `[REDACTED]`) and resource IDs are escaped in request paths (#256).
- **CI**: new `govulncheck` job; read-only default token permissions, with
  write access only where a job needs it; GitHub Actions pinned to commit
  SHAs; Dependabot for Go modules, GitHub Actions and the docs site;
  `workflow_dispatch` inputs and the apt signing key reach shell steps
  through environment variables (#256).
- **`container kaas connect`**: the kubeconfig file name is derived from the
  cluster name reduced to letters, digits, `.`, `_` and `-` (falling back to
  the cluster ID), so it always stays inside `~/.kube`. An existing
  `~/.kube/config` with different content is saved as
  `~/.kube/config.bak-<timestamp>` before being replaced, instead of being
  overwritten (#256).
- **Passwords**: `compute cloudserver set-password` and
  `database dbaas user create` / `update` ask for the password twice, with
  echo disabled, when `--password` is omitted in an interactive terminal, so
  it does not have to appear in the shell history or the process list.
  `--password` keeps working as before (#256).
- Configuration directories (config, context, completion cache, `~/.kube`
  when the CLI creates it) are created with mode `0700` (#256).

- **Docs site**: Docusaurus packages aligned on 3.10.2 and npm `overrides`
  for vulnerable transitive build dependencies; `npm audit` reports 0
  vulnerabilities (was 57 after #260). Building the docs requires
  Node.js 20.19 or later (#256).

### Changed

- A custom `baseUrl` or `tokenIssuerUrl` in the configuration must use
  `https`; plain `http` is accepted only for `localhost`, `127.0.0.1` and
  `::1` (sdk-go v1.3.0).
- Building from source requires Go 1.26 or later.

## [1.0.0] - 2026-06-22

This is the first stable, production-ready release of `acloud-cli`.
It ships on top of the GA `sdk-go v1.0.x` and marks the point at which
the public command-line interface, flag names, output formats, and shell
completion behaviour are considered stable. Future breaking changes will
trigger a new major version.

### Fixed

- **Shell completion — `create` commands for nested resources** — TAB
  completion on `create` subcommands that take parent resource IDs as
  positional arguments now correctly stops after the required parent IDs
  instead of incorrectly offering the resource's own IDs on the next TAB
  press (closes #250, PR #251).
  Affected commands and what is now completed:
  - `network subnet create <TAB>` → VPC IDs; second TAB → nothing (correct)
  - `network securitygroup create <TAB>` → VPC IDs; second TAB → nothing
  - `network securityrule create <TAB>` → VPC IDs; `… <vpc-id> <TAB>` → SG IDs; third TAB → nothing
  - `network vpcpeering create <TAB>` → VPC IDs; second TAB → nothing
  - `network vpcpeeringroute create <TAB>` → VPC IDs; `… <vpc-id> <TAB>` → peering IDs; third TAB → nothing
  - `database dbaas database create <TAB>` → DBaaS IDs; second TAB → nothing
  - `database dbaas user create <TAB>` → DBaaS IDs; second TAB → nothing

- **Shell completion — `vpnroute` first-argument slot** — `vpnroute get`,
  `update`, and `delete` now complete VPN tunnel IDs on the first TAB press.
  Previously `completeVPNRouteID` returned nothing when no argument was yet
  provided (closes #250, PR #251).

- **Shell completion — `vpnroute create` and `vpnroute list` missing** —
  both commands had no `ValidArgsFunction` at all. They now complete the VPN
  tunnel ID on the first TAB press (closes #250, PR #251).

- **`subnet create` missing `Args` constraint** — `subnetCreateCmd` was
  missing `cobra.ExactArgs(1)`, which allowed Cobra to call the completion
  function with extra arguments and produce incorrect suggestions
  (closes #250, PR #251).

- **Documentation — `securitygroup create` example used `--vpc-id` flag** —
  the vpc-id is a positional argument, not a named flag. All example pages
  (database, container registry — English and Italian) were updated to the
  correct syntax:
  `acloud network securitygroup create <vpc-id> --name … --region …`
  (closes #248, PR #249).

- **Documentation — `securityrule create` examples used wrong flag names** —
  examples showed non-existent flags (`--direction Inbound`, `--port-range-min`,
  `--port-range-max`, `--remote-ip-prefix`). Replaced with the correct flags:
  `--direction Ingress/Egress`, `--port`, `--target-kind`, `--target-value`,
  plus the required `--name` and `--region` (closes #248, PR #249).

- **Documentation — `securityrule update` examples showed non-updatable flags** —
  the resource reference page incorrectly listed `--port` and `--target-value`
  as valid update flags. Only `--name` and `--tags` can be updated; the
  invalid examples were removed and a clarifying note was added
  (closes #248, PR #249).

### Documentation

- Shell Auto-completion sections updated in English and Italian for all
  resources affected by the completion fixes: `subnet`, `securitygroup`,
  `securityrule`, `vpcpeering`, `vpcpeeringroute`, `vpnroute`,
  `dbaas.database`, `dbaas.user`. Each section now shows the `create` (and
  `list`) commands in the first-argument TAB examples.

## [0.5.3] - 2026-06-20

### Fixed

- **Shell completion — database sub-resources** — TAB completion now works
  correctly at every positional argument slot for the `dbaas` family (closes #245):
  - `dbaas database list/create <TAB>` → DBaaS IDs; slot 2 → database names.
    `completeDBaaSDatabaseID` now delegates to `completeDBaaSID` when no parent
    argument is present instead of returning nil.
  - `dbaas user list/create <TAB>` → DBaaS IDs; slot 2 → usernames.
    `completeDBaaSUserID` received the same parent-slot delegation fix.
  - `dbaas grant list/create/get/delete <TAB>` → DBaaS IDs; slot 2 → database
    names; slot 3 → grant IDs. `completeGrantID` previously returned nil for
    `args[0]` and `args[1]`; it now routes through
    `completeDBaaSID → completeDBaaSDatabaseID` in order.
  All five operations (`create`, `list`, `get`, `update`, `delete`) on each
  sub-resource now have `ValidArgsFunction` registered.

- **Shell completion — storage sub-resources** — hierarchical TAB completion
  added to the storage family (closes #245):
  - `storage backup create <TAB>` → volume IDs (`ValidArgsFunction` was missing
    entirely on the backup create command).
  - `storage restore create <TAB>` → backup IDs; slot 2 → block-storage (volume)
    IDs. New `completeStorageRestoreCreateArgs` function handles both slots.

### Changed

- **Repository**: removed `.claude/` folder from git tracking to avoid committing
  local AI assistant session data and settings.

## [0.5.2] - 2026-06-19

### Added

- **Context auto-selection** — when exactly one context is configured and no
  `CurrentContext` is set, `GetCurrentProjectID()` now automatically selects it.
  Running `acloud context set` no longer requires a follow-up `acloud context use`
  in the single-context case (closes #234).
- **Clear-contexts prompt on profile switch** — switching to a different credential
  profile with `--profile` (or `ACLOUD_PROFILE`) now detects that existing contexts
  belong to the previous profile's projects and offers to clear them interactively.
  Prevents stale contexts from causing "project not found" errors after a profile
  change (closes #236).

### Fixed

- **Shell completion — network sub-resources** — pressing TAB at any positional
  argument slot in nested network commands now suggests the correct parent resource
  IDs instead of falling back to filesystem completion. Previously, only the final
  slot (the resource's own ID) was completed; all earlier slots returned nothing.
  Fixed resources and their full TAB sequences:
  - `subnet list/get/create <TAB>` → VPC IDs; `subnet get <vpc-id> <TAB>` → subnet IDs
  - `securitygroup list/get/create <TAB>` → VPC IDs; `securitygroup get <vpc-id> <TAB>` → SG IDs
  - `vpcpeering list/get/create <TAB>` → VPC IDs; `vpcpeering get <vpc-id> <TAB>` → peering IDs
  - `securityrule get/list <TAB>` → VPC IDs; `… <vpc-id> <TAB>` → SG IDs; `… <sg-id> <TAB>` → rule IDs
  - `vpcpeeringroute get/list <TAB>` → VPC IDs; slot 2 → peering IDs; slot 3 → route IDs

  Completion is now also registered on `list` and `create` commands that
  previously had no `ValidArgsFunction` at all (closes #239, PR #240).

- **Shell completion — database and storage sub-resources** — same class of fix
  extended to the database and storage families (PR #241):
  - `dbaas database list/create <TAB>` → DBaaS IDs; slot 2 → database names
  - `dbaas user list/create <TAB>` → DBaaS IDs; slot 2 → usernames
  - `dbaas grant list/create <TAB>` → DBaaS IDs; slot 2 → database names; slot 3 → grant IDs
    (`create`, `list`, `get`, `delete` had no `ValidArgsFunction` at all)
  - `storage backup <TAB>` (create command) → volume IDs
  - `storage restore <TAB>` (create command) → backup IDs; slot 2 → volume IDs

- **Docs**: corrected zone value from `itbg1-a` to `ITBG-1` in cloud server
  create examples (closes #238).

### Documentation

- Shell auto-completion sections updated in English and Italian across all
  resource pages affected by the completion fixes: `subnet`, `securitygroup`,
  `vpcpeering`, `securityrule`, `vpcpeeringroute`, `dbaas.database`, `dbaas.user`,
  `dbaas.grant`, `storage/backup`, `storage/restore`. Each section now shows the
  full hierarchical TAB sequence for every positional argument slot rather than
  only the final one.
- `getting-started.md` auto-completion examples extended to cover `storage backup`
  create (volume ID), `storage restore` create (backup ID then volume ID), and
  database sub-resource hierarchical completion (DBaaS → database → user/grant).

## [0.5.1] - 2026-06-19

### Fixed

- **Config**: `acloud config set --client-id <new>` now always collects a new
  client-secret — via `ACLOUD_CLIENT_SECRET` or the interactive prompt — even
  when a secret is already stored in the config file. The client-id and
  client-secret are a matched credential pair; previously only the ID was
  updated, leaving the config in an inconsistent state (closes #227).
- **Config**: `acloud config profile list` now shows the effective base URL for
  every profile. Profiles that rely on the implicit default (`https://api.arubacloud.com`)
  were previously shown with a blank `BASE_URL` column (closes #228).

## [0.5.0] - 2026-06-18

### Added

- **Database use case documentation** — new end-to-end guide covering the
  complete workflow for provisioning a MySQL DBaaS instance: VPC/subnet/security
  group setup, instance creation, database creation, user management, grant
  assignment, and connecting with a MySQL client. Available in English and
  Italian.
- **Container Registry use case documentation** — new end-to-end guide covering
  the complete workflow for provisioning a private container registry: block
  storage and network setup, registry creation, Docker authentication, image
  push/pull operations, and registry administration. Available in English and
  Italian.
- **Uninstallation documentation** — new section in the Installation page
  covering uninstallation procedures for all supported platforms (Homebrew, apt,
  rpm, Scoop, manual binary) and configuration file cleanup.
- **Upgrading documentation** — explicit upgrade procedures per platform added
  to the Installation page.

### Changed

- **Documentation structure reorganised** — the monolithic Installation page has
  been split into three focused pages:
  - **Installation** — covers only installation, upgrading, uninstallation,
    verifying, and platform-specific troubleshooting (GLIBC).
  - **Authentication** — covers API credential setup, client configuration,
    multi-profile credential management, and authentication troubleshooting.
    Moved from the Installation page.
  - **Configuration** — covers context management, shell auto-completion, output
    formats, `--wait`, `--dry-run`, pagination, debug mode, and API
    troubleshooting. Moved from the Installation page.
- **New "Authentication & Configuration" sidebar section** — the previously
  flat Installation link has been replaced by a dedicated sidebar category
  grouping the Authentication and Configuration pages for easier discovery.
- **Use Cases section extended** — the Use Cases / Examples section now includes
  Database and Container Registry in addition to the existing Basic Usage,
  CloudServer, and Kubernetes scenarios.

### Improved

- **English and Italian documentation alignment** — all new and restructured
  pages are available in both English and Italian (i18n), keeping both language
  versions at feature parity.
- **Overall documentation clarity and usability** — consistent structure,
  terminology, formatting, and navigation hierarchy across all pages.

## [0.4.0] - 2026-06-17

### Added

- **`--wait` flag for create and update commands** — all resource families now
  support `--wait` to block until the provisioned resource reaches `Active`
  status, turning an asynchronous API call into a synchronous one. Combines
  with `--timeout` to control the maximum wait duration (closes #174).
- **`--timeout` global flag** — overrides the hardcoded 30-second API timeout
  on a per-invocation basis (e.g. `--timeout 5m`). Accepted by every command
  (closes #175).
- **XDG Base Directory Specification** — the config file is now stored at
  `$XDG_CONFIG_HOME/acloud/config.yaml` (defaults to
  `~/.config/acloud/config.yaml`). The legacy `~/.acloud.yaml` path is
  transparently migrated on first read (closes #176).
- **Multi-profile credential support** — a single config file can now hold
  multiple named credential profiles. Switch between dev, staging, and
  production accounts with `--profile <name>` or `ACLOUD_PROFILE=<name>`
  without editing the file (closes #180).
- **Shell completion caching** — completion results (resource IDs, names) are
  cached in memory with a short TTL, eliminating one API round-trip per
  keystroke in interactive shells (closes #179).

### Refactored

These changes improve code organisation and testability; user-facing behaviour
is unchanged.

- **`cmd/root.go` decomposed into `internal/` packages** — the 659-line
  god-file has been split into three focused packages with dedicated test files:
  `internal/errs` (error formatting), `internal/client` (SDK client caching),
  and `internal/output` (rendering). `cmd/root.go` is now 72 lines (closes
  #173).
- **`RenderList[T]` generic helper** — a new `internal/output.RenderList[T]`
  function co-locates each table column's header definition with its value
  extractor, eliminating the repeated `headers + rows + PrintOutput` block from
  all 26 list commands. A `cmd`-level type alias keeps existing call sites
  unchanged (closes #206).
- **`RenderGet` template helper** — a new `internal/output.RenderGet` function
  renders a `text/template` string against a per-resource view struct. All 22
  `get` command detail views are now driven by template constants consolidated
  in `cmd/templates.go`, replacing hand-written `fmt.Printf` blocks (closes
  #207).
- **`PersistentPreRunE` for early client init** — `GetArubaClient()` is now
  called once in `rootCmd.PersistentPreRunE`, validating credentials before any
  resource command's `RunE` fires. Commands that work without credentials
  (`config`, `context`, `completion`) are automatically skipped (closes #208).

### Fixed

- **e2e**: `cleanup()` in the `network` and `storage` suites was missing a
  terminal `echo "Cleanup completed"` guard. Without it, the bash `EXIT` trap
  propagated a non-zero exit status through the suite when `BOOTSTRAP_PROJECT_ID`
  was empty (CI environments with `ACLOUD_PROJECT_ID` pre-set), causing false
  positive suite failures.

## [0.3.0] - 2026-06-16

### Added

- **`--zone` flag for `database dbaas update`** — the API requires the original
  creation zone to be present in every PUT body; omitting it causes a 400
  "DataCenter cannot be modified" error. Pass `--zone <zone>` (e.g. `ITBG-1`)
  to supply it (closes #193).
- **golangci-lint configuration** — `.golangci.yml` added and wired to
  `make lint` target (closes #191).

### Changed

- **sdk-go bumped to v1.0.4** (GA) from v0.3.0 — breaking changes in
  `pkg/types`: strict role-suffix naming (`*PropertiesResult` →
  `*PropertiesResponse`, bare `*List` → `*ListResponse`, `*Common`-suffixed
  nested types). Production code impact: 7 compile-error fixes across container,
  database, network, and storage families. All completion functions migrated to
  wrapper accessors (`.ID()`, `.Name()`), eliminating ~50 `.Raw().Metadata`
  reads. `*aruba.Project` now satisfies `rawMarshaler` via `RawJSON()`/`RawYAML()`
  (TD-032). VPN tunnel update reattach block removed; subnet DHCP preservation
  migrated to wrapper accessors; VPN route cloud-subnet field fixed (TD-034,
  TD-035, TD-030).
- **Go module path renamed** to `github.com/Arubacloud/acloud-cli` (closes #188).
- **`--client-secret` flag removed from `config set`** — the client secret is
  now read exclusively from the `ACLOUD_CLIENT_SECRET` environment variable or
  prompted interactively via secure terminal input. This prevents secrets from
  appearing in shell history (closes #186).

### Fixed

- **Config**: `config show` now masks the client secret in all output formats
  (plain text, JSON, YAML, table-json, table-yaml) (closes #187).
- **Output**: `PrintTable` legacy shim removed; all commands consistently use
  `PrintOutput` (closes #169 / TD-016).
- **Schedule**: `job create` now correctly sends step parameters (`resource_uri`,
  `action_uri`, `http_verb`, `name`) in the API payload; previously the steps
  array was empty (closes #170 / TD-031).
- **Database**: `dbaas update` re-injects the Engine catalog ID from the GET
  response to prevent "Product not found in catalog" 400 errors on PUT.
- **Database**: `backup create` retries up to 3 times on "Specified Database
  name is not found" errors to handle the propagation delay between the DBaaS
  database API and the backup service's internal registry.
- **e2e**: Added `wait_for_removal` helper to `common.sh`; applied after every
  subnet, VPC, security group, and container registry delete to prevent
  parent-resource deletion failures ("subnet not in valid status", "project
  can't be deleted due to the presence of resources").
- **e2e**: `wait_for_status` now prints the captured error output when a polled
  command fails, making auth failures and API errors visible instead of silently
  bailing.
- **e2e/container**: `--concurrent-users` in registry UPDATE fixed from integer
  `20` to valid enum `Medium`. KaaS cleanup now skips the 600-second `wait_del`
  loop after a failed delete, prints orphaned resource IDs for manual portal
  cleanup, and accepts `Failed`/`Error` states in the pre-delete wait. VPC retry
  loop stops early on "used by another resource" instead of spamming 20 identical
  errors.
- **e2e/database**: Skips individual user/database deletes when grants exist
  (they always 409; DBaaS cascade delete handles cleanup). Sweeps untracked
  DBaaS instances before project delete to handle instances left behind by failed
  create calls. VPC retry loop exits immediately on 404 (already gone). DBaaS
  update called with `--zone` so the PUT body includes `dataCenter`. All test
  functions wired to `FAILURES` counter (previously a create failure reported
  "all checks passed").
- **e2e/compute**: `wait_for_removal` applied after subnet and VPC deletes.
- **e2e/schedule**: `bootstrap_step_resource` now self-bootstraps a full cloud
  server (VPC → subnet → SG → boot disk → server) when `ACLOUD_STEP_RESOURCE_URI`
  is not set, using the canonical URI format from the Terraform provider examples
  (`/projects/{id}/providers/Aruba.Compute/cloudServers/{id}`). Full cleanup
  chain with `wait_for_removal` at each boundary.

## [0.2.0] - 2026-06-09

### Added

- **DBaaS Grant commands** — new `database dbaas grant` sub-family: `create`,
  `list`, `get`, `delete` for managing database-level grants.
- **`--zone` flag for `database backup create`** — zone can now be specified at
  backup creation time (closes #152).
- **VPN IKE/ESP enum constants** — client-side validation for `--ike-version`,
  `--ike-encryption`, `--ike-integrity`, and `--esp-*` flags on VPN tunnel
  commands (closes #72).
- **`User-Agent` header** — HTTP requests now carry `acloud-cli/<version>` so
  server logs identify the CLI version.
- **DBaaS networking flags** — `dbaas create` now accepts networking-related
  flags.
- **Schedule `--step-*` flags** — `schedule job create` payload now includes
  step parameters.

### Changed

- **sdk-go bumped to v0.3.0** — the SDK was upgraded from v0.1.x through v0.2.x
  to v0.3.0:
  - Adopts natural-language setter vocabulary (`InProject`, `InVPC`,
    `RetaggedAs`, `BilledBy`, `HighlyAvailable()`, `Enabled()`/`Disabled()`)
    replacing the v0.2.x imperative names (`IntoProject`, `IntoVPC`,
    `ReplaceTags`, `WithBillingPeriod`, `WithHA`, `WithEnabled`).
  - All resource families migrated to the SDK wrapper API (compute, network,
    storage, database, container, schedule, security, management).
  - URI segment casing aligned to SDK v0.3.0: `keyPairs`, `blockStorages`,
    `securityGroups`, `securityRules`, `loadBalancers`.
  - Both local vendor patches removed — resolved upstream in v0.3.0 (`securityGroups`
    URI casing and `List[T].Raw()` JSON marshalability).
- **Resource IDs instead of full URIs** — all commands now accept bare resource
  IDs; full URI strings are no longer required.
- **Output marshalers** — `--output json` and `--output yaml` now delegate
  directly to SDK `RawJSON()`/`RawYAML()` rather than round-tripping through
  `encoding/json`. Note: YAML key casing is now authoritative from the SDK;
  consumers relying on the previous camelCase round-trip casing should verify
  downstream tooling. `--output table-yaml` (snake_case rows) is unaffected.
- **`RunE` decomposition** — all 137 command handlers refactored into `Args`,
  `operation`, and `Run` layers for improved testability and consistency.

### Fixed

- **Database**: re-populate engine catalog ID and zone from API response before
  DBaaS update; prevents spurious 400 errors (closes #153).
- **Container**: registry provisioning timeout extended to 900 s; skipped poll
  steps are now surfaced in output (closes #155).
- **Compute**: security groups from `linkedResources` are now re-injected on
  `cloudserver update`; previously they were silently dropped (closes #125).
- **Network**: VPN route Cloud Subnet field was always blank on `get`/`list`;
  fixed via `.CIDR` accessor (TD-030).
- **Network**: VPN tunnel `--subnet-cidr` semantics clarified; flag is a routing
  reference, not a network configuration parameter (TD-025).
- **Network**: VPN tunnel `update` now preserves existing client settings when
  not explicitly changed.
- **Compute**: `cloudserver update` tag-change detection now uses
  `Flags().Changed`; previously tags were unconditionally re-applied.
- **Compute**: `keypair create` now sets the region on the request payload.
- **Schedule**: `job create` now correctly wires `--step-*` flag values into the
  API payload; SDK constants used for flag defaults.
- **Security**: duplicate KMS `Delete` API call removed.
- **E2e**: empty-string elements in array flags removed with exact-match filter,
  replacing fragile pattern substitution (closes #154).
- **E2e**: retry loop added for VPN route cloud-subnet deletion race condition
  (closes #136).
- **E2e**: project `DELETE` failure now propagates correctly in the management
  suite (closes #128).

[Unreleased]: https://github.com/Arubacloud/acloud-cli/compare/v1.0.1...HEAD
[1.0.1]: https://github.com/Arubacloud/acloud-cli/compare/v1.0.0...v1.0.1
[1.0.0]: https://github.com/Arubacloud/acloud-cli/compare/v0.5.3...v1.0.0
[0.5.3]: https://github.com/Arubacloud/acloud-cli/compare/v0.5.2...v0.5.3
[0.5.2]: https://github.com/Arubacloud/acloud-cli/compare/v0.5.1...v0.5.2
[0.5.1]: https://github.com/Arubacloud/acloud-cli/compare/v0.5.0...v0.5.1
[0.5.0]: https://github.com/Arubacloud/acloud-cli/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/Arubacloud/acloud-cli/compare/v0.3.0...v0.4.0
[0.3.0]: https://github.com/Arubacloud/acloud-cli/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/Arubacloud/acloud-cli/compare/v0.1.9...v0.2.0
