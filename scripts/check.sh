#!/usr/bin/env bash
set -euo pipefail
imports=$(go list -f '{{range .Imports}}{{println .}}{{end}}' ./internal/domain/...)
for dep in $imports; do
  case "$dep" in
    aadn/internal/domain/*|bytes|crypto/rand|crypto/sha256|encoding/hex|encoding/json|errors|fmt|regexp|sort|strings|time|unicode|unicode/utf8) ;;
    *) echo "Unexpected domain dependency $dep" >&2; exit 1 ;;
  esac
done
deps=$(go list -deps ./cmd/...)
if grep -E "^(net($|/)|os/exec$)" <<<"$deps" | grep -Ev "^net/(netip|url)$"; then exit 1; fi
