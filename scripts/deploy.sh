#!/usr/bin/env bash
set -euo pipefail

folder="$(cd "$(dirname "$0")/.." && pwd)"
cd "$folder"

kering="ya"
alamat="https://creatorbe.com"
port="8899"
situs="https://creatorbe.com"

while [ $# -gt 0 ]; do
  case "$1" in
    --dry-run)
      kering="ya"
      shift
      ;;
    --jalankan)
      kering="tidak"
      shift
      ;;
    --alamat)
      alamat="$2"
      shift 2
      ;;
    --port)
      port="$2"
      shift 2
      ;;
    *)
      printf 'argumen tidak dikenal: %s\n' "$1" >&2
      exit 2
      ;;
  esac
done

printf '== rencana deploy creatorbe.com ==\n'
printf 'situs      : %s\n' "$situs"
printf 'binary     : dist/creatorbe.com-linux-amd64\n'
printf 'hosting    : 127.0.0.1:%s\n' "$port"
printf 'nama proses: creatorbe.com\n'

printf '\n== langkah ==\n'
printf '1. build binary linux statis:\n'
printf "   GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags '-s -w' -o dist/creatorbe.com-linux-amd64 ./cmd/server\n"
printf '2. unggah dist/creatorbe.com-linux-amd64 ke hosting (~/creatorbe.com) lalu jalankan:\n'
printf "   chmod +x ~/creatorbe.com && (setsid nohup ./creatorbe.com -addr 127.0.0.1:%s -base-url %s > ~/creatorbe.log 2>&1 &)\n" "$port" "$situs"
printf '3. di public_html, .htaccess mengarahkan domain ke proses Go:\n'
printf '   RewriteCond %%{REQUEST_URI} !^/(terminal\\.php|dav\\.php|setup\\.php|\\.htaccess)\n'
printf '   RewriteRule ^(.*)$ http://127.0.0.1:%s/$1 [P,L]\n' "$port"
printf '4. cek:\n'
printf '%s\n' "   curl -s -o /dev/null -w '%{http_code}' $alamat"
printf '%s\n' "   curl -s $alamat/healthz"

if [ "$kering" = "ya" ]; then
  printf '\nmode dry-run: tidak ada yang dijalankan.\n'
  exit 0
fi

printf '\n== menjalankan ==\n'
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags '-s -w' -o dist/creatorbe.com-linux-amd64 ./cmd/server
printf 'binary dibangun: %s byte\n' "$(wc -c < dist/creatorbe.com-linux-amd64)"
printf 'unggah dan jalankan di hosting mengikuti docs/runbooks/deploy.md\n'
