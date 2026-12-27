#!/bin/sh
set -u

app_dir="${CREATORBE_DIR:-/home/creatorb}"
binary="${CREATORBE_BIN:-$app_dir/creatorbe.com}"
addr="${CREATORBE_ADDR:-127.0.0.1:8899}"
base_url="${CREATORBE_BASE_URL:-https://creatorbe.com}"
log_file="${CREATORBE_LOG:-$app_dir/creatorbe.log}"
pid_file="${CREATORBE_PID_FILE:-$app_dir/creatorbe.pid}"
supervisor_pid_file="${CREATORBE_SUPERVISOR_PID_FILE:-$app_dir/creatorbe-supervisor.pid}"
run_lock="${CREATORBE_RUN_LOCK:-$app_dir/creatorbe-supervisor.lock}"
interval="${CREATORBE_INTERVAL:-10}"
health_timeout="${CREATORBE_HEALTH_TIMEOUT:-5}"
start_grace="${CREATORBE_START_GRACE:-8}"
fail_threshold="${CREATORBE_FAIL_THRESHOLD:-3}"
max_backoff="${CREATORBE_MAX_BACKOFF:-300}"

log_line() {
  printf '%s supervisor: %s\n' "$(date '+%Y-%m-%d %H:%M:%S')" "$*" >>"$log_file"
}

for fd in 3 4 5 6 7 8 9 10 11 12 13 14 15 16 17 18 19 20; do
  eval "exec $fd>&-" 2>/dev/null
done

exec 9>"$run_lock"
if ! flock -n 9; then
  log_line "run lock $run_lock is held, another supervisor is active"
  exit 0
fi
printf '%s' "$$" >"$supervisor_pid_file"

child_pid=""
fail_count=0
backoff=0

health_ok() {
  curl -fsS -m "$health_timeout" "http://$addr/healthz" >/dev/null 2>&1
}

cmdline_of() {
  tr '\0' ' ' <"/proc/$1/cmdline" 2>/dev/null
}

process_alive() {
  kill -0 "$1" 2>/dev/null || return 1
  state="$(awk '/^State:/ {print $2; exit}' "/proc/$1/status" 2>/dev/null)"
  [ "$state" = "Z" ] && return 1
  return 0
}

is_instance() {
  candidate="$1"
  [ -n "$candidate" ] || return 1
  kill -0 "$candidate" 2>/dev/null || return 1
  exe="$(readlink "/proc/$candidate/exe" 2>/dev/null)" || return 1
  exe="${exe% (deleted)}"
  [ "$exe" = "$binary" ] || return 1
  case "$(cmdline_of "$candidate")" in
    *"-addr $addr"*) return 0 ;;
  esac
  return 1
}

find_instance() {
  for entry in /proc/[0-9]*; do
    candidate="${entry#/proc/}"
    [ "$candidate" = "$$" ] && continue
    if is_instance "$candidate"; then
      printf '%s' "$candidate"
      return 0
    fi
  done
  return 1
}

stop_instance() {
  target="$1"
  [ -n "$target" ] || return 0
  kill "$target" 2>/dev/null
  waited=0
  while [ "$waited" -lt 10 ]; do
    process_alive "$target" || break
    sleep 1
    waited=$((waited + 1))
  done
  kill -9 "$target" 2>/dev/null
  log_line "instance pid $target stopped"
}

start_instance() {
  if [ ! -x "$binary" ]; then
    log_line "binary missing or not executable: $binary"
    return 1
  fi
  cd "$app_dir" || {
    log_line "cannot enter $app_dir"
    return 1
  }
  "$binary" -addr "$addr" -base-url "$base_url" >>"$log_file" 2>&1 </dev/null 9>&- &
  child_pid=$!
  printf '%s' "$child_pid" >"$pid_file"
  log_line "instance pid $child_pid started on $addr"
  waited=0
  while [ "$waited" -lt "$start_grace" ]; do
    if health_ok; then
      log_line "instance pid $child_pid healthy"
      backoff=0
      return 0
    fi
    kill -0 "$child_pid" 2>/dev/null || break
    sleep 1
    waited=$((waited + 1))
  done
  log_line "instance pid $child_pid not healthy within ${start_grace}s"
  stop_instance "$child_pid"
  child_pid=""
  return 1
}

while :; do
  if [ -z "$child_pid" ]; then
    found="$(find_instance)" || found=""
    if [ -n "$found" ]; then
      child_pid="$found"
      printf '%s' "$child_pid" >"$pid_file"
      log_line "adopted running instance pid $child_pid"
    fi
  fi

  if is_instance "$child_pid"; then
    if health_ok; then
      fail_count=0
      sleep "$interval"
      continue
    fi
    fail_count=$((fail_count + 1))
    log_line "health check failed $fail_count of $fail_threshold for pid $child_pid"
    if [ "$fail_count" -ge "$fail_threshold" ]; then
      log_line "health check failed $fail_threshold times in a row, restarting pid $child_pid"
      stop_instance "$child_pid"
      child_pid=""
      fail_count=0
    fi
    sleep "$interval"
    continue
  fi

  if [ -n "$child_pid" ]; then
    log_line "instance pid $child_pid is gone, starting a new one"
    child_pid=""
  fi

  if start_instance; then
    fail_count=0
    sleep "$interval"
    continue
  fi

  backoff=$((backoff + 1))
  delay=$((5 * backoff))
  if [ "$delay" -gt "$max_backoff" ]; then
    delay="$max_backoff"
  fi
  log_line "restart failed, next attempt in ${delay}s"
  sleep "$delay"
done
