#!/bin/sh
set -u

app_dir="${CREATORBE_DIR:-/home/creatorb}"
binary="${CREATORBE_BIN:-$app_dir/creatorbe.com}"
addr="${CREATORBE_ADDR:-127.0.0.1:8899}"
base_url="${CREATORBE_BASE_URL:-https://creatorbe.com}"
log_file="${CREATORBE_LOG:-$app_dir/creatorbe.log}"

if curl -fsS -m 5 "http://$addr/healthz" >/dev/null 2>&1; then
  exit 0
fi

if [ ! -x "$binary" ]; then
  echo "$(date '+%Y-%m-%d %H:%M:%S') keepalive: binary not found or not executable: $binary" >>"$log_file"
  exit 1
fi

echo "$(date '+%Y-%m-%d %H:%M:%S') keepalive: health check failed, starting $binary on $addr" >>"$log_file"
cd "$app_dir" || exit 1
setsid nohup "$binary" -addr "$addr" -base-url "$base_url" >>"$log_file" 2>&1 </dev/null &
sleep 2

if curl -fsS -m 5 "http://$addr/healthz" >/dev/null 2>&1; then
  echo "$(date '+%Y-%m-%d %H:%M:%S') keepalive: started" >>"$log_file"
  exit 0
fi

echo "$(date '+%Y-%m-%d %H:%M:%S') keepalive: started but health check still fails" >>"$log_file"
exit 1
