# Changelog

All notable changes to this project are listed in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
with the section names of Conventional Changelog. The project follows
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Build System

- Add bats tests of the release scripts (`scripts/*.bats`, from the shared
  template), the `make test-scripts` target and the CI job "Script tests",
  which the required checks now include.
- Adopt the testing policy in [docs/testing.md](docs/testing.md). The tests
  of each message package move from `<pkg>/tests/` to beside the code, and
  the fuzz, race and benchmark suites move from `tests_fuzz/`,
  `tests_race/` and `tests_benchmark/` into the package they test
  (`fuzz_test.go`, `race_test.go`, `bench_test.go`), without build tags, so
  plain `go test ./...` runs every fuzz seed and race test. The fuzz and
  race tests that spanned many packages are split into one per message.
  CI runs every level under `-race`, holds each package to 90% coverage
  and checks the level of each test file. New `make` targets: `check`,
  `test-unit`, `test-functional`, `test-integration`,
  `test-coverage-html`, `lint-levels`. `make test-all` is gone; `make
  check test` replaces it. No API change. ([#76])
- `scripts/annotate-go-diagnostics.sh` also works with bash 3.2, the version of
  macOS. Its tests failed there, so `scripts/release.sh` stopped before the tag.

## [1.3.0] - 2026-12-20

This release moves the module to the `evcorehq` GitHub organization. It
needs `ocpp16types` v1.2.0, the first release at its new path. The API of
v1.2.0 is unchanged.

### Build System

- The module path is now `github.com/evcorehq/ocpp16messages`. It was
  `github.com/aasanchez/ocpp16messages`. The module now requires
  `github.com/evcorehq/ocpp16types` v1.2.0. To upgrade, replace the old
  paths with the new ones in your imports and run `go get
  github.com/evcorehq/ocpp16messages@v1.3.0`. Versions up to v1.2.0 stay
  available at the old path. ([#75])

## [1.2.0] - 2026-12-19

This release adds the messages of the OCPP 1.6 Security Whitepaper
("Improved security for OCPP 1.6-J", Edition 4). It needs `ocpp16types`
v1.1.0, which adds the whitepaper types. The API of v1.1.0 is unchanged.

### Features

- The certificate messages of the Security Whitepaper ("Improved security for
  OCPP 1.6-J", Edition 4, section 5): new packages `certificatesigned`,
  `deletecertificate`, `getinstalledcertificateids`, `installcertificate`
  and `signcertificate`. A string[0..N] field is a Go string with a length
  check and the printable ASCII check of section 2.2; the PEM fields also
  accept CR and LF. A CertificateHashDataType value that `ocpp16types` did
  not build is an error. Errors cite the whitepaper, such as Section
  "Security 5.1". ([#68])
- The log and security event messages of the Security Whitepaper: new
  packages `getlog`, `logstatusnotification` and
  `securityeventnotification`. `securityeventnotification` exports a
  constant for each of the 21 security events of section 8, such as
  `EventFirmwareUpdated`. The list is open, so NewReq does not check type
  against it. ([#69])
- The firmware and trigger messages of the Security Whitepaper: new
  packages `signedupdatefirmware`, `signedfirmwarestatusnotification` and
  `extendedtriggermessage`. ExtendedTriggerMessage.req checks "integer
  connectorId > 0". SignedUpdateFirmware.req has no field rule, so its
  NewReq returns no error. ([#71])

### Bug Fixes

- CI: the coverage step fails when a test fails. It piped `go test` into
  `tee` without `pipefail`. ([#67])
- `scripts/release.sh` checks for an existing GitHub release before it
  pushes the tag, and uses `grep` instead of `rg`. ([#67])
- `scripts/benchreport.go` reads its flags after `flag.Parse`, so
  `-run-bench`, `-in`, `-report` and `-img-dir` take effect. ([#67])

### Documentation

- `README.md`, `AGENTS.md` and `CONTRIBUTING.md` follow the same structure
  as in `ocpp16types`. The README has the same badge set and sections:
  Overview (with the split of the spec between the OCPP 1.6 libraries),
  Requirements, Installation, Versioning, Usage, Design Principles, Spec
  Coverage, Development, Documentation, Security, Contributing, Changelog
  and License. Its code examples are fenced Go blocks. The badges of the
  OpenSSF Scorecard (no workflow publishes it since the Weekly workflow
  dropped it) and of the CLA assistant (no check runs on pull requests) are
  removed. `CONTRIBUTING.md` gains "API changes" and "Releasing" sections,
  and the `CHANGELOG.md` rule for pull requests. The pull request template has
  the same checklist as in `ocpp16types`.
- Every Markdown file passes markdownlint. New target `make lint-md`; the
  Docs smoke job of CI runs it. `.markdownlint.json` allows the same heading
  under different releases of `CHANGELOG.md`. `scripts/benchreport.go`
  writes `docs/benchmark.md` in lines of at most 80 columns.

### Tests

- Race, fuzz and benchmark suites for the Security Whitepaper messages:
  `tests_race/race_security_test.go`, `tests_fuzz/fuzz_security_test.go`
  and `tests_benchmark/bench_security_test.go`. ([#72])

### Build System

- The `Makefile` is the same file as in `ocpp16types`: the module path
  comes from `go.mod`. `make test` no longer wipes the Go caches (it uses
  `-count=1`); `make test-coverage` and `make pkgsite` no longer open Google
  Chrome; new targets `make api-diff` and `make release-check`;
  `make test-bench` saves `reports/bench.txt` with `-benchmem`.
- The Release workflow checks the tag signature with `git tag -v` and the
  GPG keys of the repository owner on GitHub, not by looking for the
  signature marker in the tag text. `scripts/release-notes.sh` prints the
  link definitions that a section uses, so the release notes keep their
  links. Both files are the same as in `ocpp16types`.
- The Weekly workflow also runs the race, fuzz and benchmark suites, as in
  `ocpp16types`. The commented-out jobs are removed.
- New workflows, the same as in `ocpp16types`: Weekly Security
  (`govulncheck` and `go mod verify` on pull requests, on `main` and every
  Sunday), Dependency Review on pull requests, and Go Report Card on tags.
- Codecov requires 100% coverage for the project and for each patch, not 10%.
- Dependabot checks Go modules and actions every Monday at 12:00 UTC.
- golangci-lint also lints the race, fuzz and bench suites
  (`--build-tags=race,fuzz,bench`), in CI and in `make lint`. The 261
  findings in those suites are fixed: named constants, `b.Loop` in the
  analysis benchmarks, `sync.WaitGroup.Go` in the race helper, static
  errors, and shorter functions.
- The staticcheck job is removed: golangci-lint already runs staticcheck.
- `make lint` fails when golangci-lint reports a finding, and runs `go vet`
  with the build tags and with `GOARCH=386`, as CI does.
- `golangci.yml` is now the same file as in `ocpp16types`; only the module
  names under `depguard` and `wrapcheck` differ. New in this repository:
  `golines` wraps at 80 columns, `strings.Builder.WriteString` needs no
  error check, the zero value of an `ocpp16types` type can be a test input,
  and the `// Output:` lines and test style of example files are excluded
  from the line-length, constant and function-length rules.
- The API diff job lists the changes since the latest release in the job
  summary (`make release-check`), as in `ocpp16types`.
- The `Makefile` is byte-identical across the OCPP Go libraries, and the
  workflows differ only in the module name. ([#70])
- Dependency: `github.com/evcorehq/ocpp16types` v1.1.0.

### Licensing

- `LICENSE`, `README.md` and `CLA.md` name Alexis Sánchez as the copyright
  holder. `CONTRIBUTING.md` explains the CLA. ([#73])

## [1.1.0] - 2026-11-30

### ⚠ BREAKING CHANGES

This release breaks the v1.0.3 API. The module path stays
`github.com/evcorehq/ocpp16messages`, without a `/v2` suffix, so the
version is a v1 minor release.

- The `types` package is removed. The OCPP 1.6 chapter 7 types now come from
  the module `github.com/evcorehq/ocpp16types`. Migrate: import
  `github.com/evcorehq/ocpp16types` for every type that was in `types`.
- The package paths are in lower case, for example `bootnotification`, not
  `bootNotification`. Migrate: change the import paths.
- The minimum Go version is 1.26. v1.0.3 needed Go 1.24.6.
- The license is MIT. v1.0.3 used LGPL-3.0.
- The module needs `github.com/evcorehq/ocpp16types` v1.0.1. The field types
  of the messages follow its names: `IdToken`, `IdTagInfo`,
  `ChargingRateUnitType` and `RemoteStartStopStatus`.
- Input fields that hold a chapter 7 class take the class value, not raw
  input: `MeterValue` and `TransactionData` take `[]types.MeterValue`,
  `LocalAuthorizationList` takes `[]types.AuthorizationData`,
  `CsChargingProfiles` takes `types.ChargingProfile`, the
  GetCompositeSchedule.conf `ChargingSchedule` takes `*types.ChargingSchedule`
  and the GetConfiguration.conf `ConfigurationKey` takes `[]types.KeyValue`.
  Migrate: build each value with its `New<Class>` constructor of
  `ocpp16types`.
- GetLocalListVersion.conf `ListVersion` is a `types.Integer`. The type
  `ListVersionNumber` is removed.
- The messages accept every value that the spec allows: an empty CiString, a
  negative value in an integer field without a chapter 6 rule, and a
  dateTime with a time zone offset (stored in UTC).
- RemoteStartTransaction.req and TriggerMessage.req reject `connectorId` 0,
  because sections 6.33 and 6.51 require a value above 0.
- The text of the errors follows `ocpp16types`. Use `errors.Is` with
  `types.ErrEmptyValue` or `types.ErrInvalidValue`, and
  `types.ValidationErrors` to read the field path of each error, for example
  `idTagInfo.status`.
- All 28 message packages have a new API:
  - `Req(ReqInput)` and `Conf(ConfInput)` are replaced by `NewReq(ReqFields)`
    and `NewConf(ConfFields)`. The types `ReqMessage` and `ConfMessage` are
    replaced by `Req` and `Conf`.
  - `ReqFields` and `ConfFields` hold the typed values of `ocpp16types`, not
    raw strings and ints. An optional field is a pointer.
  - `Req` and `Conf` have unexported fields. Read each field with its
    accessor, for example `req.IdTag()`. The constructors copy pointers and
    slices, and the accessors return copies.
  - A constructor returns an error only when chapter 6 gives the message a
    rule to check. `authorize.NewReq`, `bootnotification.NewReq`,
    `cancelreservation.NewReq`, `changeconfiguration.NewReq`,
    `datatransfer.NewReq`, `getconfiguration.NewReq`,
    `getconfiguration.NewConf`, `getdiagnostics.NewReq`,
    `getdiagnostics.NewConf`, `getlocallistversion.NewConf`,
    `heartbeat.NewConf`, `remotestoptransaction.NewReq` and
    `updatefirmware.NewReq` return no error.
  - A message without fields has a constructor without arguments:
    `clearcache.NewReq()`, `diagnosticsstatusnotification.NewConf()`,
    `firmwarestatusnotification.NewConf()`, `getlocallistversion.NewReq()`,
    `heartbeat.NewReq()`, `metervalues.NewConf()`,
    `statusnotification.NewConf()` and `updatefirmware.NewConf()`.
  - GetDiagnostics.req and UpdateFirmware.req `location` is a `string`, not a
    `types.CiString255Type`. Its spec type is anyURI (sections 6.25 and
    6.55), which has no length limit of 255.
  - ReserveNow.req `idTag` and `parentIdTag` are `types.IdToken`, not
    `types.CiString20Type` (section 6.37).

  Migrate: build each field with its constructor in `ocpp16types`, call
  `NewReq` or `NewConf`, and read the fields with the accessors.

### Features

- RemoteStartTransaction.req has the optional field `chargingProfile`
  (section 6.33), which v1.0.3 did not have. `NewReq` checks the spec rule
  "ChargingProfilePurpose MUST be set to TxProfile": another purpose returns
  an error for the Field `chargingProfile.chargingProfilePurpose` that wraps
  `types.ErrInvalidValue`.

### Bug Fixes

- The connectorId rules of chapter 6 are checked: `connectorId >= 0` for
  ChangeAvailability.req (6.7), MeterValues.req (6.31), ReserveNow.req (6.37)
  and StatusNotification.req (6.47); `connectorId > 0` for
  RemoteStartTransaction.req (6.33), StartTransaction.req (6.45),
  TriggerMessage.req (6.51) and UnlockConnector.req (6.53).
- The error paths of MeterValues.req and SendLocalList.req use the spec field
  names, for example `connectorId`, not `ConnectorId`.
- The messages of the Core profile check every rule of chapter 6: a
  required enumeration (for example BootNotification.conf `status`,
  StatusNotification.req `errorCode` and Reset.req `type`), the optional
  StopTransaction.req `reason`, a required list (MeterValues.req
  `meterValue`), and a class value that its `ocpp16types` constructor did not
  build, such as `types.IdTagInfo{}` or `types.MeterValue{}`. An empty
  enumeration wraps `types.ErrEmptyValue`; any other wrong value wraps
  `types.ErrInvalidValue`.
- StartTransaction.conf documents `transactionId` with the text of errata
  3.54.
- SendLocalList.req checks the rules of the spec: `listVersion` is not -1 or
  0 (errata v4.0 item 3.52), the idTags of `localAuthorizationList` are
  unique, compared without case (section 6.41), and every item has an
  `idTagInfo` when `updateType` is Full (section 7.1). The check for unique
  idTags takes linear time and does not allocate for each item.
- The messages of the other profiles check every required and optional
  enumeration, for example ReserveNow.conf `status`, TriggerMessage.req
  `requestedMessage` and ClearChargingProfile.req `chargingProfilePurpose`,
  and a class value that its `ocpp16types` constructor did not build, such
  as `types.ChargingProfile{}` in SetChargingProfile.req.

### Tests

- The tests of the chapter 7 types and the JSON tests (`tests_json`) are
  removed. The types are tested in `ocpp16types`, and JSON belongs to the
  OCPP-J library.
- Coverage counts only the library code, not `internal/testutil`.
- The fuzz, race and benchmark suites of all 28 messages are rewritten for
  the new API. The fuzz targets that only fuzzed the rules of `ocpp16types`
  are removed; the new targets fuzz the rules of chapter 6.
  `tests_benchmark/bench_worstcase_test.go` is removed. The
  StartTransaction.req, GetConfiguration.req and SendLocalList.req benchmarks
  of `analysis_benchmark` build their fields with the constructors of
  `ocpp16types`. The primitive SendLocalList.req check also checks the
  `listVersion` rule and unique idTags, so both sides check the same rules.
- `analysis_benchmak` is renamed `analysis_benchmark`. The benchmark report
  (`docs/benchmark.md`) is generated again, without the DateTime and
  ParentIdTag type benchmarks, which belong to `ocpp16types`.

### Build System

- CI follows the setup of `ocpp16types`: every action is pinned to a commit
  SHA; golangci-lint is v2.15.0 and staticcheck and apidiff have fixed
  versions; the tests run on oldstable (the minimum of `go.mod`) and stable
  Go; `go vet` compiles the race, fuzz and bench build tags, and also runs
  with `GOARCH=386`. CI runs on pull requests to `main` and pushes to
  `main`, not twice for each pull request push. The Weekly workflow runs on
  `main` and on schedule, not on every branch push.
- golangci-lint: the deprecated `exhaustruct` and `gomodguard` linters are
  replaced by `exhaustruct_v5` and `gomodguard_v2`.
- golangci-lint: `wrapcheck` does not ask to wrap the errors of
  `ocpp16types` and `internal/check`, because they carry their own field
  path; `revive` does not ask to check the error of `fmt` print calls.
- `ocpp16types` is v1.0.1. It fixes five validation bugs, among them the
  range check of `DateTime` and the exact spec text in three `Rule` values,
  and does not change its API.
- The Release workflow checks the tag signature with `grep`, not `rg`,
  because the GitHub runner image does not include ripgrep.

### Documentation

- The README, CONTRIBUTING.md and AGENTS.md describe what CI runs. They
  no longer say that CI runs the fuzzers, the benchmarks or `benchstat`,
  because no workflow does. The Go badge reads its version from `go.mod`.
- `CHANGELOG.md` is back, and `AGENTS.md` lists the tools, commands and rules
  of the project for people and coding agents.
- The README, the package docs and the examples describe the
  `ocpp16types` v1.0.1 types. The examples build each class value with the
  public constructors of `ocpp16types`.

## [1.0.3] - 2026-03-01

### Added (1.0.3)

- Expanded benchmark suite (opt-in) with high-value constructor benchmarks and
  worst-case coverage for nested payloads and optional-field validation.

### Changed (1.0.3)

- Added comprehensive race test suite (opt-in) for all message constructors and
  core constructors; hardened immutability by eliminating pointer/slice aliasing
  and ensuring pointer/slice getters return defensive copies.
- Renamed opt-in test directories:
  - `./fuzz` -> `./tests_fuzz`
  - `./race` -> `./tests_race`
  - `./benchmark` -> `./tests_benchmark`
- Updated `Makefile`, `README.md`, and VS Code `gopls` configuration to match
  the new opt-in suite directory names and build tags.

## [1.0.2] - 2026-03-01

### Added (1.0.2)

- Comprehensive fuzz test suite under `./fuzz` (guarded by the `fuzz` build
  tag) covering all OCPP 1.6 message constructors (`Req`/`Conf`) and core
  validation types.
- Strict membership fuzzers for every `IsValid()` enum in `types/` and all
  message subpackage `*/types` enums.

### Changed (1.0.2)

- `make test-fuzz` hardened: exact fuzzer selection, configurable per-fuzzer
  time budget, and capped parallelism.
- Weekly GitHub Action schedule runs fuzzers (opt-in suite).

## [1.0.1] - 2026-01-26

### Changed (1.0.1)

- Tests: adjust constants to satisfy revive `magic-number` lint.

## [1.0.0] - 2026-01-26

### Added (1.0.0)

- Complete OCPP 1.6 message surface (28/28) with validated Req/Conf
  constructors.
- Opt-in quality suites: `make test-race`, `make test-fuzz`,
  `make test-bench`.
- Documentation clarifying UTC-only DateTime, optional slice convention,
  and public API expectations.

### Changed (1.0.0)

- Integer constructors accept `int`, validating uint16 range for protocol
  fields.
- Error handling aligned to shared sentinels and `errors.Join` aggregation.
- MeterValues and StopTransaction constructors preserve empty vs nil slices.
- CI and go.mod aligned on Go 1.24.6 (documented requirement).

### Removed (1.0.0)

- Legacy opt-in test filenames superseded by the normalized naming scheme.

[1.0.0]: https://github.com/evcorehq/ocpp16messages/releases/tag/v1.0.0
[1.0.1]: https://github.com/evcorehq/ocpp16messages/releases/tag/v1.0.1
[1.0.2]: https://github.com/evcorehq/ocpp16messages/releases/tag/v1.0.2
[1.0.3]: https://github.com/evcorehq/ocpp16messages/releases/tag/v1.0.3
[1.1.0]: https://github.com/evcorehq/ocpp16messages/compare/v1.0.3...v1.1.0
[1.2.0]: https://github.com/evcorehq/ocpp16messages/compare/v1.1.0...v1.2.0
[1.3.0]: https://github.com/evcorehq/ocpp16messages/compare/v1.2.0...v1.3.0
[Unreleased]: https://github.com/evcorehq/ocpp16messages/compare/v1.3.0...HEAD
[#67]: https://github.com/evcorehq/ocpp16messages/pull/67
[#68]: https://github.com/evcorehq/ocpp16messages/pull/68
[#69]: https://github.com/evcorehq/ocpp16messages/pull/69
[#70]: https://github.com/evcorehq/ocpp16messages/pull/70
[#71]: https://github.com/evcorehq/ocpp16messages/pull/71
[#72]: https://github.com/evcorehq/ocpp16messages/pull/72
[#73]: https://github.com/evcorehq/ocpp16messages/pull/73
[#75]: https://github.com/evcorehq/ocpp16messages/pull/75
[#76]: https://github.com/evcorehq/ocpp16messages/pull/76

## [v0.11.0]

### Added (v0.11.0)

- Stringer support across core types to ease logging/debugging.
- Additional validation coverage for charging profiles and enums.

### Changed (v0.11.0)

- Simplified phase/number validation logic in types.
- Documentation adjustments to reflect high (not perfect) coverage.

## [v0.10.0]

### Added (v0.10.0)

- Major feature wave: Start/StopTransaction, StatusNotification,
  SetChargingProfile, RemoteStart/StopTransaction, ReserveNow, CancelReservation,
  Reset, MeterValues, DataTransfer, TriggerMessage, UpdateFirmware,
  GetDiagnostics, DiagnosticsStatusNotification, FirmwareStatusNotification,
  GetCompositeSchedule, GetLocalListVersion, SendLocalList, UnlockConnector.

### Changed (v0.10.0)

- Shared authorization/meter value types moved to common package.
- README updated to reflect full 28/28 coverage.
- Lint cleanups (exhaustruct, line length, constants).

## [v0.9.0]

### Added (v0.9.0)

- Markdown lint configuration; docs brought in line with new structure.

## [v0.8.0]

### Added (v0.8.0)

- ClearCache.req/conf implementation.

### Changed (v0.8.0)

- Major repo layout refactor (moved packages one level up).

## [v0.7.0]

### Added (v0.7.0)

- ChangeConfiguration, ChangeAvailability, CancelReservation,
  BootNotification messages (req/conf).

## [v0.6.0]

### Added (v0.6.0)

- BootNotification message pair (req/conf) and supporting validation.
- Authorize Conf accumulates validation errors.

### Changed (v0.6.0)

- Test fixtures and lint fixes; doc.go placeholders for messages.

## [v0.5.1]

### Added (v0.5.1)

- Authorize.conf message finalized; consistent error handling.

### Changed (v0.5.1)

- Test refactors and lint fixes; message placeholders and structure
  cleanup.

## [v0.5.0]

### Added (v0.5.0)

- Authorize message initial implementation and security policy.
- 100% coverage target with comprehensive tests.

### Changed (v0.5.0)

- Renamed core types for OCPP compliance (CiString*Type, Id* casing) and
  standardized constructors (Set\* -> New\*).
- Extensive doc and test restructuring; CI/workflow updates.

## Earlier tags

For v0.4.0 and earlier, see the git history; these releases covered the
initial type system, early CI setup, and incremental documentation/testing improvements.
