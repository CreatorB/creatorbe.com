# creatorbe.com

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

## Known limits

- Static content only: no database, no forms, no comments.
- The binary has to be restarted after a hosting restart, because shared hosting has
  no service manager for user binaries.

## Credits

- C programming logo: Wikimedia Commons `C_Programming_Language.svg`, public domain.
- Rust logo: Rust Foundation, licensed CC BY 4.0. Used to reference the Rust language;
  this site is not affiliated with or endorsed by the Rust Foundation.
