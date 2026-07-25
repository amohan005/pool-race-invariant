#!/bin/bash
# Reference solution: replace the buggy pool.go with the fixed version.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cp "$SCRIPT_DIR/pool_fixed.go" /app/pool.go
