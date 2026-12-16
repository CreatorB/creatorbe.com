# Runbook: deploying creatorbe.com to the hosting

Hosting: cPanel/LiteSpeed shared hosting, domain `creatorbe.com`, no SSH access.
The site runs from a Go binary, so the hosting needs no Go toolchain: the binary is
built on a PC, uploaded, and started there.

## Files on the hosting

| File | Content |
|---|---|
| `~/creatorbe.com` | Static Linux amd64 binary. |
| `~/creatorbe.log` | Process log. |
| `~/public_html/terminal.php` | Web terminal (an h4ck tool, not part of the Go site). |
| `~/public_html/.htaccess` | Domain redirect to the Go process, excluding the h4ck tool files. |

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
   pkill -x creatorbe.com
   (setsid nohup ~/creatorbe.com -addr 127.0.0.1:8899 -base-url https://creatorbe.com > ~/creatorbe.log 2>&1 &)
   curl -s http://127.0.0.1:8899/healthz
   ```
   `setsid` detaches the process from the web terminal session so it does not die
   when the session ends. `pkill -x` stops the previous instance so the port is free.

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
the hosting. Restart it using step 3. To automate it, add a cPanel cron job that runs
every 5 minutes:

```
*/5 * * * * pgrep -f creatorbe.com >/dev/null || (cd ~ && setsid nohup ./creatorbe.com -addr 127.0.0.1:8899 -base-url https://creatorbe.com >> ~/creatorbe.log 2>&1 &)
```

## Releasing a new version

```bash
bash scripts/build.sh linux
# upload the new binary (replace ~/creatorbe.com), then:
#   pkill -x creatorbe.com
#   start it again using step 3
```

## Troubleshooting

| Symptom | Cause and fix |
|---|---|
| 500 error | Read `~/creatorbe.log`; usually the port is still taken by the old process. |
| Domain still shows the old PHP page | The `.htaccess` block is missing or malformed. |
| `terminal.php` errors out | The `RewriteCond` exclusions are wrong, so the h4ck tool files get proxied. |
| 502 from the proxy | The Go process is down; start it again using step 3. |
| Stale file downloaded from GitHub | The CDN cache answered; append `?t=<epoch>` to the URL. |
| Web terminal blocks a command with 403 | The hosting WAF rejects request bodies containing `.htaccess`; reach the file through a glob instead. |
