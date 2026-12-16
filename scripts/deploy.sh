#!/usr/bin/env bash
set -euo pipefail

folder="$(cd "$(dirname "$0")/.." && pwd)"
cd "$folder"

dry="yes"
site="https://creatorbe.com"
port="8899"

while [ $# -gt 0 ]; do
  case "$1" in
    --dry-run)
      dry="yes"
      shift
      ;;
    --run)
      dry="no"
      shift
      ;;
    --site)
      site="$2"
      shift 2
      ;;
    --port)
      port="$2"
      shift 2
      ;;
    *)
      printf 'unknown argument: %s\n' "$1" >&2
      exit 2
      ;;
  esac
done

printf '== creatorbe.com deployment plan ==\n'
printf 'site       : %s\n' "$site"
printf 'binary     : dist/creatorbe.com-linux-amd64\n'
printf 'hosting    : 127.0.0.1:%s\n' "$port"
printf 'process    : creatorbe.com\n'

printf '\n== steps ==\n'
printf '%s\n' '1. build the static linux binary:'
printf '%s\n' "   GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags '-s -w' -o dist/creatorbe.com-linux-amd64 ./cmd/server"
printf '%s\n' '2. upload dist/creatorbe.com-linux-amd64 to the hosting (~/creatorbe.com), then run:'
printf '%s\n' "   chmod +x ~/creatorbe.com && pkill -x creatorbe.com; (setsid nohup ~/creatorbe.com -addr 127.0.0.1:$port -base-url $site > ~/creatorbe.log 2>&1 &)"
printf '%s\n' '3. point the domain at the Go process from public_html/.htaccess:'
printf '%s\n' '   RewriteCond %{REQUEST_URI} !^/(terminal\.php|dav\.php|setup\.php|go-proxy\.php)'
printf '%s\n' "   RewriteRule ^(.*)\$ http://127.0.0.1:$port/\$1 [P,L]"
printf '%s\n' '4. verify:'
printf '%s\n' "   curl -s -o /dev/null -w '%{http_code}' $site"
printf '%s\n' "   curl -s $site/healthz"

if [ "$dry" = "yes" ]; then
  printf '\ndry run: nothing was executed.\n'
  exit 0
fi

printf '\n== running ==\n'
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags '-s -w' -o dist/creatorbe.com-linux-amd64 ./cmd/server
printf 'binary built: %s bytes\n' "$(wc -c < dist/creatorbe.com-linux-amd64)"
printf 'upload it and follow docs/runbooks/deploy.md\n'
