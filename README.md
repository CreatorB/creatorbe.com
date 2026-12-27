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
| `scripts/supervisor.sh` | Supervisor: adopts the running binary, restarts it when it dies. |
| `scripts/supervisor-start.sh` | Starter for cron: starts the supervisor only when none is running. |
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
   sh /home/creatorb/creatorbe-supervisor-start.sh; echo "exit=$?"
   sleep 12; curl -s http://127.0.0.1:8899/healthz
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
| Supervisor | `/home/creatorb/creatorbe-supervisor.sh` (copy of `scripts/supervisor.sh`) |
| Supervisor starter | `/home/creatorb/creatorbe-supervisor-start.sh` (copy of `scripts/supervisor-start.sh`) |
| PID files | `/home/creatorb/creatorbe.pid`, `/home/creatorb/creatorbe-supervisor.pid` |
| Internal address | `127.0.0.1:8899`, proxied by `~/public_html/.htaccess` |

### Check whether it is running

```bash
curl -s http://127.0.0.1:8899/healthz
ps -eo pid,args | grep "[c]reatorbe.com -addr"
ps -eo pid,args | grep "[c]reatorbe-supervisor.sh"
tail -n 30 /home/creatorb/creatorbe.log
```

`{"status":"ok",...}` means the site is up. A 503 or "Proxy Error" on
`https://creatorbe.com` means the binary is not running.

### Start it manually

Start the supervisor once. It adopts a binary that is already running, so this is
safe at any time and never starts a second instance on the same port:

```bash
sh /home/creatorb/creatorbe-supervisor-start.sh; echo "exit=$?"
sleep 2; curl -s http://127.0.0.1:8899/healthz
```

Without a supervisor, a single start is enough as long as nothing has to be
watched:

```bash
cd /home/creatorb && setsid nohup ./creatorbe.com -addr 127.0.0.1:8899 -base-url https://creatorbe.com >> /home/creatorb/creatorbe.log 2>&1 < /dev/null &
sleep 2; curl -s http://127.0.0.1:8899/healthz
```

### Restart it (for example after uploading a new binary)

```bash
kill $(ps -eo pid,args | awk '/[c]reatorbe.com -addr 127.0.0.1:8899/ {print $1}')
sh /home/creatorb/creatorbe-supervisor-start.sh; echo "exit=$?"
sleep 12; curl -s http://127.0.0.1:8899/healthz
```

When the supervisor is already running it restarts the binary within about 10
seconds on its own, so the kill alone is enough.

Avoid `pkill -f creatorbe.com` inside the web terminal: the pattern also matches the
terminal's own shell command and kills it.

### Rollback

Every deploy keeps the previous binary as `/home/creatorb/creatorbe.com.prev`.

Fast rollback to the previous binary (about 2 seconds of downtime):

```bash
mv -f /home/creatorb/creatorbe.com /home/creatorb/creatorbe.com.bad
mv -f /home/creatorb/creatorbe.com.prev /home/creatorb/creatorbe.com
kill $(ps -eo pid,args | awk '/[c]reatorbe.com -addr 127.0.0.1:8899/ {print $1}')
sh /home/creatorb/creatorbe-supervisor-start.sh; echo "exit=$?"
sleep 12; curl -s http://127.0.0.1:8899/healthz
```

To roll forward again, swap the names back (`creatorbe.com.bad` becomes
`creatorbe.com`) and restart the same way.

Rollback to any older release (list them with `gh release list` on the PC):

```bash
curl -fsSL -o /home/creatorb/creatorbe.com.new "https://github.com/CreatorB/creatorbe.com/releases/download/vX.Y.Z/creatorbe.com-linux-amd64?t=$(date +%s)"
chmod 755 /home/creatorb/creatorbe.com.new
mv -f /home/creatorb/creatorbe.com.new /home/creatorb/creatorbe.com
kill $(ps -eo pid,args | awk '/[c]reatorbe.com -addr 127.0.0.1:8899/ {print $1}')
sh /home/creatorb/creatorbe-supervisor-start.sh; echo "exit=$?"
sleep 12; curl -s http://127.0.0.1:8899/healthz
```

Then bring the code in line with what is live: on the PC, `git revert` the bad commits
on `dev` and promote through `staging` to `main` as usual. History is never rewritten
for a rollback.

### Automatic restart (supervisor plus cron)

Shared hosting has no service manager, so the binary stops whenever the hosting
restarts. A supervisor process watches the binary and starts it again within about
10 seconds, and a cron job makes sure the supervisor itself stays alive.

The supervisor adopts a binary that is already running instead of starting a
second one, so the two never fight over port 8899. The starter takes a lock, so
running it by hand while cron runs it does not create a second supervisor.

Installed entry (`crontab -l`):

```cron
*/5 * * * * /bin/sh /home/creatorb/creatorbe-supervisor-start.sh >/dev/null 2>&1
```

Install or repair it from the web terminal. The two scripts have to be in the
repository first, because the hosting downloads them from GitHub:

```bash
curl -fsSL "https://raw.githubusercontent.com/CreatorB/creatorbe.com/dev/scripts/supervisor.sh?t=$(date +%s)" -o /home/creatorb/creatorbe-supervisor.sh
curl -fsSL "https://raw.githubusercontent.com/CreatorB/creatorbe.com/dev/scripts/supervisor-start.sh?t=$(date +%s)" -o /home/creatorb/creatorbe-supervisor-start.sh
chmod 700 /home/creatorb/creatorbe-supervisor.sh /home/creatorb/creatorbe-supervisor-start.sh
crontab -l 2>/dev/null | grep -v creatorbe-supervisor-start.sh > /home/creatorb/.crontab.tmp
echo "*/5 * * * * /bin/sh /home/creatorb/creatorbe-supervisor-start.sh >/dev/null 2>&1" >> /home/creatorb/.crontab.tmp
crontab /home/creatorb/.crontab.tmp && rm -f /home/creatorb/.crontab.tmp
crontab -l
```

Always go through a temporary file as above. A one-line pipe such as
`crontab -l | grep -v ... | crontab -` reads and writes the crontab at the same time
and can wipe every entry.

The same entry can be added from cPanel, Cron Jobs, "Once Per Five Minutes".
Remove it the same way, without the `echo` line:

```bash
crontab -l 2>/dev/null | grep -v creatorbe-supervisor-start.sh > /home/creatorb/.crontab.tmp
crontab /home/creatorb/.crontab.tmp && rm -f /home/creatorb/.crontab.tmp
```

Supervisor messages in the log start with `supervisor:`:

```bash
grep supervisor: /home/creatorb/creatorbe.log | tail
```

#### Cron or supervisor

| Situation | What to use |
|---|---|
| Binary is gone, supervisor is running | Nothing. The supervisor restarts it within about 10 seconds. |
| Binary is gone, no supervisor | `sh /home/creatorb/creatorbe-supervisor-start.sh` once, then check `/healthz`. |
| Supervisor is gone | Cron starts it again within 5 minutes; to start it now, run the starter once. |
| Only one start is needed, nothing to watch | `(setsid nohup ~/creatorbe.com -addr 127.0.0.1:8899 -base-url https://creatorbe.com >> ~/creatorbe.log 2>&1 &)` |

#### Recovery

| Symptom | Action |
|---|---|
| `https://creatorbe.com` answers 502 or 503 | The binary is down. Wait about 10 seconds; if it stays down, run `sh /home/creatorb/creatorbe-supervisor-start.sh` and read `grep supervisor: /home/creatorb/creatorbe.log`. |
| Log shows `bind: address already in use` | A second binary was started by hand or by an old keepalive script. Kill it: `ps -eo pid,args | grep "[c]reatorbe.com -addr"`, then `kill <pid>`. |
| Log shows `run lock ... is held` | A supervisor is already running. Nothing to do. |
| Log shows `health check failed 3 times in a row` | The binary answers no requests. Check `~/creatorbe.log` for the error of the process itself, then restart the instance. |
| Cron does not run the starter | Check `crontab -l`; the entry must call `/home/creatorb/creatorbe-supervisor-start.sh`. |

Both scripts read optional overrides: `CREATORBE_DIR`, `CREATORBE_BIN`,
`CREATORBE_ADDR`, `CREATORBE_BASE_URL`, `CREATORBE_LOG`, `CREATORBE_PID_FILE`,
`CREATORBE_SUPERVISOR_PID_FILE`, `CREATORBE_INTERVAL`.

## Known limits

- Static content only: no database, no forms, no comments.
- After a hosting restart the binary is down for about 10 seconds while the
  supervisor starts it, and for up to 5 minutes if the supervisor itself has to be
  brought back by cron.
- The origin lock in `~/public_html/.htaccess` rejects requests that do not come
  from Cloudflare. Direct access to the hosting IP answers 403.

## Credits

- C programming logo: Wikimedia Commons `C_Programming_Language.svg`, public domain.
- Rust logo: Rust Foundation, licensed CC BY 4.0. Used to reference the Rust language;
  this site is not affiliated with or endorsed by the Rust Foundation.
