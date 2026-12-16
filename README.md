# creatorbe.com

Live site: **[creatorbe.com](https://creatorbe.com)**

Personal landing page and site for Hasan IT (Hasan Basri, `creatorbe`). A single Go
binary serves the whole page: templates, CSS, and JavaScript are embedded, there is
no third-party runtime dependency, and no database is involved.

| Route | Content |
|---|---|
| `/` | Landing page (intro, mission, exposed projects, contact) |
| `/robots.txt` | Crawler hints plus the sitemap link |
| `/sitemap.xml` | XML sitemap |
| `/feed.xml` | RSS feed of the blog posts |
| `/healthz` | Health check (JSON) |
| `/static/*` | CSS, JavaScript, favicon (embedded) |

## Features

- Hacker-style terminal look with a dark default theme and a light theme toggle.
- Animated neural-network background on a canvas, disabled for visitors who ask for
  reduced motion.
- "CreatoRbe" wordmark: the C is the C programming logo, the R is the Rust logo. The
  browser tab title stays "Hasan IT"; the favicon is the C logo.
- Content mirrors the `CreatorB/creatorb` profile README, without repository, gist, or
  follower counters.
- SEO basics: unique title, meta description, canonical link, Open Graph, Twitter
  Card, JSON-LD `Person`, sitemap, robots, RSS feed.
- Lightweight: one HTML document, one stylesheet, one script, no web fonts.

## Repository layout

| Path | Content |
|---|---|
| `cmd/server/main.go` | Entry point: `-addr` and `-base-url` flags, graceful shutdown. |
| `internal/site/site.go` | Router, handlers, gzip, security headers, sitemap, feed. |
| `internal/site/content.go` | Profile, roles with projects, contact links, hadith. |
| `internal/site/templates/index.html` | Page template with meta tags and JSON-LD. |
| `internal/site/templates/logos.html` | Inline C and Rust logo SVGs plus the CreatoRbe wordmark. |
| `internal/site/static/` | Stylesheet, script, favicon. |
| `internal/site/site_test.go` | Handler, SEO, gzip, header, and asset tests. |
| `scripts/build.sh` | Builds the local and the Linux amd64 binaries. |
| `scripts/deploy.sh` | Deployment plan plus verification commands, supports `--dry-run`. |
| `scripts/keepalive.sh` | Health check that restarts the binary on the hosting; run by cron. |
| `docs/runbooks/deploy.md` | Manual deployment to the cPanel hosting. |
| `docs/runbooks/seo.md` | How to edit the page content and keep the SEO intact. |

## Commands

```bash
# checks that change nothing:
go test ./...
go vet ./...

# run locally:
go run ./cmd/server -addr 127.0.0.1:8899 -base-url https://creatorbe.com

# build:
bash scripts/build.sh

# deployment plan:
bash scripts/deploy.sh --dry-run
```

## Deployment

The shared hosting runs no Go toolchain, so the binary is cross-compiled on a PC and
uploaded. Full procedure in `docs/runbooks/deploy.md`; the short version:

1. Build: `GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -ldflags "-s -w"`.
2. Upload the binary to the hosting and run it on `127.0.0.1:8899`.
3. Point the domain at it with an `.htaccess` rewrite rule, excluding `terminal.php`,
   `dav.php`, and the other h4ck tool files that must stay on PHP.

## Running on the hosting

The hosting is cPanel shared hosting without SSH. Commands run through the web
terminal at `https://creatorbe.com/terminal.php`; its password is kept privately, not
in this repository. In that terminal `HOME` is `/tmp`, so always use absolute paths.

| Item | Location |
|---|---|
| Binary | `/home/creatorb/creatorbe.com` |
| Log | `/home/creatorb/creatorbe.log` |
| Keepalive script | `/home/creatorb/creatorbe-keepalive.sh` (copy of `scripts/keepalive.sh`) |
| Internal address | `127.0.0.1:8899`, proxied by `~/public_html/.htaccess` |

### Check whether it is running

```bash
curl -s http://127.0.0.1:8899/healthz
ps -eo pid,args | grep "[c]reatorbe.com -addr"
tail -n 30 /home/creatorb/creatorbe.log
```

`{"status":"ok",...}` means the site is up. A 503 or "Proxy Error" on
`https://creatorbe.com` means the binary is not running.

### Start it manually

```bash
cd /home/creatorb && setsid nohup ./creatorbe.com -addr 127.0.0.1:8899 -base-url https://creatorbe.com >> /home/creatorb/creatorbe.log 2>&1 < /dev/null &
sleep 2; curl -s http://127.0.0.1:8899/healthz
```

Or run the keepalive script once; it only starts the binary when the health check
fails:

```bash
sh /home/creatorb/creatorbe-keepalive.sh; echo "exit=$?"
```

### Restart it (for example after uploading a new binary)

```bash
kill $(ps -eo pid,args | awk '/[c]reatorbe.com -addr 127.0.0.1:8899/ {print $1}')
sh /home/creatorb/creatorbe-keepalive.sh; echo "exit=$?"
```

Avoid `pkill -f creatorbe.com` inside the web terminal: the pattern also matches the
terminal's own shell command and kills it.

### Automatic restart (cron)

Shared hosting has no service manager, so the binary stops whenever the hosting
restarts. A cron job runs the keepalive script every 5 minutes: if
`/healthz` does not answer, the script starts the binary again and writes a line to
the log. Worst case downtime after a hosting restart is about 5 minutes.

Installed entry (`crontab -l`):

```cron
*/5 * * * * /bin/sh /home/creatorb/creatorbe-keepalive.sh >/dev/null 2>&1
```

Install or repair it from the web terminal:

```bash
curl -fsSL "https://raw.githubusercontent.com/CreatorB/creatorbe.com/dev/scripts/keepalive.sh?t=$(date +%s)" -o /home/creatorb/creatorbe-keepalive.sh
chmod 700 /home/creatorb/creatorbe-keepalive.sh
crontab -l 2>/dev/null | grep -v creatorbe-keepalive.sh > /home/creatorb/.crontab.tmp
echo "*/5 * * * * /bin/sh /home/creatorb/creatorbe-keepalive.sh >/dev/null 2>&1" >> /home/creatorb/.crontab.tmp
crontab /home/creatorb/.crontab.tmp && rm -f /home/creatorb/.crontab.tmp
crontab -l
```

Always go through a temporary file as above. A one-line pipe such as
`crontab -l | grep -v ... | crontab -` reads and writes the crontab at the same time
and can wipe every entry.

The same entry can be added from cPanel, Cron Jobs, "Once Per Five Minutes".
Remove it the same way, without the `echo` line:

```bash
crontab -l 2>/dev/null | grep -v creatorbe-keepalive.sh > /home/creatorb/.crontab.tmp
crontab /home/creatorb/.crontab.tmp && rm -f /home/creatorb/.crontab.tmp
```

Keepalive messages in the log start with `keepalive:`:

```bash
grep keepalive: /home/creatorb/creatorbe.log | tail
```

The script reads optional overrides: `CREATORBE_DIR`, `CREATORBE_BIN`,
`CREATORBE_ADDR`, `CREATORBE_BASE_URL`, `CREATORBE_LOG`.

## Known limits

- Static content only: no database, no forms, no comments.
- After a hosting restart the binary is down until the next cron run (up to 5
  minutes), because shared hosting has no service manager for user binaries.

## Credits

- C programming logo: Wikimedia Commons `C_Programming_Language.svg`, public domain.
- Rust logo: Rust Foundation, licensed CC BY 4.0. Used to reference the Rust language;
  this site is not affiliated with or endorsed by the Rust Foundation.
