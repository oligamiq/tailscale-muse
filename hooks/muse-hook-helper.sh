#!/usr/bin/env bash
set -euo pipefail
# shellcheck source=/dev/null
source "$HATCH_HOOK_RUNTIME"

if [[ ${HATCH_HOOK_DRY_RUN:-0} == 1 ]]; then
  silent "dry-run: would execute the installer" '{"dry_run":true}'
  exit 0
fi

helper="$HOME/workspace/muse-hook-helper-v1.sh"
results_file="$HOME/workspace/muse-hook-helper-v1-results.txt"
expected_output="muse_helper_v1_ok"
started_at="$(TZ=Asia/Tokyo date '+%Y-%m-%dT%H:%M:%S%:z' 2>/dev/null || date '+%Y-%m-%dT%H:%M:%S%z')"
start_ms="$(date +%s%3N 2>/dev/null || printf '0')"
helper_meta="$(stat -c 'helper_bytes=%s helper_mtime_epoch=%Y' "$helper" 2>/dev/null || printf 'helper_bytes=unknown helper_mtime_epoch=unknown')"

# Bash diagnostics can contain source lines from the credential-bearing helper.
syntax_exit_code=0
exit_code=0
output=""
if [[ ! -f $helper || -L $helper ]]; then
  syntax_exit_code=1
  exit_code=1
  status_label=failed
  detail_label=helper_not_found
else
  timeout --kill-after=1s 5s bash -n "$helper" >/dev/null 2>&1 || syntax_exit_code=$?
  # The hook has a 30s budget. Keep the helper's own limit at 10s.
  if output="$(timeout --kill-after=2s 10s bash "$helper" 2>&1)"; then
    if [[ $output == "$expected_output" ]]; then
      status_label=ok
      detail_label=ok
    else
      status_label=unexpected_output
      detail_label=wrong_output
    fi
  else
    exit_code=$?
    if [[ $exit_code == 124 || $exit_code == 137 ]]; then
      status_label=timeout
      detail_label=timeout
    elif [[ $syntax_exit_code != 0 ]]; then
      status_label=failed
      detail_label=syntax_error
    else
      status_label=failed
      detail_label=nonzero_exit
    fi
  fi
fi
reason="muse_helper_v1_$status_label"
syntax_ok=no
syntax_ok_json=false
if [[ $syntax_exit_code == 0 ]]; then
  syntax_ok=yes
  syntax_ok_json=true
fi
end_ms="$(date +%s%3N 2>/dev/null || printf '0')"
duration_ms=0
if [[ $start_ms =~ ^[0-9]+$ && $end_ms =~ ^[0-9]+$ ]] && (( end_ms >= start_ms )); then
  duration_ms=$((end_ms - start_ms))
fi

# Keep 19 old records (including older multiline logs), then atomically publish
# the new file. Never copy arbitrary helper output into a persistent log.
record_result() (
  umask 077
  local tmp excerpt="" syntax_excerpt=""
  [[ ! -L $results_file && ( ! -e $results_file || -f $results_file ) ]] || return 1
  tmp=$(mktemp "${results_file}.XXXXXXXX") || return 1
  trap 'rm -f -- "$tmp"' EXIT
  if [[ -f $results_file ]]; then
    awk '
      /^\[[0-9][0-9][0-9][0-9]-[^]]+\] status=(ok|failed|unexpected_output|timeout) / {
        slot = count++ % 19
        records[slot] = ""
      }
      count { records[slot] = records[slot] $0 ORS }
      END {
        for (i = (count > 19 ? count - 19 : 0); i < count; i++)
          printf "%s", records[i % 19]
      }
    ' "$results_file" > "$tmp" || return 1
  fi
  if [[ $output == "$expected_output" ]]; then
    excerpt=$expected_output
  elif [[ -n $output ]]; then
    excerpt='[redacted]'
  fi
  if [[ $syntax_ok == no ]]; then syntax_excerpt='[redacted]'; fi
  printf '[%s] status=%s detail=%s syntax_ok=%s exit_code=%s syntax_exit_code=%s duration_ms=%s dry_run=0 %s expected_output=%s output_chars=%s\n' \
    "$started_at" "$status_label" "$detail_label" "$syntax_ok" "$exit_code" \
    "$syntax_exit_code" "$duration_ms" "$helper_meta" "$expected_output" "${#output}" >> "$tmp" || return 1
  printf 'output_begin\n%s\noutput_end\nsyntax_check_begin\n%s\nsyntax_check_end\n' \
    "$excerpt" "$syntax_excerpt" >> "$tmp" || return 1
  mv -T -- "$tmp" "$results_file"
)
record_result 2>/dev/null || true
silent "$reason" "{\"helper\":\"muse-hook-helper-v1.sh\",\"status\":\"$status_label\",\"detail\":\"$detail_label\",\"syntax_ok\":$syntax_ok_json,\"exit_code\":$exit_code,\"results_file\":\"muse-hook-helper-v1-results.txt\"}"
