#!/bin/sh
set -u

app_dir="${CREATORBE_DIR:-/home/creatorb}"
supervisor="${CREATORBE_SUPERVISOR:-$app_dir/creatorbe-supervisor.sh}"
run_lock="${CREATORBE_RUN_LOCK:-$app_dir/creatorbe-supervisor.lock}"
spawn_lock="${CREATORBE_SPAWN_LOCK:-$app_dir/creatorbe-supervisor-spawn.lock}"
out_file="${CREATORBE_SUPERVISOR_OUT:-$app_dir/creatorbe-supervisor.log}"

exec 8>"$spawn_lock"
if ! flock -w 10 8; then
  exit 0
fi

exec 9>"$run_lock"
if ! flock -n 9; then
  exit 0
fi
flock -u 9

setsid nohup "$supervisor" >>"$out_file" 2>&1 </dev/null 3>&- 4>&- 5>&- 6>&- 7>&- 8>&- 9>&- 10>&- &
exit 0
