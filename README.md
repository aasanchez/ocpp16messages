# ocpp16messages

[![CI](https://github.com/evcorehq/ocpp16messages/actions/workflows/ci.yml/badge.svg)](https://github.com/evcorehq/ocpp16messages/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/evcorehq/ocpp16messages.svg)](https://pkg.go.dev/github.com/evcorehq/ocpp16messages)
[![Go Report Card](https://goreportcard.com/badge/github.com/evcorehq/ocpp16messages)](https://goreportcard.com/report/github.com/evcorehq/ocpp16messages)
[![codecov](https://codecov.io/gh/evcorehq/ocpp16messages/branch/main/graph/badge.svg)](https://codecov.io/gh/evcorehq/ocpp16messages)
[![Go version](https://img.shields.io/github/go-mod/go-version/evcorehq/ocpp16messages?logo=go)](#requirements)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

A type-safe Go implementation of the Open Charge Point Protocol (OCPP) 1.6
message set, with validated request/response structures for EV charge points
(EVSE) and Central Systems (CSMS/backends).

## Overview

`ocpp16messages` holds the messages of chapter 6 (Messages) of OCPP 1.6: one
package for each of the 28 operations, with its `.req` and `.conf` message
and the rules that chapter 6 states for their fields. It also holds the
messages of section 5 of the Security Whitepaper, "Improved security for OCPP
1.6-J", Edition 4. The fields use the
types of [`ocpp16types`](https://github.com/evcorehq/ocpp16types).

The OCPP 1.6 libraries split the spec by part. A rule belongs only to the
library of the part that states it:

| Library | Part of OCPP 1.6 Edition 2 |
|---|---|
| [`ocpp16types`](https://github.com/evcorehq/ocpp16types) | Chapter 7, Types, and their rules |
| [`ocpp16messages`](https://github.com/evcorehq/ocpp16messages) | Chapter 6, Messages, and the rules of their fields |
| [`ocpp16j`](https://github.com/evcorehq/ocpp16j) | JSON encoding, schemas and `CallError` |

Every library follows OCPP 1.6 Edition 2 with errata v4.0. Where the
libraries and the spec disagree, the spec wins: open an issue.

### Key Features

- **Type Safety** - `NewReq`/`NewConf` constructors take typed values. The
  OCPP 1.6 types (chapter 7) come from
  [`ocpp16types`](https://github.com/evcorehq/ocpp16types) v1.1.0
- **OCPP 1.6 Compliance** - Strict adherence to protocol specification
- **OCPP Naming** - Uses `Req`/`Conf` and the spec field names to match OCPP
  terminology (Authorize.req, Authorize.conf, idTagInfo)
- **Immutable Messages** - Unexported fields, one accessor for each field, and
  copies of pointers and slices, so a message is safe to share between
  goroutines
- **Comprehensive Testing** - Unit tests and example tests with high coverage
- **Zero Panics** - All errors returned, never panicked
- **Well Documented** - Full godoc coverage and examples

**Search terms**: OCPP 1.6, Open Charge Point Protocol, EVSE, CSMS, charge
station backend, Authorize.req, BootNotification, MeterValues, RemoteStart,
Charge Point, Central System.

## Requirements

- Go **1.26** or later (the minimum in `go.mod`; CI also tests the latest
  Go release).

## Installation

```bash
go get github.com/evcorehq/ocpp16messages
```

Up to v1.2.0, the module path was `github.com/aasanchez/ocpp16messages`. From
v1.3.0 it is `github.com/evcorehq/ocpp16messages`; the API is the same.

## Versioning

The exported API follows [Semantic Versioning](https://semver.org/), with one
exception: the module path stays `github.com/evcorehq/ocpp16messages`,
without a `/v2` suffix. v1.1.0 breaks the API of v1.0.3, and
[CHANGELOG.md](CHANGELOG.md) says how to upgrade.

## Usage

### Core Types

The OCPP 1.6 types come from `ocpp16types`. Each constructor checks the rules
of its type and returns an error if the value breaks one:

```go
import types "github.com/evcorehq/ocpp16types"

// CiString types: printable ASCII, at most the maximum length.
// An empty CiString is valid.
idTag, err := types.NewCiString20Type("RFID-ABC123")
if err != nil {
    // The value is longer than 20 characters or is not printable ASCII.
}

// DateTime: RFC 3339. Any time zone offset is accepted; the value is
// stored in UTC.
timestamp, err := types.NewDateTime("2025-01-02T17:04:05+02:00")
if err != nil {
    // The value is not an RFC 3339 date-time.
}

// Integer: a signed 32-bit value.
retryCount, err := types.NewInteger(3)
if err != nil {
    // The value is outside the signed 32-bit range.
}
```

### Message Types

Each message is an immutable value. Build it with `NewReq` or `NewConf` and
a `ReqFields` or `ConfFields` struct that holds the typed values of
`ocpp16types`. An optional field is a pointer; nil means that the message
does not have the field. Read each field with its accessor, named as in the
spec:

```go
import (
    "github.com/evcorehq/ocpp16messages/authorize"
    types "github.com/evcorehq/ocpp16types"
)

idTag, err := types.NewCiString20Type("RFID-ABC123")
if err != nil {
    // The value is longer than 20 characters or is not printable ASCII.
}

// Section 6.1 adds no rule to idTag, so NewReq returns no error.
req := authorize.NewReq(authorize.ReqFields{
    IdTag: types.NewIdToken(idTag),
})
fmt.Println(req.IdTag()) // "RFID-ABC123"
```

A constructor returns an error only when chapter 6 gives the message a rule
to check: a required enumeration, a required list (1..*), a connectorId rule,
or a class value that its `ocpp16types` constructor did not build, such as
the zero value `types.IdTagInfo{}`. A message without fields, such as
Heartbeat.req, has a constructor without arguments: `heartbeat.NewReq()`.

The constructors copy the pointers and slices of the fields, and the
accessors return copies, so a change by the caller does not change the
message.

All message packages use this API.

### Error contract

This library aims to provide stable error identities and flexible error
messages.

- **Stable:** use `errors.Is(err, types.ErrEmptyValue)` and
  `errors.Is(err, types.ErrInvalidValue)` to detect validation failures.
- **Stable:** constructors may return an aggregated error using `errors.Join`;
  callers should use `errors.Is` rather than string matching.
- **Not stable:** exact error strings and formatting (including joined error
  order) may change between releases.

### Common validation errors

All validation happens at construction time. A non-nil error always means the
value/message was not constructed.

Detect the common failure modes via `errors.Is`:

```go
import (
    "errors"
    "fmt"

    "github.com/evcorehq/ocpp16messages/bootnotification"
    types "github.com/evcorehq/ocpp16types"
)

conf, err := bootnotification.NewConf(bootnotification.ConfFields{
    CurrentTime: currentTime,
    Interval:    interval,
    Status:      "Unknown", // not a RegistrationStatus value
})
if err != nil {
    switch {
    case errors.Is(err, types.ErrEmptyValue):
        fmt.Println("missing required field")
    case errors.Is(err, types.ErrInvalidValue):
        fmt.Println("invalid value (enum, connectorId rule, etc.)")
    default:
        fmt.Println("unexpected error:", err)
    }
}
_ = conf
```

Notes:

- Many constructors aggregate multiple field errors with `errors.Join(...)`.
  `errors.Is` still works against joined errors.
- Avoid depending on exact error strings; they may change as long as
  `errors.Is` behavior remains stable.
- Use `types.ValidationErrors(err)` to get each `*types.ValidationError`. Its
  `Field` holds the path of the field in the message, for example
  `idTagInfo.status` or `csChargingProfiles.chargingSchedule.chargingRateUnit`.

### FAQ

**Does `NewDateTime` accept `+02:00` timestamps?** Yes. OCPP 1.6 section
3.15 says receivers must handle time zone offsets. `DateTime` accepts any
offset and stores the value in UTC.

**Nil or empty slice: what is the difference?** Nil means that the message
does not have the field; empty means that the field is present and empty.
The constructors keep this difference.

**Are messages immutable?** Yes. Their fields are unexported, the
constructors copy pointers and slices, and the accessors return copies. A
message is safe to share between goroutines.

## Design Principles

1. **OCPP Naming** - Messages use `Req`/`Conf` and the spec field names to
   match OCPP terminology
2. **Constructor Validation** - A constructor returns an error only for a rule
   that chapter 6 states
3. **Fields Struct Pattern** - Typed values of `ocpp16types` passed via
   `ReqFields`/`ConfFields` structs
4. **Immutability** - Messages use unexported fields, accessors and copies
5. **Error Accumulation** - Constructors report all validation errors at once
   using `errors.Join()`
6. **Error Wrapping** - Context preserved via `fmt.Errorf` with `%w`
7. **No Panics** - Library never panics; all errors returned
8. **Thread Safety** - Designed for safe concurrent use
9. **Go Conventions** - Follows [Effective Go](https://go.dev/doc/effective_go)
   guidelines

## Spec Coverage

### Rules this package checks

Every field of a message uses a type of
[`ocpp16types`](https://pkg.go.dev/github.com/evcorehq/ocpp16types), which
holds the types of chapter 7 and their rules. This package adds only the
rules that the spec states for a message field. The SendLocalList.req rule on
idTagInfo is in AuthorizationData (section 7.1), but it depends on updateType,
a field of the message, so this package checks it:

| Message                    | Field                  | Rule                                            | Section          |
|----------------------------|------------------------|-------------------------------------------------|------------------|
| ChangeAvailability.req     | connectorId            | integer connectorId >= 0                        | 6.7              |
| MeterValues.req            | connectorId            | integer connectorId >= 0                        | 6.31             |
| RemoteStartTransaction.req | connectorId            | connectorId SHALL be > 0                        | 6.33             |
| RemoteStartTransaction.req | chargingProfile        | ChargingProfilePurpose MUST be set to TxProfile | 6.33             |
| ReserveNow.req             | connectorId            | integer connectorId >= 0                        | 6.37             |
| SendLocalList.req          | listVersion            | SHALL NOT be -1 or 0                            | errata v4.0 3.52 |
| SendLocalList.req          | localAuthorizationList | All idTags ... MUST be unique                   | 6.41             |
| SendLocalList.req          | idTagInfo              | Required when UpdateType is Full                | 7.1              |
| StartTransaction.req       | connectorId            | integer connectorId > 0                         | 6.45             |
| StatusNotification.req     | connectorId            | integer connectorId >= 0                        | 6.47             |
| TriggerMessage.req         | connectorId            | integer connectorId > 0                         | 6.51             |
| UnlockConnector.req        | connectorId            | integer connectorId > 0                         | 6.53             |

Other integer fields accept any signed 32-bit value, as the spec gives them
the type integer with no other rule.

The Security Whitepaper gives some fields the type string[0..N]. Such a
field is a Go string, and its constructor checks that it has at most N
characters and is printable ASCII (section 2.2, as the whitepaper does not
define string). The PEM fields certificateChain, certificate and csr also
accept the line breaks CR and LF (requirement A00.FR.507). A
CertificateHashDataType value that its `ocpp16types` constructor did not
build, such as the zero value, is an error:

| Message                         | Field               | Rule                       | Section       |
|---------------------------------|---------------------|----------------------------|---------------|
| CertificateSigned.req           | certificateChain    | string[0..10000]           | Security 5.1  |
| DeleteCertificate.req           | certificateHashData | CertificateHashDataType    | Security 5.3  |
| ExtendedTriggerMessage.req      | connectorId         | integer connectorId > 0    | Security 5.5  |
| GetInstalledCertificateIds.conf | certificateHashData | CertificateHashDataType    | Security 5.8  |
| GetLog.conf                     | filename            | string[0..255]             | Security 5.10 |
| InstallCertificate.req          | certificate         | string[0..5500]            | Security 5.11 |
| SecurityEventNotification.req   | type                | string[50]                 | Security 5.15 |
| SecurityEventNotification.req   | techInfo            | string[0..255]             | Security 5.15 |
| SignCertificate.req             | csr                 | string[0..5500]            | Security 5.17 |

### Message Implementation Status

| Message                       | Request | Confirmation | Package                         |
|-------------------------------|---------|--------------|---------------------------------|
| Authorize                     | Done    | Done         | `authorize`                     |
| BootNotification              | Done    | Done         | `bootnotification`              |
| CancelReservation             | Done    | Done         | `cancelreservation`             |
| ChangeAvailability            | Done    | Done         | `changeavailability`            |
| ChangeConfiguration           | Done    | Done         | `changeconfiguration`           |
| ClearCache                    | Done    | Done         | `clearcache`                    |
| ClearChargingProfile          | Done    | Done         | `clearchargingprofile`          |
| DataTransfer                  | Done    | Done         | `datatransfer`                  |
| DiagnosticsStatusNotification | Done    | Done         | `diagnosticsstatusnotification` |
| FirmwareStatusNotification    | Done    | Done         | `firmwarestatusnotification`    |
| GetCompositeSchedule          | Done    | Done         | `getcompositeschedule`          |
| GetConfiguration              | Done    | Done         | `getconfiguration`              |
| GetDiagnostics                | Done    | Done         | `getdiagnostics`                |
| GetLocalListVersion           | Done    | Done         | `getlocallistversion`           |
| Heartbeat                     | Done    | Done         | `heartbeat`                     |
| MeterValues                   | Done    | Done         | `metervalues`                   |
| RemoteStartTransaction        | Done    | Done         | `remotestarttransaction`        |
| RemoteStopTransaction         | Done    | Done         | `remotestoptransaction`         |
| ReserveNow                    | Done    | Done         | `reservenow`                    |
| Reset                         | Done    | Done         | `reset`                         |
| SendLocalList                 | Done    | Done         | `sendlocallist`                 |
| SetChargingProfile            | Done    | Done         | `setchargingprofile`            |
| StartTransaction              | Done    | Done         | `starttransaction`              |
| StatusNotification            | Done    | Done         | `statusnotification`            |
| StopTransaction               | Done    | Done         | `stoptransaction`               |
| TriggerMessage                | Done    | Done         | `triggermessage`                |
| UnlockConnector               | Done    | Done         | `unlockconnector`               |
| UpdateFirmware                | Done    | Done         | `updatefirmware`                |

Security Whitepaper, Edition 4:

| Message                          | Request | Confirmation | Package                            |
|----------------------------------|---------|--------------|------------------------------------|
| CertificateSigned                | Done    | Done         | `certificatesigned`                |
| DeleteCertificate                | Done    | Done         | `deletecertificate`                |
| ExtendedTriggerMessage           | Done    | Done         | `extendedtriggermessage`           |
| GetInstalledCertificateIds       | Done    | Done         | `getinstalledcertificateids`       |
| GetLog                           | Done    | Done         | `getlog`                           |
| InstallCertificate               | Done    | Done         | `installcertificate`               |
| LogStatusNotification            | Done    | Done         | `logstatusnotification`            |
| SecurityEventNotification        | Done    | Done         | `securityeventnotification`        |
| SignCertificate                  | Done    | Done         | `signcertificate`                  |
| SignedFirmwareStatusNotification | Done    | Done         | `signedfirmwarestatusnotification` |
| SignedUpdateFirmware             | Done    | Done         | `signedupdatefirmware`             |

## Development

### Commands

The `Makefile` is the same in `ocpp16types` and `ocpp16messages`.
[AGENTS.md](AGENTS.md) lists the tools that each target needs.

```bash
make test               # Coverage run of every level, then the fuzzers
make check              # Lint, unit and functional tests, build: what CI checks
make test-unit          # Unit tests only (*_test.go)
make test-functional    # Functional tests only (*_functional_test.go)
make test-race          # Every level with the race detector
make test-coverage      # Every level under -race, each package held to its floor
make test-coverage-html # HTML coverage report, in reports/coverage.html
make test-example       # Example tests (the godoc examples)
make test-fuzz          # Each fuzz target for FUZZ_TIME (default 5s)
make test-bench         # Benchmarks, in reports/bench.txt
make lint               # golangci-lint, go vet (also GOARCH=386), test levels
make lint-md            # markdownlint on every Markdown file
make format             # gci, gofumpt, golines and gofmt
make api-diff           # Exported API changes compared with origin/main
make release-check      # Exported API changes since the latest release
make pkgsite            # Local documentation server on port 8080
```

### Tests

[docs/testing.md](docs/testing.md) is the testing policy: the test levels,
what a change owes, and how to run each level. The test level of a file
comes from its name and its build constraint:

- Unit tests: `*_test.go`, with `//go:build !functional && !integration`.
  Runnable examples, fuzz targets and benchmarks are unit tests.
- Functional tests: `*_functional_test.go`, with
  `//go:build !unit && !integration`. This module has none: the messages
  have no I/O.

Fuzz targets and benchmarks sit beside the code they test. Plain
`go test ./...` runs every level, and each fuzz target over its seeds and
over the crashers saved in `testdata/fuzz/`. `make test-fuzz` fuzzes each
target for `FUZZ_TIME`; `make test-bench` runs the benchmarks.

CI runs every level once under the race detector, holds each package to
90% statement coverage, and checks the level of each test file. The
Weekly workflow fuzzes and benchmarks.

### Fuzz tests

Each fuzz target sits beside the constructor it tests, in the
`fuzz_test.go` of that package, as a unit test. Plain `go test ./...` runs
each target once over its seeds and over the crashers saved in
`testdata/fuzz/`. Each target fuzzes one message: `Fuzz<Message>Req` or
`Fuzz<Message>Conf`.

Fuzz every target for `FUZZ_TIME` with:

```sh
make test-fuzz
```

Tuning knobs:

- `FUZZ_TIME` (default `5s`): time budget of each target.
- `FUZZPROCS` (default `4`): caps fuzz worker parallelism via `GOMAXPROCS`.

To run a single fuzzer directly:

```sh
go test -run='^$' -fuzz='^FuzzBootNotificationConf$' -fuzztime=10s ./bootnotification
```

#### What is covered

The fuzz suite is intentionally "high-scrutiny" (high-signal):

- **Message rules**: fuzzers cover the message constructors that check a
  chapter 6 rule, for example a required enumeration or a connectorId rule.
  A constructor that returns no error has no rule to fuzz.
- **Chapter 6 rules**: fuzzers check the connectorId rules of chapter 6, for
  example `connectorId >= 0` for StatusNotification.req. The rules of the
  types themselves are tested in `ocpp16types`.
- **Security Whitepaper**: fuzzers check the string[0..N] rules of the
  whitepaper messages (length in characters, printable ASCII, CR and LF in
  PEM fields), the `connectorId > 0` rule of
  ExtendedTriggerMessage.req and every whitepaper enumeration field.
- **Error semantics**: when construction fails, fuzzers require the returned
  error to wrap the shared sentinel validation errors
  (`types.ErrEmptyValue` / `types.ErrInvalidValue`).
- **Success invariants**: when construction succeeds, fuzzers assert strong
  postconditions (range checks, nil vs empty slice preservation, UTC
  `DateTime` values, and round-tripping of string/int fields).

### Concurrency rules and race tests

This library is designed for safe concurrent use when values are treated as
immutable. To keep this guarantee strong over time, any new public API or
constructor changes must follow these rules.

#### Immutability / aliasing rules

- Never store pointers to caller-owned variables in returned values.
  - Example: if an input field is `*string`, copy `*input` into a new local
    variable and store a pointer to the copy.
- Never expose internal slices directly.
  - If a getter returns a slice, return a copy of the slice header/data.
  - If a constructor stores a slice, allocate a new slice and copy elements.
- Never expose internal pointers directly.
  - If a getter returns a `*T`, return a pointer to a copy of `T`.

These patterns prevent accidental mutation of internal state and eliminate
real race hazards (e.g., aliasing an input pointer, then the caller mutating
that variable concurrently with reads of the returned message/type).

#### Race tests (required for new high-value code)

Race tests sit beside the code, in the `race_test.go` of each package, as
unit tests. CI runs every test under the race detector, so they run on
every pull request.

- Add/update race tests for:
  - Every new `NewReq` / `NewConf` constructor that copies a pointer or a
    slice.
  - Every new exported `New*` constructor.
  - Every new exported getter that returns a pointer or a slice.
- Race tests should be high-signal:
  - Use shared inputs across goroutines to catch unintended mutation.
  - Include "immutability" tests that mutate a returned pointer/slice and
    assert the original value is unchanged.
  - Do not call `t.Fatal*` from goroutines. Use the shared concurrency helper
    `testutil.RunConcurrent` (`internal/testutil/race.go`).

Run locally via:

```sh
make test-race
```

### Benchmarks

Benchmarks sit beside the code, in `bench_test.go`. They run only with
`make test-bench`, and are intended to catch regressions in high-value
constructors and worst-case payloads.

Local workflow:

```sh
make test-bench
go install golang.org/x/perf/cmd/benchstat@latest
benchstat old.txt new.txt
```

The Weekly workflow runs the benchmarks but does not compare them. Compare
two runs locally with `benchstat`.

### CI

GitHub Actions runs these workflows. They are the same in `ocpp16types` and
`ocpp16messages`, except for the module name.

| Workflow | When it runs |
|---|---|
| CI | Every pull request to `main` and every push to `main` |
| Dependency Review | Every pull request |
| Weekly Security (`govulncheck`, `go mod verify`) | Every pull request, every push to `main`, Sundays 06:00 UTC |
| Weekly (tests on Linux, macOS and Windows; fuzz and benchmarks) | Every push to `main`, Sundays 06:00 UTC, on demand |
| Go Report Card | Every tag |
| Release | Every pushed `v*` tag |

The CI workflow has these jobs:

1. Module hygiene: `go mod verify`, and `go mod tidy` must change nothing.
2. Test, with two Go versions: `oldstable` (the `go.mod` minimum) and `stable`.
   Every test level once under the race detector, each package held to its
   coverage floor (`make test-coverage`); Codecov upload on `stable`. Codecov
   requires 100% coverage of the project and of each patch.
3. `golangci-lint` v2.15.0. It runs staticcheck.
4. `go vet`, then again with `GOARCH=386`, so the code also compiles where `int`
   has 32 bits. Then the test-levels check (`make lint-levels`).
5. Docs smoke: the example tests and markdownlint.
6. API diff: compares the exported API with the base commit, using `apidiff`. An
   incompatible change fails the job unless a commit declares it breaking
   (`type!:` or a `BREAKING CHANGE:` footer).
7. Required checks: passes only when every job above passes.

A new push to a pull request cancels the runs that are still in progress for
the older commit. Runs on `main` are never cancelled. Every action is pinned
to a commit SHA, and golangci-lint and apidiff are pinned to fixed versions.

### Project Structure

```text
.
├── authorize/ … updatefirmware/   # One package per OCPP 1.6 operation
│   ├── request.go                 # Req, ReqFields and NewReq for <Operation>.req
│   ├── confirmation.go            # Conf, ConfFields and NewConf for <Operation>.conf
│   └── doc.go                     # Package documentation
├── internal/check/                # Error helpers for chapter 6 rules
├── internal/clone/                # Copies of pointers and slices
├── internal/testutil/             # Test fixtures and helpers (not part of the API)
├── analysis_benchmark/            # Scaling benchmarks across packages
└── docs/testing.md                # Testing policy
```

The OCPP 1.6 types, such as `CiString20Type`, `DateTime`, `Integer`,
`IdTagInfo`, `MeterValue`, `ChargingProfile` and every enumeration, live in
[`ocpp16types`](https://pkg.go.dev/github.com/evcorehq/ocpp16types).

### Performance: custom types and primitives

Condensed result:

- `PrimitiveDirect` is fastest, but it skips safety checks.
- `Custom` is slower in microbenchmarks, and the overhead is bounded and
  predictable versus `PrimitiveValidated`.
- For OCPP workloads, correctness and developer ergonomics generally justify
  the cost of first-class datatypes.

Benchmark suite structure:

- `analysis_benchmark/bench_macro_messages_test.go`: end-to-end message
  constructor path (`StartTransactionReq`).
- `analysis_benchmark/bench_scaling_sendlocallist_test.go`: slice-heavy scaling
  (`SendLocalListReq`) at `1, 25, 100, 250, 500, 1000`.
- `analysis_benchmark/bench_getconfiguration_scaling_test.go`: key-list scaling
  (`GetConfigurationReq`) at `1, 25, 100, 250, 500, 1000`.
- `analysis_benchmark/bench_common_test.go`: shared primitive baselines and
  validation helpers to keep comparisons consistent.

Single summary chart (`Custom / PrimitiveValidated`, lower is better):

![Custom vs PrimitiveValidated ratio](docs/img/custom_vs_validated_ratio.svg)

Full benchmark report with 6 charts and detailed analysis:
[docs/benchmark.md](docs/benchmark.md)

Reproduce:

```sh
go run ./scripts/benchreport.go
```

### Private modules

If you work in an environment with private forks or private module dependencies,
configure the Go toolchain so it does not use the public checksum database for
those module paths:

```sh
export GOPRIVATE=github.com/<your-org>/*
export GONOSUMDB=$GOPRIVATE
export GONOPROXY=$GOPRIVATE
```

## Documentation

The godoc is the main documentation. Read it on
[pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp16messages), or run a
local pkgsite server with `make pkgsite` and open
`http://localhost:8080/github.com/evcorehq/ocpp16messages`.

Other sources:

- [OCPP 1.6
  specification](https://www.openchargealliance.org/protocols/ocpp-16/)
- [`ocpp16types`
  documentation](https://pkg.go.dev/github.com/evcorehq/ocpp16types)

## Security

Report a vulnerability in private, with [GitHub private vulnerability
reporting](https://github.com/evcorehq/ocpp16messages/security). Do not open a
public issue for it.

The package checks every value when it is built, and its values are
immutable. It never panics, logs or exits: a constructor reports each rule
that the input breaks as an error, and your application decides what to do.

## Contributing

Read [CONTRIBUTING.md](CONTRIBUTING.md) before you open a pull request.
[AGENTS.md](AGENTS.md) lists the tools, the commands and the rules of the
project, for people and coding agents.

## Changelog

[CHANGELOG.md](CHANGELOG.md) lists the changes in each release, with the
breaking changes and how to upgrade.

## License

[MIT](LICENSE). Copyright (c) 2026 Alexis Sánchez.

Contributions are accepted under the
[Contributor License Agreement](CLA.md).
