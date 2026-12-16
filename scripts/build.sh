#!/usr/bin/env bash
set -euo pipefail

folder="$(cd "$(dirname "$0")/.." && pwd)"
cd "$folder"

kering="tidak"
tujuan="semua"

while [ $# -gt 0 ]; do
  case "$1" in
    --dry-run)
      kering="ya"
      shift
      ;;
    lokal|linux|semua)
      tujuan="$1"
      shift
      ;;
    *)
      printf 'argumen tidak dikenal: %s\n' "$1" >&2
      exit 2
      ;;
  esac
done

jalankan() {
  if [ "$kering" = "ya" ]; then
    printf 'akan dijalankan: %s\n' "$*"
  else
    printf '> %s\n' "$*"
    eval "$@"
  fi
}

build() {
  nama="$1"
  lingkungan="$2"
  mkdir -p "$folder/dist"
  if [ -n "$lingkungan" ]; then
    jalankan "$lingkungan CGO_ENABLED=0 go build -trimpath -ldflags '-s -w' -o dist/$nama ./cmd/server"
  else
    jalankan "CGO_ENABLED=0 go build -trimpath -ldflags '-s -w' -o dist/$nama ./cmd/server"
  fi
}

if [ "$tujuan" = "semua" ] || [ "$tujuan" = "lokal" ]; then
  build "creatorbe.com" ""
fi

if [ "$tujuan" = "semua" ] || [ "$tujuan" = "linux" ]; then
  build "creatorbe.com-linux-amd64" "GOOS=linux GOARCH=amd64"
fi

printf 'isi dist/: %s\n' "$(ls -1 "$folder/dist" 2>/dev/null | tr '\n' ' ' || true)"
