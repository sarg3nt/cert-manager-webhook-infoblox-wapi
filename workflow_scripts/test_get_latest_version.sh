#!/bin/bash
# Tests select_latest_version from get_latest_version.sh. Run locally or in CI:
#   bash workflow_scripts/test_get_latest_version.sh

set -euo pipefail

# shellcheck source=workflow_scripts/get_latest_version.sh
source "$(dirname "${BASH_SOURCE[0]}")/get_latest_version.sh"

failures=0

check() {
  local name=$1 want=$2 input=$3 got
  got=$(printf '%s' "$input" | select_latest_version)
  if [[ "$got" == "$want" ]]; then
    echo "ok   $name"
  else
    echo "FAIL $name: want '$want', got '$got'"
    failures=$((failures + 1))
  fi
}

check "pre-release tags are ignored" "v4.0.0" \
  $'v4.0.0-rc.2\nv4.0.0-rc.1\nv4.0.0\nv3.0.11\n'

check "patch compared numerically" "v4.0.10" \
  $'v4.0.9\nv4.0.10\nv4.0.2\n'

check "minor and major compared numerically" "v10.2.0" \
  $'v9.10.0\nv10.2.0\nv10.10.0-rc.1\nv2.99.99\n'

check "chart and other tags are ignored" "v3.0.11" \
  $'cert-manager-webhook-infoblox-wapi-4.0.0\nv3.0.11\nlatest\nv4\nv4.0\n'

check "only pre-releases gives nothing" "" \
  $'v5.0.0-rc.1\nv5.0.0-beta\n'

check "empty input gives nothing" "" ""

if ((failures > 0)); then
  echo "$failures test(s) failed"
  exit 1
fi
echo "all tests passed"
