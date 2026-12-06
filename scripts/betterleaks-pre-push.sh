#!/usr/bin/env bash
# Scans the commit range being pushed for secrets.
# pre-commit sets PRE_COMMIT_FROM_REF / PRE_COMMIT_TO_REF for pre-push hooks.
set -euo pipefail

zero="0000000000000000000000000000000000000000"
from="${PRE_COMMIT_FROM_REF:-$zero}"
to="${PRE_COMMIT_TO_REF:-$zero}"

# Branch/tag deletion or unresolvable range: nothing to scan.
if [[ "$to" == "$zero" || -z "$to" ]]; then
  exit 0
fi

# New ref: fall back to commits not yet on any remote-tracking branch.
if [[ "$from" == "$zero" || -z "$from" ]]; then
  exec betterleaks git . --log-opts "$to --not --remotes=origin" --no-banner
fi

exec betterleaks git . --log-opts "$from..$to" --no-banner
