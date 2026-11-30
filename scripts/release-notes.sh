#!/usr/bin/env bash
set -euo pipefail

# Prints the CHANGELOG.md section of a version, for the GitHub release notes.
# A link such as [#69] is defined at the end of CHANGELOG.md, outside the
# section, so the definitions that the section uses are printed after it.

if [[ $# -ne 1 ]]; then
  echo "usage: $0 <tag-or-version>" >&2
  exit 2
fi

tag="$1"
section="$tag"

if [[ "$tag" =~ ^v0\. ]]; then
  section="$tag"
elif [[ "$tag" =~ ^v[0-9] ]]; then
  section="${tag#v}"
fi

if [[ ! -f CHANGELOG.md ]]; then
  echo "CHANGELOG.md not found" >&2
  exit 1
fi

awk -v section="$section" '
  # First pass: keep the reference definitions, such as "[#69]: https://...".
  NR == FNR {
    if (match($0, /^\[[^]]+\]: /)) {
      label = substr($0, 1, RLENGTH - 2)
      definition[label] = $0
    }
    next
  }
  # Second pass: print the section and remember the labels it uses.
  $0 ~ "^## \\[" section "\\]" {
    in_section = 1
    printed = 1
  }
  in_section && $0 ~ "^## \\[" && $0 !~ "^## \\[" section "\\]" {
    in_section = 0
  }
  in_section && $0 !~ /^\[[^]]+\]: / {
    print
    line = $0
    while (match(line, /\[[^]]+\]/)) {
      used[substr(line, RSTART, RLENGTH)] = 1
      line = substr(line, RSTART + RLENGTH)
    }
  }
  END {
    if (printed == 0) {
      exit 1
    }
    first = 1
    for (label in used) {
      if (label in definition) {
        if (first) {
          print ""
          first = 0
        }
        print definition[label] | "sort -V"
      }
    }
    close("sort -V")
  }
' CHANGELOG.md CHANGELOG.md
