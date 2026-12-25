#!/bin/sh
set -eu
cache_dir="${TMPDIR:-/tmp}/kogen-doctor-spec-$(pwd | cksum | awk '{print $1}')"
mkdir -p "$cache_dir"
GOFLAGS=-trimpath go vet -tags spec ./spec
GOFLAGS=-trimpath go build -buildvcs=false -o "$cache_dir/kogen-doctor" .
GOFLAGS=-trimpath go test -c -vet=off -buildvcs=false -tags spec -o "$cache_dir/spec.test" ./spec
(cd spec && KOGEN_DOCTOR_SPEC_BIN="$cache_dir/kogen-doctor" "$cache_dir/spec.test" -test.count=1)
