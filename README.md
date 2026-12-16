# creatorbe.com

Live site: **[creatorbe.com](https://creatorbe.com)**

Personal landing page and site for Hasan IT (Hasan Basri, `creatorbe`). A single Go
binary serves the whole page: templates, CSS, and JavaScript are embedded, there is
no third-party runtime dependency, and no database is involved.

## Screenshots

| Desktop, dark | Desktop, light |
|---|---|
| ![Desktop, dark theme](docs/screenshots/desktop-dark.png) | ![Desktop, light theme](docs/screenshots/desktop-light.png) |

| Mobile, dark | Mobile, light |
|---|---|
| <img src="docs/screenshots/mobile-dark.png" alt="Mobile, dark theme" width="260"> | <img src="docs/screenshots/mobile-light.png" alt="Mobile, light theme" width="260"> |

Refresh them after a visual change: run the site locally, then capture 1280x800 (desktop)
and 360x760 at 2x (mobile) in both themes into `docs/screenshots/`.

## Routes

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
| `docs/screenshots/` | README screenshots, desktop and mobile in both themes. |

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
uploaded through a GitHub release. Branch flow: `dev` -> `staging` -> `main`. The
`.htaccess` proxy setup is in `docs/runbooks/deploy.md`.

1. On the PC, check and build, then publish a release from `main` (replace `vX.Y.Z`):
   ```bash
   gofmt -l . && go vet ./... && go test ./... && bash scripts/build.sh
   sha256sum dist/creatorbe.com-linux-amd64
   gh release create vX.Y.Z dist/creatorbe.com-linux-amd64 --target main --title "creatorbe.com vX.Y.Z" --notes "..."
   ```
2. In the web terminal, download next to the running binary and compare the hash with
   the one printed on the PC:
   ```bash
   curl -fsSL -o /home/creatorb/creatorbe.com.new "https://github.com/CreatorB/creatorbe.com/releases/download/vX.Y.Z/creatorbe.com-linux-amd64?t=$(date +%s)"
   sha256sum /home/creatorb/creatorbe.com.new
   ```
3. Keep the current binary as `creatorbe.com.prev` (used by the rollback below), swap,
   and restart:
   ```bash
   chmod 755 /home/creatorb/creatorbe.com.new
   cp -p /home/creatorb/creatorbe.com /home/creatorb/creatorbe.com.prev
   mv -f /home/creatorb/creatorbe.com.new /home/creatorb/creatorbe.com
   kill $(ps -eo pid,args | awk '/[c]reatorbe.com -addr 127.0.0.1:8899/ {print $1}')
   sh /home/creatorb/creatorbe-keepalive.sh; echo "exit=$?"
   ```
4. Verify: `curl -s https://creatorbe.com/healthz`, then open the site on a phone and a
   desktop. `https://creatorbe.com/terminal.php` must still show the PHP login page.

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

### Rollback

Every deploy keeps the previous binary as `/home/creatorb/creatorbe.com.prev`.

Fast rollback to the previous binary (about 2 seconds of downtime):

```bash
mv -f /home/creatorb/creatorbe.com /home/creatorb/creatorbe.com.bad
mv -f /home/creatorb/creatorbe.com.prev /home/creatorb/creatorbe.com
kill $(ps -eo pid,args | awk '/[c]reatorbe.com -addr 127.0.0.1:8899/ {print $1}')
sh /home/creatorb/creatorbe-keepalive.sh; echo "exit=$?"
curl -s http://127.0.0.1:8899/healthz
```

To roll forward again, swap the names back (`creatorbe.com.bad` becomes
`creatorbe.com`) and restart the same way.

Rollback to any older release (list them with `gh release list` on the PC):

```bash
curl -fsSL -o /home/creatorb/creatorbe.com.new "https://github.com/CreatorB/creatorbe.com/releases/download/vX.Y.Z/creatorbe.com-linux-amd64?t=$(date +%s)"
chmod 755 /home/creatorb/creatorbe.com.new
mv -f /home/creatorb/creatorbe.com.new /home/creatorb/creatorbe.com
kill $(ps -eo pid,args | awk '/[c]reatorbe.com -addr 127.0.0.1:8899/ {print $1}')
sh /home/creatorb/creatorbe-keepalive.sh; echo "exit=$?"
```

Then bring the code in line with what is live: on the PC, `git revert` the bad commits
on `dev` and promote through `staging` to `main` as usual. History is never rewritten
for a rollback.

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
