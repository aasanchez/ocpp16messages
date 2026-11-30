# AGENTS.md

This file is for people and coding agents who change `ocpp16messages`. It
lists the tools you need, the commands to run and the rules of the project.
[CONTRIBUTING.md](CONTRIBUTING.md) explains the pull request process.

## What this package is

`ocpp16messages` holds the messages of chapter 6 (Messages) of OCPP 1.6
Edition 2, with errata v4.0: one package for each operation, with its `.req`
and `.conf` message and the rules of their fields, for example
`connectorId >= 0`. It holds nothing else:

- The types of chapter 7 (Types), such as `CiString20Type`, `IdToken` and
  `ChargingProfile`, and their rules belong to
  [`ocpp16types`](https://github.com/aasanchez/ocpp16types). Do not check a
  chapter 7 rule again here.
- JSON encoding, schemas, `CallError` and other transport rules belong to the
  OCPP-J (1.6J) library.

## Prerequisites

- Go 1.26 or later (the minimum in `go.mod`).
- `make` and `git`.
- For `make lint`: [golangci-lint](https://golangci-lint.run/) v2.15.0 (the
  version that CI pins). It runs staticcheck, so staticcheck needs no install
  of its own.
- For `make format`: [gci](https://github.com/daixiang0/gci) and
  [ripgrep](https://github.com/BurntSushi/ripgrep) (`rg`).

## Commands

The `Makefile` is the same in `ocpp16types` and `ocpp16messages`.

| Command | What it does |
| --- | --- |
| `make test` | Unit tests with coverage (target: 100%) |
| `make test-example` | The `Example` functions |
| `make test-race` | All tests with the race detector (build tag `race`) |
| `make test-fuzz` | Fuzzers in `./tests_fuzz` (build tag `fuzz`) |
| `make test-bench` | Benchmarks in `./tests_benchmark` (build tag `bench`), saved to `reports/bench.txt` |
| `make test-all` | Lint and every test suite, as before a release |
| `make lint` | golangci-lint and go vet, with the race, fuzz and bench build tags; go vet also with `GOARCH=386`. It fails on any finding |
| `make format` | Format the code |
| `make api-diff` | Exported API changes compared with `origin/main` |
| `make release-check` | Exported API changes since the latest release, and the suggested next version |

## Rules

- **Spec first.** Every rule cites its section of OCPP 1.6 Edition 2 or its
  errata item. When the code and the spec differ, the spec wins. The spec
  source is the repository `aasanchez/ocpp.md` (`OCPP16.md`, chapter 6).
- **Minimal API.** Export only what the spec needs. Weigh every new exported
  name.
- **Report, do not decide.** Constructors return errors. The package never
  panics, logs or exits.
- **Definition of done.** A change updates the tests, examples, godoc,
  doc.go, README and, for an API or rule change, a line under `Unreleased` in
  CHANGELOG.md, in the same pull request.
- **Branches** follow [Conventional Branch](https://conventionalbranch.org/):
  `feature/`, `bugfix/`, `hotfix/`, `release/` or `chore/`, then a short
  description in lower case with hyphens.
- **No AI attribution** in commits, pull requests, issues, reviews or code
  comments.
- **Plain language** (ISO 24495-1) in docs, godoc and error text.
