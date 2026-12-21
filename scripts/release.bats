#!/usr/bin/env bats
#
# Tests of release.sh. Each test runs the script in a temporary clone with
# a local bare repository as origin. gh, go, make and gpg are fakes on
# PATH, so no test reaches GitHub, runs the real quality gates or needs a
# signing key. The fakes write what they were asked to do to ${LOG}.

setup() {
  export LOG="${BATS_TEST_TMPDIR}/log"
  export STATE="${BATS_TEST_TMPDIR}/state"
  FAKEBIN="${BATS_TEST_TMPDIR}/fakebin"
  ORIGIN="${BATS_TEST_TMPDIR}/origin.git"
  REPO="${BATS_TEST_TMPDIR}/repo"
  mkdir -p "${FAKEBIN}" "${STATE}"
  : > "${LOG}"

  # gh: "release view" succeeds when ${STATE}/release exists, or from the
  # call number in ${STATE}/view-ok-from on. "release create" is logged
  # with the notes it was given.
  cat > "${FAKEBIN}/gh" <<'EOF'
#!/usr/bin/env bash
echo "gh $*" >> "${LOG}"
if [[ "$1 $2" == "release view" ]]; then
  calls="$(cat "${STATE}/view-calls" 2>/dev/null || echo 0)"
  calls=$((calls + 1))
  echo "${calls}" > "${STATE}/view-calls"
  if [[ -e "${STATE}/release" ]]; then
    exit 0
  fi
  if [[ -e "${STATE}/view-ok-from" ]] && ((calls >= $(cat "${STATE}/view-ok-from"))); then
    exit 0
  fi
  exit 1
fi
if [[ "$1 $2" == "release create" ]]; then
  while [[ $# -gt 0 ]]; do
    if [[ "$1" == "--notes-file" ]]; then
      cp "$2" "${STATE}/notes"
    fi
    shift
  done
fi
exit 0
EOF

  # go: release.sh does not call it; the fake keeps the real one away.
  cat > "${FAKEBIN}/go" <<'EOF'
#!/usr/bin/env bash
echo "go $*" >> "${LOG}"
echo "github.com/evcorehq/demo"
EOF

  # make: logs its targets and fails when ${STATE}/make-fails exists.
  cat > "${FAKEBIN}/make" <<'EOF'
#!/usr/bin/env bash
echo "make $*" >> "${LOG}"
if [[ -e "${STATE}/make-fails" ]]; then
  exit 2
fi
exit 0
EOF

  # gpg: answers git tag -s with a made-up signature.
  cat > "${FAKEBIN}/gpg" <<'EOF'
#!/usr/bin/env bash
echo "gpg sign" >> "${LOG}"
cat > /dev/null
echo "[GNUPG:] SIG_CREATED D 1 8 00 0 0000000000000000000000000000000000000000" >&2
printf -- '-----BEGIN PGP SIGNATURE-----\n\nfake\n-----END PGP SIGNATURE-----\n'
EOF
  chmod +x "${FAKEBIN}"/*
  export PATH="${FAKEBIN}:${PATH}"

  # Keep the user's and the system's Git settings out of the tests.
  export GIT_CONFIG_GLOBAL="${BATS_TEST_TMPDIR}/gitconfig"
  export GIT_CONFIG_NOSYSTEM=1
  git config --global user.name "Test"
  git config --global user.email "test@example.com"
  git config --global user.signingkey "test@example.com"
  git config --global gpg.program "${FAKEBIN}/gpg"
  git config --global init.defaultBranch main
  git config --global commit.gpgsign false

  git init --quiet --bare "${ORIGIN}"
  git init --quiet "${REPO}"
  cd "${REPO}"
  mkdir scripts
  cp "${BATS_TEST_DIRNAME}/release.sh" "${BATS_TEST_DIRNAME}/release-notes.sh" scripts/
  cat > CHANGELOG.md <<'EOF'
# Changelog

## [Unreleased]

## [1.2.0] - 2026-02-01

- Add B. ([#7])

[#7]: https://example.com/pull/7
EOF
  git add .
  git commit --quiet -m "chore: first commit"
  git remote add origin "${ORIGIN}"
  git push --quiet origin main
}

# release runs the script the way a person does, from the repository root.
release() {
  run bash scripts/release.sh "$@"
}

@test "no argument prints the usage and exits 2" {
  release
  [ "${status}" -eq 2 ]
  [[ "${output}" == *"usage: scripts/release.sh vX.Y.Z"* ]]
}

@test "three arguments exit 2" {
  release v1.2.0 message extra
  [ "${status}" -eq 2 ]
}

@test "a tag that is not vX.Y.Z exits 2" {
  for tag in 1.2.0 v1.2 v1.2.0-rc1 vX.Y.Z; do
    release "${tag}"
    [ "${status}" -eq 2 ]
    [[ "${output}" == *"invalid tag '${tag}'"* ]]
  done
}

@test "an unstaged change stops the release" {
  echo change >> CHANGELOG.md
  release v1.2.0
  [ "${status}" -eq 1 ]
  [[ "${output}" == *"working tree is not clean"* ]]
}

@test "a staged change stops the release" {
  echo change >> CHANGELOG.md
  git add CHANGELOG.md
  release v1.2.0
  [ "${status}" -eq 1 ]
  [[ "${output}" == *"working tree is not clean"* ]]
}

@test "a branch other than main stops the release" {
  git checkout --quiet -b feature/x
  release v1.2.0
  [ "${status}" -eq 1 ]
  [[ "${output}" == *"must be run from branch 'main' (current: feature/x)"* ]]
}

@test "a missing origin/main stops the release" {
  git remote remove origin
  git init --quiet --bare "${BATS_TEST_TMPDIR}/empty.git"
  git remote add origin "${BATS_TEST_TMPDIR}/empty.git"
  release v1.2.0
  [ "${status}" -eq 1 ]
  [[ "${output}" == *"origin/main not found"* ]]
}

@test "a commit that is not on origin/main stops the release" {
  git commit --quiet --allow-empty -m "chore: not pushed"
  release v1.2.0
  [ "${status}" -eq 1 ]
  [[ "${output}" == *"main is not up-to-date with origin/main"* ]]
}

@test "a tag that exists locally stops the release" {
  git tag v1.2.0
  release v1.2.0
  [ "${status}" -eq 1 ]
  [[ "${output}" == *"already exists locally"* ]]
}

@test "a tag that exists on origin stops the release" {
  # The script fetches the tags first, so the tag is then local too.
  git -C "${ORIGIN}" tag v1.2.0 main
  release v1.2.0
  [ "${status}" -eq 1 ]
  [[ "${output}" == *"already exists"* ]]
}

@test "an existing GitHub release stops the release" {
  : > "${STATE}/release"
  release v1.2.0
  [ "${status}" -eq 1 ]
  [[ "${output}" == *"GitHub release 'v1.2.0' already exists"* ]]
  [ -z "$(git tag --list)" ]
}

@test "a version with no CHANGELOG.md section stops the release" {
  release v3.0.0
  [ "${status}" -eq 1 ]
  [[ "${output}" == *"CHANGELOG.md section for 'v3.0.0' not found"* ]]
  run grep -q '^make' "${LOG}"
  [ "${status}" -ne 0 ]
}

@test "failing quality gates stop the release before the tag" {
  : > "${STATE}/make-fails"
  release v1.2.0
  [ "${status}" -ne 0 ]
  [ -z "$(git tag --list)" ]
  [ -z "$(git -C "${ORIGIN}" tag --list)" ]
  run grep -q '^gh release create' "${LOG}"
  [ "${status}" -ne 0 ]
}

@test "a release runs the quality gates, signs and pushes the tag, and publishes the notes" {
  release v1.2.0
  [ "${status}" -eq 0 ]
  [[ "${output}" == *"done: released v1.2.0"* ]]
  grep -qx 'make check test' "${LOG}"
  grep -qx 'gpg sign' "${LOG}"
  [ "$(git cat-file -t v1.2.0)" = "tag" ]
  [ "$(git -C "${ORIGIN}" cat-file -t v1.2.0)" = "tag" ]
  [ "$(git tag --list --format='%(contents:subject)' v1.2.0)" = "Release v1.2.0" ]
  grep -q '^gh release create v1.2.0 --title v1.2.0 --notes-file .* --verify-tag$' "${LOG}"
  grep -qx -- '- Add B. (\[#7\])' "${STATE}/notes"
  grep -qxF '[#7]: https://example.com/pull/7' "${STATE}/notes"
}

@test "the second argument is the tag message" {
  release v1.2.0 "Second release"
  [ "${status}" -eq 0 ]
  [ "$(git tag --list --format='%(contents:subject)' v1.2.0)" = "Second release" ]
}

@test "the notes file is named after the repository and removed at the end" {
  release v1.2.0
  [ "${status}" -eq 0 ]
  notes="$(sed -n 's/^gh release create .* --notes-file \([^ ]*\) .*$/\1/p' "${LOG}")"
  [[ "$(basename "${notes}")" == ocpp16messages-release-notes.* ]]
  [ ! -e "${notes}" ]
}

@test "a release that the Release workflow already created is left as it is" {
  # The first view, before the tag, finds nothing; the second finds the
  # release that the workflow made after the tag push.
  echo 2 > "${STATE}/view-ok-from"
  release v1.2.0
  [ "${status}" -eq 0 ]
  [[ "${output}" == *"was created by the Release workflow"* ]]
  [ "$(git -C "${ORIGIN}" cat-file -t v1.2.0)" = "tag" ]
  run grep -q '^gh release create' "${LOG}"
  [ "${status}" -ne 0 ]
}
