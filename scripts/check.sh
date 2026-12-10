#!/bin/sh

work=${TMPDIR:-/tmp}/kogen-check.$$
(umask 077 && mkdir "$work") || exit 1
trap 'rm -rf "$work"' 0
trap 'exit 1' HUP INT TERM

: > "$work/summary"
status=0
exec 3< "$1" || exit 1
while IFS= read -r command <&3 || [ -n "$command" ]; do
    if sh -c "$command" </dev/null > "$work/output" 2>&1; then
        printf 'PASS %s\n' "$command" >> "$work/summary"
    else
        status=1
        printf '== FAIL %s\n' "$command"
        cat "$work/output"
        printf '\n'
        printf 'FAIL %s\n' "$command" >> "$work/summary"
    fi
done

printf 'check summary:\n'
cat "$work/summary"
exit "$status"
