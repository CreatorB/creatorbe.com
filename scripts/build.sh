#!/usr/bin/env bash
set -euo pipefail

folder="$(cd "$(dirname "$0")/.." && pwd)"
cd "$folder"

dry="no"
target="all"

while [ $# -gt 0 ]; do
  case "$1" in
    --dry-run)
      dry="yes"
      shift
      ;;
    local|linux|all)
      target="$1"
      shift
      ;;
    *)
      printf 'unknown argument: %s\n' "$1" >&2
      exit 2
      ;;
  esac
done

run() {
  if [ "$dry" = "yes" ]; then
    printf 'will run: %s\n' "$*"
  else
    printf '> %s\n' "$*"
    eval "$@"
  fi
}

build() {
  name="$1"
  envs="$2"
  mkdir -p "$folder/dist"
  if [ -n "$envs" ]; then
    run "$envs CGO_ENABLED=0 go build -trimpath -ldflags '-s -w' -o dist/$name ./cmd/server"
  else
    run "CGO_ENABLED=0 go build -trimpath -ldflags '-s -w' -o dist/$name ./cmd/server"
  fi
}

if [ "$target" = "all" ] || [ "$target" = "local" ]; then
  build "creatorbe.com" ""
fi

if [ "$target" = "all" ] || [ "$target" = "linux" ]; then
  build "creatorbe.com-linux-amd64" "GOOS=linux GOARCH=amd64"
fi

printf 'dist contents: %s\n' "$(ls -1 "$folder/dist" 2>/dev/null | tr '\n' ' ' || true)"
