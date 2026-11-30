# OCPP 1.6 Messages for Go

[![Go Reference](https://pkg.go.dev/badge/github.com/aasanchez/ocpp16messages.svg)](https://pkg.go.dev/github.com/aasanchez/ocpp16messages)
[![Go Report Card](https://goreportcard.com/badge/github.com/aasanchez/ocpp16messages)](https://goreportcard.com/report/github.com/aasanchez/ocpp16messages)
[![codecov](https://codecov.io/gh/aasanchez/ocpp16messages/graph/badge.svg?token=1I9VVL7DWO)](https://codecov.io/gh/aasanchez/ocpp16messages)
[![OpenSSF Scorecard](https://api.securityscorecards.dev/projects/github.com/aasanchez/ocpp16messages/badge)](https://securityscorecards.dev/viewer/?uri=github.com/aasanchez/ocpp16messages)
[![Go version](https://img.shields.io/github/go-mod/go-version/aasanchez/ocpp16messages?logo=go)](#versioning-and-support)
[![CLA assistant](https://cla-assistant.io/readme/badge/aasanchez/ocpp16messages)](https://cla-assistant.io/aasanchez/ocpp16messages)

A type-safe Go implementation of the Open Charge Point Protocol (OCPP) 1.6
message set, with validated request/response structures for EV charge points
(EVSE) and Central Systems (CSMS/backends).

## Overview

This library implements OCPP (Open Charge Point Protocol) 1.6 message types
with strict validation, following Go best practices and the official OCPP 1.6
specification. It is designed as a foundation for building OCPP-compliant
charging station management systems and charge point implementations.

**Status:** Stable - v1.1.0 (28/28 OCPP 1.6 JSON messages implemented)

    - Versions follow SemVer, with one exception: v1.1.0 breaks the v1.0.3
        API, because the module path has no `/v2` suffix.
    - The [CHANGELOG](CHANGELOG.md) lists each change and how to migrate.

**Search terms**: OCPP 1.6, Open Charge Point Protocol, EVSE, CSMS, charge
station backend, Authorize.req, BootNotification, MeterValues, RemoteStart,
Charge Point, Central System.

### Key Features

- **Type Safety** - `NewReq`/`NewConf` constructors take typed values. The
  OCPP 1.6 types (chapter 7) come from
  [`ocpp16types`](https://github.com/aasanchez/ocpp16types) v1.0.1
- **OCPP 1.6 Compliance** - Strict adherence to protocol specification
- **OCPP Naming** - Uses `Req`/`Conf` and the spec field names to match OCPP
  terminology (Authorize.req, Authorize.conf, idTagInfo)
- **Immutable Messages** - Unexported fields, one accessor for each field, and
  copies of pointers and slices, so a message is safe to share between
  goroutines
- **Comprehensive Testing** - Unit tests and example tests with high coverage
- **Zero Panics** - All errors returned, never panicked
- **Well Documented** - Full godoc coverage and examples

### Implemented OCPP 1.6 operations

The library covers the full OCPP 1.6 message surface, including:

- Authorize.req / .conf, BootNotification.req / .conf, Heartbeat.req / .conf
- StartTransaction.req / .conf, StopTransaction.req / .conf, StatusNotification
- MeterValues, ClearChargingProfile, SetChargingProfile, TriggerMessage
- RemoteStartTransaction, RemoteStopTransaction, ChangeAvailability,
  ChangeConfiguration, GetConfiguration, DataTransfer
- ReserveNow, CancelReservation, UnlockConnector, Reset, UpdateFirmware,
  GetDiagnostics, DiagnosticsStatusNotification, FirmwareStatusNotification
- SendLocalList, GetLocalListVersion, GetCompositeSchedule

## Installation

    go get github.com/aasanchez/ocpp16messages

**Requirements:** Go 1.26 or later (CI and go.mod aligned)

## Project Structure

    .
    ├── authorize/ … updatefirmware/   # One package per OCPP 1.6 operation
    │   ├── request.go                 # Req, ReqFields and NewReq for <Operation>.req
    │   ├── confirmation.go            # Conf, ConfFields and NewConf for <Operation>.conf
    │   ├── doc.go                     # Package documentation
    │   └── tests/                     # Public API tests (black-box)
    ├── internal/check/                # Error helpers for chapter 6 rules
    ├── internal/clone/                # Copies of pointers and slices
    ├── internal/testutil/             # Test fixtures (not part of the API)
    ├── tests_fuzz/                    # Fuzzers (build tag fuzz)
    ├── tests_race/                    # Race tests (build tag race)
    └── tests_benchmark/               # Benchmarks (build tag bench)

The OCPP 1.6 types, such as `CiString20Type`, `DateTime`, `Integer`,
`IdTagInfo`, `MeterValue`, `ChargingProfile` and every enumeration, live in
[`ocpp16types`](https://pkg.go.dev/github.com/aasanchez/ocpp16types).

## Versioning and support

- Semantic Versioning. The module path stays
  `github.com/aasanchez/ocpp16messages`, without a `/v2` suffix. v1.1.0
  breaks the API of v1.0.3; see [CHANGELOG](CHANGELOG.md).
- Supported Go versions: 1.26 or later (aligned with go.mod and CI).

## Usage

### Core Types

The OCPP 1.6 types come from `ocpp16types`. Each constructor checks the rules
of its type and returns an error if the value breaks one:

    import types "github.com/aasanchez/ocpp16types"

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

### Message Types

Each message is an immutable value. Build it with `NewReq` or `NewConf` and
a `ReqFields` or `ConfFields` struct that holds the typed values of
`ocpp16types`. An optional field is a pointer; nil means that the message
does not have the field. Read each field with its accessor, named as in the
spec:

    import (
        "github.com/aasanchez/ocpp16messages/authorize"
        types "github.com/aasanchez/ocpp16types"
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

A constructor returns an error only when chapter 6 gives the message a rule
to check: a required enumeration, a required list (1..*), a connectorId rule,
or a class value that its `ocpp16types` constructor did not build, such as
the zero value `types.IdTagInfo{}`. A message without fields, such as
Heartbeat.req, has a constructor without arguments: `heartbeat.NewReq()`.

The constructors copy the pointers and slices of the fields, and the
accessors return copies, so a change by the caller does not change the
message.

All 28 message packages use this API.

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

    import (
        "errors"
        "fmt"

        "github.com/aasanchez/ocpp16messages/bootnotification"
        types "github.com/aasanchez/ocpp16types"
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

Notes:

- Many constructors aggregate multiple field errors with `errors.Join(...)`.
  `errors.Is` still works against joined errors.
- Avoid depending on exact error strings; they may change as long as
  `errors.Is` behavior remains stable.
- Use `types.ValidationErrors(err)` to get each `*types.ValidationError`. Its
  `Field` holds the path of the field in the message, for example
  `idTagInfo.status` or `csChargingProfiles.chargingSchedule.chargingRateUnit`.

## Development

### Prerequisites

- Go 1.26+
- golangci-lint v2.15.0 (the version that CI pins; it runs staticcheck)
- gci, gofumpt, golines (formatters)

### Private modules (GOPRIVATE / GONOSUMDB)

If you work in an environment with private forks or private module dependencies,
configure the Go toolchain so it does not use the public checksum database for
those module paths:

    export GOPRIVATE=github.com/<your-org>/*
    export GONOSUMDB=$GOPRIVATE
    export GONOPROXY=$GOPRIVATE

### FAQ

- **Does `NewDateTime` accept `+02:00` timestamps?**
  - Yes. OCPP 1.6 section 3.15 says receivers must handle time zone offsets.
    `DateTime` accepts any offset and stores the value in UTC.
- **Nil vs empty slices: what's the difference?**
  - Nil means "field omitted"; empty means "field present but empty". Message
    constructors preserve this distinction.
- **Are messages immutable?**
  - Yes. Their fields are unexported, the constructors copy pointers and
    slices, and the accessors return copies. A message is safe to share
    between goroutines.

### Testing philosophy

This repository uses a layered test strategy:

- **Unit tests (default)**: fast, deterministic, run on every CI push/PR via
  `go test ./...` and `make test`.
- **Example tests (default)**: executable docs that demonstrate intended usage
  (`go test -run '^Example' ./...` and `make test-example`).
- **Fuzz tests (opt-in)**: invariants and validation hardening under
  `./tests_fuzz` with build tag `fuzz` (`make test-fuzz`).
- **Race tests (opt-in)**: immutability/aliasing and concurrency guarantees
  under `./tests_race` with build tag `race` (`make test-race`).
- **Benchmarks (opt-in)**: performance regression guards under
  `./tests_benchmark` with build tag `bench` (`make test-bench`).

Opt-in suites are not part of default `go test ./...` by design; they are
heavier. CI runs the race suite on every pull request and compiles the fuzz
and benchmark suites with `go vet`. Run the fuzzers and benchmarks locally.

### Performance discipline

Benchmarks are opt-in and intended to catch regressions in high-value
constructors and worst-case payloads.

Local workflow:

    make test-bench
    go install golang.org/x/perf/cmd/benchstat@latest
    benchstat old.txt new.txt

CI does not run the benchmarks. Compare two runs locally with `benchstat`.

### Common Commands (including opt-in suites)

    # Install dependencies
    go mod tidy

    # Run tests
    make test                   # Unit tests with coverage
    make test-coverage          # Generate HTML coverage report
    make test-example           # Run example tests (documentation tests)
    make test-all               # Run lint and every test suite
    make test-race              # Run race detector with -race (opt-in)
    make test-fuzz              # Run fuzzers in ./tests_fuzz (short budget, opt-in)
    make test-bench             # Run benchmarks in ./tests_benchmark (opt-in)

    # Code quality
    make lint                   # Run golangci-lint and go vet, on every suite
    make format                 # Format code (gci, gofumpt, golines, gofmt)

    # API changes
    make api-diff               # Compare the exported API with origin/main
    make release-check          # Compare with the latest release, suggest the next version

    # Documentation
    make pkgsite                # Start local documentation server at http://localhost:8080

### Concurrency rules (and required race tests)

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

Race tests live in `./tests_race` behind the `race` build tag (`//go:build race`).
They are not part of default `go test ./...`.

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
    in `tests_race/helpers_test.go` (`runConcurrent`).

Run locally via:

    make test-race

### Fuzz testing

Fuzzers live in `./tests_fuzz` and are guarded by the `fuzz` build tag, so they
do not run as part of `go test ./...`.

Run fuzzers via the project helper:

    make test-fuzz

Tuning knobs:

- `FUZZTIME` (default `5s`): per-fuzzer time budget.
- `FUZZPROCS` (default `4`): caps fuzz worker parallelism via `GOMAXPROCS`.

To run a single fuzzer directly:

    go test -tags=fuzz -run=^$ -fuzz=^FuzzAuthorizeReq$ -fuzztime=10s ./tests_fuzz

#### What is covered

The fuzz suite is intentionally "high-scrutiny" (high-signal):

- **Message rules**: fuzzers cover the message constructors that check a
  chapter 6 rule, for example a required enumeration or a connectorId rule.
  A constructor that returns no error has no rule to fuzz.
- **Chapter 6 rules**: fuzzers check the connectorId rules of chapter 6, for
  example `connectorId >= 0` for StatusNotification.req. The rules of the
  types themselves are tested in `ocpp16types`.
- **Error semantics**: when construction fails, fuzzers require the returned
  error to wrap the shared sentinel validation errors
  (`types.ErrEmptyValue` / `types.ErrInvalidValue`).
- **Success invariants**: when construction succeeds, fuzzers assert strong
  postconditions (range checks, nil vs empty slice preservation, UTC
  `DateTime` values, and round-tripping of string/int fields).

#### Editor support (VS Code)

For local development, `.vscode/settings.json` configures `gopls` to include
`-tags=fuzz,race,bench` so the `./tests_fuzz`, `./tests_race`, and
`./tests_benchmark` test packages are indexed in the editor.

### CI

- The CI workflow runs on every pull request to `main` and on every push to
  `main`. It checks the module, runs the tests with the minimum Go version
  of `go.mod` (oldstable) and the latest Go release (stable), runs the race
  suite, golangci-lint (which runs staticcheck) on the code and on the race,
  fuzz and bench suites, `go vet` (also for 32-bit `GOARCH=386`), the
  examples and the API diff.
- The Weekly workflow runs the unit and example tests on Linux, macOS and
  Windows, with oldstable and stable Go, and the race, fuzz and benchmark
  suites. It runs on `main`, every Sunday at 06:00 UTC and on demand.
- The Weekly Security workflow runs `govulncheck` and `go mod verify` on
  every pull request, on `main` and every Sunday. Dependency Review checks
  the dependencies that a pull request adds. Go Report Card refreshes on
  every tag.
- Codecov requires 100% coverage for the project and for each patch.
- Every action is pinned to a commit SHA, and golangci-lint (v2.15.0) and
  apidiff are pinned to fixed versions, so a new release cannot break CI on
  a push that changed nothing.

### Test Coverage

Reports are generated in the `reports/` directory:

- `reports/coverage.out` - Coverage data
- `reports/golangci-lint.txt` - Lint results

## OCPP 1.6 Compliance

### Type System

Every field of a message uses a type of
[`ocpp16types`](https://pkg.go.dev/github.com/aasanchez/ocpp16types), which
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

### Design Principles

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

## Security

Security is critical for EV charging infrastructure. This library:

- Validates all input at construction time
- Prevents injection attacks via strict type constraints
- Provides clear error messages without exposing internals
- Uses immutable types to prevent tampering
- Is designed for safe concurrent use

**Reporting vulnerabilities:** use
[GitHub private vulnerability reporting](https://github.com/aasanchez/ocpp16messages/security).

## Contributing

We welcome contributions! Please:

1. Follow Go best practices and [Effective Go](https://go.dev/doc/effective_go)
2. Add tests for all new functionality
3. Ensure `make test-all` passes
4. Run `make lint` and `make format` before committing
5. Document all exported types and functions
6. Follow the existing code style

See [AGENTS.md](AGENTS.md) for the tools, commands and rules of the project.

## License

See [LICENSE](./LICENSE)

## Resources

- [OCPP 1.6 Specification](https://www.openchargealliance.org/protocols/ocpp-16/)
- [Go Package Documentation](https://pkg.go.dev/github.com/aasanchez/ocpp16messages)
- [ocpp16types](https://pkg.go.dev/github.com/aasanchez/ocpp16types)
- [Development Guide](AGENTS.md)
- [Contributing](CONTRIBUTING.md)

## Performance Analysis: Custom Types vs Primitives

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

<!-- markdownlint-disable MD046 -->
```sh
go run ./scripts/benchreport.go
```
<!-- markdownlint-enable MD046 -->
