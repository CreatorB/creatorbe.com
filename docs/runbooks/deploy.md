# Runbook: deploy creatorbe.com ke hosting

Hosting: cPanel/LiteSpeed shared hosting, domain `creatorbe.com`, tanpa akses SSH.
Situs memakai binary Go, jadi toolchain Go tidak ada di hosting: binary dibangun di
PC, lalu diunggah dan dijalankan di hosting.

## Letak di hosting

| Berkas | Isi |
|---|---|
| `~/creatorbe.com` | binary Linux amd64 statis |
| `~/creatorbe.log` | log proses |
| `~/public_html/terminal.php` | web terminal (tool h4ck, bukan bagian situs Go) |
| `~/public_html/.htaccess` | pengarah domain ke proses Go, kecuali berkas tool h4ck |

## Langkah

1. Build di PC:
   ```bash
   bash scripts/build.sh linux
   ```
   Hasil: `dist/creatorbe.com-linux-amd64` (statis, tanpa libc).

2. Unggah ke hosting. Dua pilihan:
   - Lewat File Manager cPanel (unggah ke `~/`, lalu `chmod +x` dari web terminal).
   - Lewat GitHub Release: unggah binary ke release repo, lalu di hosting:
     ```bash
     curl -L -o ~/creatorbe.com https://github.com/CreatorB/creatorbe.com/releases/download/<tag>/creatorbe.com-linux-amd64
     ```
     Hosting bisa menjangkau raw.githubusercontent.com dan github.com (sudah teruji).

3. Jalankan dari web terminal (`https://creatorbe.com/terminal.php`):
   ```bash
   chmod +x ~/creatorbe.com
   (setsid nohup ~/creatorbe.com -addr 127.0.0.1:8899 -base-url https://creatorbe.com > ~/creatorbe.log 2>&1 &)
   curl -s http://127.0.0.1:8899/healthz
   ```
   `setsid` dipakai supaya proses lepas dari sesi web terminal dan tidak ikut
   tertutup saat sesi berakhir.

4. Arahkan domain lewat `~/public_html/.htaccess`. Blok yang dipakai:
   ```apache
   # BEGIN h4ck-creatorbe-go
   RewriteEngine On
   RewriteCond %{REQUEST_URI} !^/(terminal\.php|dav\.php|setup\.php|go-proxy\.php|\.htaccess)
   RewriteRule ^(.*)$ http://127.0.0.1:8899/$1 [P,L]
   # END h4ck-creatorbe-go
   ```
   Pengecualian wajib: berkas tool h4ck (`terminal.php`, `dav.php`) harus tetap
   dilayani PHP, bukan diproksi ke proses Go.

5. Cek:
   ```bash
   curl -s -o /dev/null -w '%{http_code}' https://creatorbe.com/
   curl -s https://creatorbe.com/robots.txt
   curl -s https://creatorbe.com/sitemap.xml
   curl -s https://creatorbe.com/healthz
   curl -s -o /dev/null -w '%{http_code}' https://creatorbe.com/terminal.php
   ```

## Setelah hosting restart

Shared hosting tidak punya service manager untuk binary sendiri, jadi proses Go
mati setelah hosting restart. Jalankan ulang langkah 3. Kalau perlu otomatis,
pasang cron cPanel tiap 5 menit:

```
*/5 * * * * pgrep -f creatorbe.com >/dev/null || (cd ~ && setsid nohup ./creatorbe.com -addr 127.0.0.1:8899 -base-url https://creatorbe.com >> ~/creatorbe.log 2>&1 &)
```

## Update versi

```bash
bash scripts/build.sh linux
# unggah binary baru (ganti berkas ~/creatorbe.com), lalu:
#   hentikan proses lama, jalankan lagi langkah 3
```

## Pemecahan masalah

| Gejala | Penyebab dan solusi |
|---|---|
| Halaman 500 | Lihat `~/creatorbe.log`; biasanya port sudah dipakai proses lama. |
| Domain masih halaman PHP lama | `.htaccess` belum aktif atau tidak memuat blok pengarah. |
| `terminal.php` error |Ukuran `RewriteCond` keliru sehingga berkas tool ikut diproksi. |
| 502 dari proxy | Proses Go mati; jalankan ulang langkah 3. |
| Slow Timeouts | Tambah `ReadHeaderTimeout` atau proxikan lewat PHP sebagai ganti `[P,L]`. |
