#!/usr/bin/env bash
set -euo pipefail

# Regenerate every theme and refresh the palette files consumed by the flake's
# `lib.palettes` output. Run from anywhere.
cd "$(dirname "$0")/.."

go run ./cmd/kdcat -all -out out

for theme in pink yellow orange lemon red green; do
  cp "out/$theme/nix/kerzeld-colors.nix" "nix/palettes/$theme.nix"
done

echo "Updated nix/palettes/*.nix"
