# Testing policy

How every EVCore repository tests its code. Each repository carries this
file as `docs/testing.md`. The text is the same everywhere; only the
"This repository" section at the end changes.

## 1. The four levels

A test's level is set by what it depends on, never by its runner or its size.

| Level | May depend on | Proves | Examples here |
| --- | --- | --- | --- |
| Unit | Nothing: no mocks, no I/O, no clock, no env, no disk | A function's logic | Type and message constructors, enum parsers, spec rules, OCPP-J frame parsing from bytes |
| Functional | Hand-written fakes, `httptest`, in-memory stores, temp files, `testdata` files | A feature through its interface, collaborators replaced | Engine handlers on the in-memory store; websocket transport on `httptest`; gateway against a fake core; schema checks that read `testdata/` |
| Integration | Real PostgreSQL 19 in Testcontainers, started by `testdb` | Our code with the real database | sqlc repositories, migrations, Data API on a real database |
| End-to-end | The whole running system | A certification journey | Octane stories run by `ocpp-conformance` against the engine (and against CitrineOS for the reference record) |

Tie-breakers:

- Anything replaced by a fake is functional, never unit.
- Anything that starts a container is integration, even if it also uses a fake.
- The running engine driven by Octane over a real websocket is end-to-end.

These definitions are fixed. A test that does not fit a level moves to the
level that allows it, or it is not written.

## 2. Principles

- Prove behaviour at the lowest level that can. Spec rule: unit. Handler
  flow: functional. SQL rule: integration. Certification journey: end-to-end.
- The spec decides. Every rule test cites the spec section it proves, in the
  test name or a comment. Rules the spec only implies are not tested, because
  they are not enforced.
- Real dependencies where they decide the outcome. Never fake SQL. A rule the
  database enforces is proven against PostgreSQL.
- Fakes are hand-written and narrow. No mocking or assertion library: tests
  use `testing` only, plus `testdb` for integration. A fake answers what the
  real dependency would.
- Tests never share state. Each integration test gets its own database.
- Wait on signals, not on time. Use a channel, a `sync.WaitGroup` or a polled
  condition, never `time.Sleep`, to order events. A timeout that only bounds a
  wait is fine.
- Inject time. Domain functions take `now`; services take a
  `func() time.Time` in their constructor.
- Errors carry a kind. Code returns sentinel or typed errors wrapped with
  `%w`; tests use `errors.Is` and `errors.As`, never message text.
- Test by risk, not by count. Coverage is the floor (section 8). Above it, a
  test is owed by what the code does and what a bug would cost (section 3).
- End-to-end tests cite the spec, not a test case id: an Octane story names
  the spec requirement it proves (Octane ADR 0014).

## 3. What a change owes

A change that adds or changes code of these kinds adds the test in the same
pull request. Everything else is held only to the coverage floor.

| Code | Owes |
| --- | --- |
| A spec rule (constructor, validator, enum, cardinality) | Unit tests of the rule, rejections included, table-driven when cases share a shape, citing the section |
| A runnable doc example (`Example...`) | Its `// Output:` line, checked by `go test` |
| An engine command or query handler | Functional test of the success path and of each refusal |
| Station identity, Basic Auth, TLS client certificates, security profiles | A test of each refusal: missing, wrong, expired, revoked; wrong profile |
| A port that serializes an invariant (one active transaction per connector, one live connection per station, newest connection wins) | A concurrent-writer integration test |
| A listing whose result grows with station data | A query-count test (no N+1) |
| A parser of station or API input (OCPP-J frames, payload decode, CiString, DateTime, Decimal) | A fuzz target |
| State shared across goroutines (session registry, pending calls, connection hub) | A race test that runs the contending calls at once |
| A named hot path (section 7.3) | A benchmark, added by the first change that touches it |
| A shell script with logic | A bats test beside it (`release.sh` -> `release.bats`) |
| Behaviour a certification test case checks | An Octane story (end-to-end) |

Owes no test of its own: input refusals already covered by the unit tests,
guards against programming mistakes no input can reach, and style (that is
the linter's job).

## 4. File naming, build tags and enforcement

| File | First line | Level |
| --- | --- | --- |
| `*_test.go` | `//go:build !functional && !integration` | Unit |
| `*_functional_test.go` | `//go:build !unit && !integration` | Functional |
| `*_integration_test.go` | `//go:build !unit && !functional` | Integration |
| `*_e2e_test.go` | `//go:build e2e` | End-to-end (Octane and ocpp-conformance only) |
| `testmain_test.go` | no tag | Shared |

`go test -tags=<level> ./...` runs one level. Plain `go test ./...` runs
unit, functional and integration. End-to-end runs only with `-tags=e2e`.
A platform constraint joins the level constraint on the same line, for
example `//go:build !functional && !integration && !(386 || arm)`.

One file holds tests of one level. A helper needed at two levels is declared
in each file. Runnable examples (`example_*_test.go`) are unit tests.

The `testlevels` linter (from `evcorehq/testkit`, run in CI lint) fails a
file that:

- has a build constraint that does not match its name;
- is unit or functional but imports `testdb`;
- is unit but imports `net`, `net/http/httptest`, `os`, `os/exec`, `io/fs`,
  `path/filepath`, `embed` or a database driver, calls `t.Setenv`,
  `t.TempDir` or `t.Chdir`, or declares a method (a fake implementing a port).

It cannot see a fake written as a plain function; review catches those.

## 5. Integration tests: `testdb`

- `testdb.Pool(t)` returns a `*sql.DB` on a fresh database cloned from a
  migrated template, dropped in `t.Cleanup`. Tests never see each other's
  rows.
- `testdb` starts PostgreSQL 19 with `testcontainers-go`: one container per
  package. The image tag comes from one place: the `Image` constant in
  `testkit/testdb`. `testcontainers-go` is the one third-party test
  dependency allowed (decided 2026-12-20); each repository that uses it
  records it in an ADR.
- The template is migrated with the same embedded migrations the engine
  applies on start.
- Every package that uses `testdb` has an untagged `testmain_test.go`:

  ```go
  func TestMain(m *testing.M) { os.Exit(testdb.Run(m, migrations.FS)) }
  ```

- Without Docker the tests skip. `TESTDB_REQUIRE_DOCKER=1` (set by
  `make test-integration` and CI) makes them fail instead.
- `testdb.Traced(t)` counts statements for query-count tests.

## 6. End-to-end tests: Octane

- Octane drives the running engine over a real websocket, as a charging
  station would. Nothing is faked.
- `ocpp-conformance` runs the stories against the engine and against the
  pinned CitrineOS, and records the result of each.
- Kept few: only behaviour a certification test case checks.

## 7. Beside the levels: lint, race, fuzz, benchmark

These are execution modes written inside a level's files.

| Mode | Proves | How | Owed when |
| --- | --- | --- | --- |
| Lint | Shape, boundaries, conventions | golangci-lint, `go vet`, `testlevels`, markdownlint | Always |
| Race | No data race | Every level under `-race` | Shared state, start/drain/shutdown, every serialized invariant |
| Fuzz | Input boundaries hold for any input | `FuzzX`, seeded with valid and invalid cases | Parsers of station or API input |
| Benchmark | Speed and allocations, before and after | `BenchmarkX` with `b.Loop()`, `-benchmem` | Named hot paths only |

### 7.1 Fuzz

`FuzzX` lives in a unit or functional file beside the parser it tests, one
target per parser. Seed valid and invalid inputs with `f.Add`. Assert, for
any input:

1. it never panics;
2. a rejection has the right kind (`errors.Is`) and returns the zero value;
3. what it accepts round-trips (parse, format, parse gives the same value).

Plain `go test ./...` runs every target once over its seeds and over any
crasher saved in `testdata/fuzz/`. Commit each crasher file: it becomes a
permanent regression test.

### 7.2 Race

Race is a mode, not a file or a tag: every level runs under `-race`. Shared
state needs a test that starts N goroutines on the same object at once, then
checks the result. A serialized invariant needs an integration test racing N
writers on PostgreSQL: exactly one wins, the rest fail with the right error
kind, and the database holds exactly the expected rows.

### 7.3 Benchmarks

`BenchmarkX` with `b.Loop()` in a unit or functional file, only for named hot
paths. The list:

- OCPP-J `Parse` and marshal of Call, CallResult and CallError;
- payload decode and validation of MeterValues, TransactionEvent and
  StatusNotification;
- CiString, DateTime and Decimal constructors;
- gateway frame routing to the core;
- engine handling of Heartbeat, StatusNotification and MeterValues.

A path joins the list by editing it in the pull request that benchmarks it.
Every change to a hot path runs it before and after and puts `ns/op`,
`B/op` and `allocs/op` in the pull request (`benchstat old.txt new.txt`).

## 8. Coverage

Statement coverage per package, all levels combined, enforced in CI. A
package's number counts only its own tests: test code beside the code.

| Package category | Floor |
| --- | --- |
| Primitive libraries (types, messages, OCPP-J, ocppj-ws, ocppcore, ocppapi, testkit) | 90% |
| Engine and tools (ocpp, ocpp16, ocpp201, ocpp21, ocpp-gateway, reference-csms, ocpp-conformance, octane, virtual-evse) | 70% |
| Binaries (`cmd/*`) | 50% |

An obligations registry (a table with its own test) lists every serialized
invariant with its concurrent-writer test and every growing listing with its
query-count test. It starts with the first such invariant or listing.

## 9. Running

| Command | Runs | Docker |
| --- | --- | --- |
| `make test` | Every level but bench and e2e: coverage run, then fuzz | Yes (skips without) |
| `make check` | Lint, unit, functional, integration, build: what CI runs | Yes |
| `make test-unit` | `go test -tags=unit ./...` | No |
| `make test-functional` | `go test -tags=functional ./...` | No |
| `make test-integration` | `TESTDB_REQUIRE_DOCKER=1 go test -tags=integration ./...` | Required |
| `make test-race` | `go test -race -count=1 ./...` | Optional |
| `make test-coverage` | Every level once under `-race`, held to section 8 | Required |
| `FUZZ_TIME=10s make test-fuzz` | Each fuzz target for `FUZZ_TIME` (default 5s) | No |
| `make test-bench` | Benchmarks for `BENCH_TIME` (default 1s) | No |
| `make test-scripts` | The bats tests of `scripts/*.bats` | No |
| `make test-e2e` | Octane stories (Octane and ocpp-conformance only) | Required |

CI runs the same commands. Run `make check` before pushing.

## This repository

- Category: primitive library. Coverage floor: 90% per package (Codecov
  also asks for 100% of the project and of each patch).
- Levels: unit only. No functional, integration or end-to-end tests: the
  messages have no I/O.
- Each message package holds its own tests beside the code: unit tests,
  runnable examples, and, where they apply, `fuzz_test.go`,
  `bench_test.go` and `race_test.go`. No target spans packages, so the
  module root has no test file.
- Fuzz targets (`<pkg>/fuzz_test.go`): every constructor that checks a
  chapter 6 rule or a Security Whitepaper rule, one target per message
  (`Fuzz<Message>Req`, `Fuzz<Message>Conf`).
- Race tests (`<pkg>/race_test.go`): every constructor that copies a
  pointer or a slice, every getter that returns one, and the value
  constructors that check a rule. They share `testutil.RunConcurrent`.
- Benchmarks (`<pkg>/bench_test.go`): the constructors of the hot paths in
  section 7.3 (MeterValues, StatusNotification) and the worst-case
  payloads.
- Exception: `analysis_benchmark/` keeps the scaling benchmarks that build
  messages of several packages (GetConfiguration and SendLocalList list
  sizes, a full charging session). They are unit tests with no build tag.
- `internal/testutil` (test helpers) and `scripts/` are held to no floor.
