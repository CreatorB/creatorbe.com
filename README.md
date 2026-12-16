# creatorbe.com

Situs landing page pribadi Hasan IT (Hasan Basri / CreatorB): server Go tanpa
dependensi luar, template HTML/CSS di-embed ke dalam binary, dan SEO dasar yang
lengkap (canonical, Open Graph, Twitter Card, JSON-LD, sitemap, robots, feed RSS).

Halaman ini disajikan oleh satu proses:

| Rute | Isi |
|---|---|
| `/` | Landing page (profil, proyek, perkakas, blog) |
| `/robots.txt` | Petunjuk perayapan + tautan sitemap |
| `/sitemap.xml` | Peta situs XML |
| `/feed.xml` | Feed RSS tulisan blog |
| `/healthz` | Pemeriksaan kesehatan (JSON) |
| `/static/*` | CSS, favicon (di-embed) |

## Isi repo

| Path | Isi |
|---|---|
| `cmd/server/main.go` | Titik masuk: flag `-addr` dan `-base-url`, shut down rapi. |
| `internal/site/site.go` | Router, handler, gzip, header keamanan, sitemap, feed. |
| `internal/site/content.go` | Data profil, proyek, perkakas, dan tulisan blog. |
| `internal/site/templates/` | Template HTML (satu halaman). |
| `internal/site/static/` | CSS dan favicon. |
| `internal/site/site_test.go` | Tes handler, SEO, gzip, header keamanan. |
| `scripts/build.sh` | Build binary lokal dan Linux amd64. |
| `scripts/deploy.sh` | Rencana deploy ke hosting + verifikasi, ada `--dry-run`. |
| `docs/runbooks/deploy.md` | Deploy manual ke hosting cPanel. |
| `docs/runbooks/seo.md` | Cara mengubah isi halaman dan menjaga SEO. |

## Perintah

```bash
# uji tanpa mengubah apa pun:
go test ./...
go vet ./...

# jalankan lokal:
go run ./cmd/server -addr 127.0.0.1:8899 -base-url https://creatorbe.com

# build:
bash scripts/build.sh

# rencana deploy (tidak menyentuh sistem):
bash scripts/deploy.sh --dry-run
```

## Deploy

Binary Linux statis (tanpa libc) dipakai karena hosting cPanel tidak punya toolchain
Go. Cara pasang ada di `docs/runbooks/deploy.md`; ringkas:

1. Build: `GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -ldflags "-s -w"`.
2. Unggah binary ke hosting, jalankan di `127.0.0.1:8899`.
3. Arahkan domain lewat `.htaccess` dengan `RewriteRule ... [P,L]`, kecuali
   `terminal.php`, `dav.php`, dan berkas lain milik tool h4ck.

## Batasan

- Halaman statis, tanpa database dan tanpa form.
- Binary harus dijalankan ulang setelah hosting restart (shared hosting tidak punya
  service manager untuk binary sendiri).
