#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
INPUT="$SCRIPT_DIR/openapi.yml"
OUTPUT="$SCRIPT_DIR/index.html"

npx --yes @redocly/cli build-docs "$INPUT" --output "$OUTPUT"