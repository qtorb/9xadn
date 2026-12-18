#!/usr/bin/env bash
# Ensure a broken synthetic fixture makes the actual E2E target fail.
set -euo pipefail
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cp -R Makefile scripts testdata taxonomy bin "$tmp/"
cd "$tmp"
cp testdata/synthetic/invalid.json testdata/synthetic/inventory.json
if make e2e >negative.log 2>&1; then
  echo 'Broken fixture passed E2E' >&2
  exit 1
fi
grep -F "RuntimeError: ('observe', 2," negative.log
