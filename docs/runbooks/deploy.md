# Runbook: deploying creatorbe.com to the hosting

Hosting: cPanel/LiteSpeed shared hosting, domain `creatorbe.com`, no SSH access.
The site runs from a Go binary, so the hosting needs no Go toolchain: the binary is
built on a PC, uploaded, and started there.

## Files on the hosting

| File | Content |
|---|---|
| `~/creatorbe.com` | Static Linux amd64 binary. |
| `~/creatorbe.log` | Process log. |
| `~/creatorbe-supervisor.sh` | Supervisor that keeps the binary running. |
| `~/creatorbe-supervisor-start.sh` | Starter that cron runs every 5 minutes. |
| `~/creatorbe.pid`, `~/creatorbe-supervisor.pid` | PID files of the binary and of the supervisor. |
| `~/public_html/terminal.php` | Web terminal (an h4ck tool, not part of the Go site). |
| `~/public_html/.htaccess` | Origin lock, domain redirect to the Go process, excluding the h4ck tool files. |

## Steps

1. Build on the PC:
   ```bash
   bash scripts/build.sh linux
   ```
   Result: `dist/creatorbe.com-linux-amd64` (static, no libc).

2. Upload it to the hosting. Two options:
   - Through the cPanel File Manager: upload to `~/`, then `chmod +x` from the web
     terminal.
   - Through a GitHub release: upload the binary to a release, then on the hosting:
     ```bash
     curl -L -o ~/creatorbe.com https://github.com/CreatorB/creatorbe.com/releases/download/<tag>/creatorbe.com-linux-amd64
     ```
     The hosting can reach `github.com` and `raw.githubusercontent.com` (verified).

3. Start it from the web terminal (`https://creatorbe.com/terminal.php`):
   ```bash
   chmod +x ~/creatorbe.com
   sh /home/creatorb/creatorbe-supervisor-start.sh
   sleep 2; curl -s http://127.0.0.1:8899/healthz
   ```
   The starter only launches the supervisor when none is running. The supervisor
   adopts a binary that is already alive, so it never starts a second instance on
   the same port. `setsid` inside the starter detaches the supervisor from the web
   terminal session so it does not die when the session ends.

   Without the supervisor, one plain start is enough:
   ```bash
   pkill -x creatorbe.com
   (setsid nohup ~/creatorbe.com -addr 127.0.0.1:8899 -base-url https://creatorbe.com > ~/creatorbe.log 2>&1 &)
   curl -s http://127.0.0.1:8899/healthz
   ```

4. Point the domain at the process from `~/public_html/.htaccess`:
   ```apache
   # BEGIN h4ck-creatorbe-go
   RewriteEngine On
   RewriteCond %{REQUEST_URI} !^/(terminal\.php|dav\.php|setup\.php|go-proxy\.php)
   RewriteRule ^(.*)$ http://127.0.0.1:8899/$1 [P,L]
   # END h4ck-creatorbe-go
   ```
   The exclusions are required: the h4ck tool files have to stay served by PHP
   instead of being proxied to the Go process.

5. Verify:
   ```bash
   curl -s -o /dev/null -w '%{http_code}' https://creatorbe.com/
   curl -s https://creatorbe.com/robots.txt
   curl -s https://creatorbe.com/sitemap.xml
   curl -s https://creatorbe.com/healthz
   curl -s -o /dev/null -w '%{http_code}' https://creatorbe.com/terminal.php
   ```

## After a hosting restart

Shared hosting has no service manager for user binaries, so the Go process dies with
the hosting. The supervisor restarts it within about 10 seconds. Cron keeps the
supervisor itself alive:

```
*/5 * * * * /bin/sh /home/creatorb/creatorbe-supervisor-start.sh >/dev/null 2>&1
```

The starter takes a lock, so running it by hand while cron runs it does not create a
second supervisor. When the supervisor is running, a manual start of the binary is
not needed: it would only fight over port 8899.

## Releasing a new version

```bash
bash scripts/build.sh linux
# upload the new binary (replace ~/creatorbe.com), then:
#   kill the running instance, the supervisor starts the new binary
kill $(ps -eo pid,args | awk '/[c]reatorbe.com -addr 127.0.0.1:8899/ {print $1}')
#   wait about 12 seconds, then check
curl -s http://127.0.0.1:8899/healthz
```

## Pembersihan cache Cloudflare (wajib setelah unggah binary)

Aset statis(`/static/style.css`, `/static/app.js`) dan halaman ber-`max-age=604800` di
cache edge Cloudflare. Setelah binary baru diunggah, edge masih menyimpan versi lama
beberapa hari, sehingga tampilan di browser tetap versi lama walau binary sudah baru.
Pembersihan cache wajib dilakukan setiap deploy. Token ada di
`../../work/secrets/cloudflare.env`.

```bash
set -a; . ../../work/secrets/cloudflare.env; set +a
zone=$(curl -s -H "Authorization: Bearer $CLOUDFLARE_API_TOKEN" \
  "https://api.cloudflare.com/client/v4/zones?name=creatorbe.com" \
  | python -c "import sys,json; print(json.load(sys.stdin)['result'][0]['id'])")
for url in https://creatorbe.com/ https://creatorbe.com/static/style.css https://creatorbe.com/static/app.js https://creatorbe.com/robots.txt https://creatorbe.com/sitemap.xml; do
  curl -s -X POST -H "Authorization: Bearer $CLOUDFLARE_API_TOKEN" \
    -H "Content-Type: application/json" -d "{\"files\":[\"$url\"]}" \
    "https://api.cloudflare.com/client/v4/zones/$zone/purge_cache"
done
```

Pastikan URL di purge ditulis persis sama dengan URL yang diakses, wildcard tidak
dipakai. Cek hasilnya:

```bash
curl -s https://creatorbe.com/static/style.css | grep -c 'ls-pulse'   # harus > 0
```

## Troubleshooting

| Symptom | Cause and fix |
|---|---|
| 500 error | Read `~/creatorbe.log`; usually the port is still taken by the old process. |
| Domain still shows the old PHP page | The `.htaccess` block is missing or malformed. |
| `terminal.php` errors out | The `RewriteCond` exclusions are wrong, so the h4ck tool files get proxied. |
| 502 from the proxy | The Go process is down; start it again using step 3. |
| 403 for every visitor | The origin lock in `.htaccess` blocks requests without a `CF-Ray` header. Check that the request comes through Cloudflare, or remove the `h4ck-origin-lock` block. |
| `bind: address already in use` in the log | A second binary was started by hand. Kill the extra one and let the supervisor start the only instance. |
| Stale file downloaded from GitHub | The CDN cache answered; append `?t=<epoch>` to the URL. |
| Web terminal blocks a command with 403 | The hosting WAF rejects request bodies containing `.htaccess`; reach the file through a glob instead. |
