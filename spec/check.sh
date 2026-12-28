#!/bin/sh
set -eu

repo_root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
key=$(printf '%s' "$repo_root" | cksum | awk '{print $1 "-" $2}')
tmp_base="${TMPDIR:-}"
if [ -z "$tmp_base" ]; then
  tmp_base=$(go env GOTMPDIR)
fi
if [ -z "$tmp_base" ]; then
  tmp_base=$(mktemp -d)
  trap 'rm -rf "$tmp_base"' EXIT
fi
out_dir="${tmp_base%/}/kogen-doctor-spec-${key}"
mkdir -p "$out_dir"

(
  cd "$repo_root"
  go vet -tags spec ./spec
  go build -trimpath -buildvcs=false -o "$out_dir/kogen-doctor" .
  go test -c -tags spec -trimpath -buildvcs=false -o "$out_dir/spec.test" ./spec
)

SPEC_DOCTOR_BIN="$out_dir/kogen-doctor" \
SPEC_ROOT="$repo_root" \
"$out_dir/spec.test" -test.v
