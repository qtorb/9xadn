#!/usr/bin/env bash
set -euo pipefail
test "$(id -u)" -ne 0
python3 -I scripts/acceptance.py
