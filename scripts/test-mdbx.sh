#!/usr/bin/env bash
set -euo pipefail

mode="${1:-test}"
data_dir="${GRESSUS_DATA_DIR:-data/mdbx}"

if command -v clang >/dev/null 2>&1; then
  cc_bin="clang"
  cxx_bin="clang++"
elif command -v gcc >/dev/null 2>&1; then
  cc_bin="gcc"
  cxx_bin="g++"
else
  echo "clang or gcc is required to build the MDBX adapter" >&2
  exit 1
fi

export CC="${CC:-$cc_bin}"
export CXX="${CXX:-$cxx_bin}"
export CGO_ENABLED=1
export GRESSUS_DATA_DIR="$data_dir"

echo "Using CC=$CC"
echo "Using CXX=$CXX"
echo "Using GRESSUS_DATA_DIR=$GRESSUS_DATA_DIR"

case "$mode" in
  test)
    go test ./...
    go run ./cmd/gressus >/dev/null
    ;;
  run)
    go run ./cmd/gressus
    ;;
  *)
    echo "usage: scripts/test-mdbx.sh [test|run]" >&2
    exit 1
    ;;
esac
