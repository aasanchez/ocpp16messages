#!/usr/bin/env bats
#
# Tests of release-notes.sh, which prints the CHANGELOG.md section of a
# version. Each test runs in a temporary folder with its own CHANGELOG.md.

setup() {
  SCRIPT="${BATS_TEST_DIRNAME}/release-notes.sh"
  cd "${BATS_TEST_TMPDIR}"
  cat > CHANGELOG.md <<'EOF'
# Changelog

## [Unreleased]

- Not released yet. ([#9])

## [1.2.0] - 2026-02-01

### Features

- Add B. ([#7])
- Add C. ([#10], [#8])

## [1.1.0] - 2026-01-01

- Add A. ([#5])
- A link with no definition. ([#99])

## [v0.3.0] - 2025-12-01

- First draft.

[#5]: https://example.com/pull/5
[#7]: https://example.com/pull/7
[#8]: https://example.com/pull/8
[#9]: https://example.com/pull/9
[#10]: https://example.com/pull/10
EOF
}

@test "no argument prints the usage and exits 2" {
  run bash "${SCRIPT}"
  [ "${status}" -eq 2 ]
  [[ "${output}" == *"usage:"* ]]
}

@test "two arguments exit 2" {
  run bash "${SCRIPT}" v1.2.0 extra
  [ "${status}" -eq 2 ]
}

@test "a missing CHANGELOG.md exits 1" {
  rm CHANGELOG.md
  run bash "${SCRIPT}" v1.2.0
  [ "${status}" -eq 1 ]
  [[ "${output}" == *"CHANGELOG.md not found"* ]]
}

@test "a version with no section exits 1 and prints nothing" {
  run bash "${SCRIPT}" v9.9.9
  [ "${status}" -eq 1 ]
  [ -z "${output}" ]
}

@test "a tag vX.Y.Z finds the section [X.Y.Z]" {
  run bash "${SCRIPT}" v1.2.0
  [ "${status}" -eq 0 ]
  [ "${lines[0]}" = "## [1.2.0] - 2026-02-01" ]
  [[ "${output}" == *"- Add B. ([#7])"* ]]
}

@test "a version without the v finds its section too" {
  run bash "${SCRIPT}" 1.2.0
  [ "${status}" -eq 0 ]
  [ "${lines[0]}" = "## [1.2.0] - 2026-02-01" ]
}

@test "a v0 tag finds the section that keeps the v" {
  run bash "${SCRIPT}" v0.3.0
  [ "${status}" -eq 0 ]
  [ "${lines[0]}" = "## [v0.3.0] - 2025-12-01" ]
  [[ "${output}" == *"- First draft."* ]]
}

@test "the section stops at the next version" {
  run bash "${SCRIPT}" v1.2.0
  [ "${status}" -eq 0 ]
  [[ "${output}" != *"Add A."* ]]
  [[ "${output}" != *"Not released yet."* ]]
}

@test "the link definitions that the section uses follow it, in version order" {
  run bash "${SCRIPT}" v1.2.0
  [ "${status}" -eq 0 ]
  count="${#lines[@]}"
  [ "${lines[count - 3]}" = "[#7]: https://example.com/pull/7" ]
  [ "${lines[count - 2]}" = "[#8]: https://example.com/pull/8" ]
  [ "${lines[count - 1]}" = "[#10]: https://example.com/pull/10" ]
}

@test "link definitions of other sections are left out" {
  run bash "${SCRIPT}" v1.2.0
  [ "${status}" -eq 0 ]
  [[ "${output}" != *"[#5]: "* ]]
  [[ "${output}" != *"[#9]: "* ]]
}

@test "a link with no definition adds no line" {
  run bash "${SCRIPT}" v1.1.0
  [ "${status}" -eq 0 ]
  [[ "${output}" == *"[#5]: https://example.com/pull/5"* ]]
  [[ "${output}" != *"[#99]: "* ]]
}

@test "a section with no link prints no definition" {
  run bash "${SCRIPT}" v0.3.0
  [ "${status}" -eq 0 ]
  [[ "${output}" != *"]: https://"* ]]
}

@test "the last section does not print the definitions as its text" {
  run bash "${SCRIPT}" v0.3.0
  [ "${status}" -eq 0 ]
  [[ "${output}" != *"[#5]"* ]]
}
