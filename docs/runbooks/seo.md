# Runbook: isi halaman dan SEO creatorbe.com

Semua isi halaman ada di `internal/site/content.go`. Template ada di
`internal/site/templates/index.html`, gaya halaman di `internal/site/static/style.css`.

## Bagian yang perlu diubah saat profil berubah

| Isi | Sumber |
|---|---|
| Nama, peran, lokasi, deskripsi meta | `profile` di `internal/site/content.go` |
| Avatar | `profile.Avatar` (alamat avatar GitHub) |
| Statistik | `profile.Stats` |
| Proyek | `projects` |
| Perkakas | `tools` |
| Tulisan blog | `blogPosts` |

## Aturan SEO yang dipakai

1. Satu `h1` per halaman: `{{.Profile.SiteName}}`.
2. Tag `title` berisi nama dan peran, panjang ideal 50-60 karakter.
3. Meta description 120-160 karakter, menyebut kata kunci yang dicari orang
   (nama, peran, kota, jenis pekerjaan).
4. `link rel=canonical` menunjuk URL utama, bukan URL dengan parameter.
5. Open Graph (`og:title`, `og:description`, `og:image`, `og:url`, `og:type`,
   `og:locale`) dan Twitter Card memakai data yang sama dengan meta description.
6. JSON-LD `Person` berisi nama asli, nama alias, peran, lokasi, dan tautan
   profil (JSON-LD harus valid JSON; ada tesnya).
7. `robots.txt` menunjuk `sitemap.xml`, dan `sitemap.xml` selalu memuat URL utama
   dengan `lastmod` hari ini.
8. Halaman ringan: satu berkas HTML, satu CSS, tanpa font pihak ketiga, tanpa
   JavaScript wajib. Gambar avatar dimuat dari GitHub dengan `loading="lazy"`.

## Cara mengubah deskripsi meta

`profile.Description` dipakai untuk meta description, Open Graph, Twitter Card,
JSON-LD, dan feed RSS, jadi cukup ubah satu tempat. Pilihan lain:

1. "Hasan IT - Fullstack Developer & IT Generalist di Bogor. Portofolio, perkakas akses jarak jauh, dan 60+ proyek open source."
2. "Hasan Basri (Hasan IT): fullstack developer, DevOps, dan pembangun perkakas IT. 60+ repo open source di GitHub, terbuka untuk peluang kerja."
3. "Hasan IT di Bogor: bikin web, aplikasi Android, dan perkakas Terminal, SSH, serta VNC. Kodenya terbuka di GitHub."

Setelah mengubah, jalankan `go test ./...` (tes SEO memeriksa isi meta) lalu deploy.

## Checklist sebelum publish

```bash
go test ./...
go vet ./...
bash scripts/build.sh
```

Lalu cek manual:

- [ ] Satu `h1`, urutan heading masuk akal (h1 lalu h2 lalu h3).
- [ ] Meta description 120-160 karakter.
- [ ] Canonical dan `og:url` menunjuk domain produksi.
- [ ] Tautan proyek dan blog tidak 404.
- [ ] Tampilan 360 px tanpa scroll horizontal.
- [ ] `robots.txt` dan `sitemap.xml` bisa diakses.
