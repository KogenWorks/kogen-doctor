#!/bin/sh
set -eu

route=$(basename "$0")

if [ "$route" = "claude" ] && [ "${1:-}" = "auth" ]; then
  if [ "${SPEC_CLAUDE_SIGNED_IN:-1}" = "0" ]; then
    printf '%s\n' '{"loggedIn":false}'
    exit 1
  fi
  provider="${SPEC_CLAUDE_PROVIDER:-firstParty}"
  method="${SPEC_CLAUDE_AUTH_METHOD:-claude.ai}"
  printf '{"loggedIn":true,"authMethod":"%s","apiProvider":"%s"}\n' "$method" "$provider"
  exit 0
fi

if [ "$route" = "agy" ] && [ "${1:-}" = "login" ]; then
  if [ "${SPEC_AGY_SIGNED_IN:-1}" = "0" ]; then
    exit 1
  fi
  exit 0
fi

log_dir="${SPEC_LOG_DIR:-}"
if [ -n "$log_dir" ]; then
  mkdir -p "$log_dir"
  count_file="$log_dir/count"
  if [ -f "$count_file" ]; then
    n=$(cat "$count_file")
  else
    n=0
  fi
  n=$((n + 1))
  printf '%s' "$n" > "$count_file"
  printf '%s\n' "$route" > "$log_dir/call-${n}.route"
  pwd > "$log_dir/call-${n}.cwd"
  printf '%s\n' "$@" > "$log_dir/call-${n}.argv"
  cat > "$log_dir/call-${n}.stdin"
else
  n=1
  cat > /dev/null
fi

mode="${SPEC_MODE:-empty}"
if [ "${SPEC_FAIL_FIRST:-0}" = "1" ] && [ "$n" -eq 1 ]; then
  mode="refused"
fi

findings_json="${SPEC_FINDINGS:-[\"F1: a.go:1 - fixture finding\"]}"
structured=""
case "$mode" in
  empty)
    structured='{"violations":[]}'
    ;;
  findings)
    structured="{\"violations\":${findings_json}}"
    ;;
  unknown_field)
    structured='{"violations":[],"extra":true}'
    ;;
  missing_violations)
    structured='{"other":[]}'
    ;;
  non_string)
    structured='{"violations":[123]}'
    ;;
  trailing_json)
    structured='{"violations":[]}{}'
    ;;
  no_submission|refused)
    structured=""
    ;;
  *)
    printf 'unknown SPEC_MODE: %s\n' "$mode" >&2
    exit 2
    ;;
esac

if [ "$route" = "claude" ]; then
  usage="${SPEC_MODEL_USAGE:-{\"stub-sonnet\":{}}}"
  if [ "$mode" = "refused" ]; then
    printf '{"type":"result","subtype":"error_during_execution","is_error":true,"result":"done","errors":["stub refused"],"modelUsage":%s}\n' "$usage"
  elif [ -n "$structured" ]; then
    printf '{"type":"result","subtype":"success","is_error":false,"result":"done","modelUsage":%s,"structured_output":%s}\n' "$usage" "$structured"
  else
    printf '{"type":"result","subtype":"success","is_error":false,"result":"done","modelUsage":%s}\n' "$usage"
  fi
  exit 0
fi

if [ "$mode" = "refused" ]; then
  printf '%s\n' '{"event":"result","result":{"status":"ERROR","conversation_id":"stub-conv"}}'
elif [ -n "$structured" ]; then
  printf '{"event":"result","result":{"status":"SUCCESS","conversation_id":"stub-conv","structured_output":%s}}\n' "$structured"
else
  printf '%s\n' '{"event":"result","result":{"status":"SUCCESS","conversation_id":"stub-conv"}}'
fi
