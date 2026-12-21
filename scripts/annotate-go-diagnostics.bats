#!/usr/bin/env bats
#
# Tests of annotate-go-diagnostics.sh, which turns lint and vet output on
# stdin into GitHub annotations.

setup() {
  SCRIPT="${BATS_TEST_DIRNAME}/annotate-go-diagnostics.sh"
}

@test "file, line and column become an annotation with all three" {
  run bash "${SCRIPT}" error <<<"pkg/a.go:12:5: unused variable x"
  [ "${status}" -eq 0 ]
  [ "${output}" = "::error file=pkg/a.go,line=12,col=5::unused variable x" ]
}

@test "file and line without a column become an annotation without col" {
  run bash "${SCRIPT}" error <<<"pkg/a.go:12: unused variable x"
  [ "${status}" -eq 0 ]
  [ "${output}" = "::error file=pkg/a.go,line=12::unused variable x" ]
}

@test "a line with no position becomes a plain annotation" {
  run bash "${SCRIPT}" error <<<"# example.com/pkg"
  [ "${status}" -eq 0 ]
  [ "${output}" = "::error::# example.com/pkg" ]
}

@test "the level defaults to error" {
  run bash "${SCRIPT}" <<<"a.go:1:1: bad"
  [ "${status}" -eq 0 ]
  [ "${output}" = "::error file=a.go,line=1,col=1::bad" ]
}

@test "the level is the first argument" {
  run bash "${SCRIPT}" warning <<<"a.go:1:1: bad"
  [ "${status}" -eq 0 ]
  [ "${output}" = "::warning file=a.go,line=1,col=1::bad" ]
}

@test "empty lines are left out" {
  run bash "${SCRIPT}" error <<<$'a.go:1:1: one\n\nb.go:2: two'
  [ "${status}" -eq 0 ]
  [ "${#lines[@]}" -eq 2 ]
  [ "${lines[0]}" = "::error file=a.go,line=1,col=1::one" ]
  [ "${lines[1]}" = "::error file=b.go,line=2::two" ]
}

@test "no input prints nothing" {
  run bash "${SCRIPT}" error </dev/null
  [ "${status}" -eq 0 ]
  [ -z "${output}" ]
}

@test "a percent sign in the message is encoded" {
  run bash "${SCRIPT}" error <<<"a.go:1:1: 100% wrong"
  [ "${status}" -eq 0 ]
  [ "${output}" = "::error file=a.go,line=1,col=1::100%25 wrong" ]
}

@test "a percent sign in a line with no position is encoded" {
  run bash "${SCRIPT}" error <<<"coverage 50%"
  [ "${status}" -eq 0 ]
  [ "${output}" = "::error::coverage 50%25" ]
}

@test "a carriage return is encoded" {
  run bash "${SCRIPT}" error <<<$'a.go:1:1: bad\r'
  [ "${status}" -eq 0 ]
  [ "${output}" = "::error file=a.go,line=1,col=1::bad%0D" ]
}

@test "a colon later in the message stays in the message" {
  run bash "${SCRIPT}" error <<<"a.go:3:7: got: want"
  [ "${status}" -eq 0 ]
  [ "${output}" = "::error file=a.go,line=3,col=7::got: want" ]
}
