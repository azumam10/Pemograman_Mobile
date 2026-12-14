# 14. Docker dan Deploy

**Tujuan:** paham apa yang dilakukan `Dockerfile` dan `docker-compose.yml`, cara menjalankan semuanya, dan cara mendiagnosis bila macet.
**Prasyarat:** materi 3.

## 1. Masalah yang diselesaikan Docker

"Di komputerku jalan, di servermu tidak." Docker membungkus program **beserta lingkungannya** ke dalam **image**; image yang dijalankan disebut **container**.

| Istilah | Analogi |
|---|---|
| Image | resep + bahan yang sudah dikemas (kaku, tidak berubah) |
| Container | masakan yang sedang dimasak dari resep itu |
| Volume | kulkas di luar dapur: isinya tetap meski dapur dibongkar |
| Compose | daftar menu yang menyalakan beberapa dapur sekaligus |

## 2. `Dockerfile`: dua tahap (multi-stage)

```dockerfile
# TAHAP 1: build (besar, ada compiler Go)
FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download                 # ← lapisan ini di-cache selama go.mod tidak berubah
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o /out/server ./cmd/server

# TAHAP 2: hasil akhir (kecil, hanya biner)
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/server /out/artisan /app/
ENTRYPOINT ["/app/server"]
HEALTHCHECK ... CMD ["/app/server", "healthcheck"]
```

Kenapa begini?
- **Multi-stage**: compiler Go tidak ikut ke image akhir → ukuran jauh lebih kecil dan permukaan serangan kecil.
- **`CGO_ENABLED=0`**: biner statis, tidak butuh pustaka sistem, jadi bisa jalan di image kosong.
- **distroless + `nonroot`**: tidak ada shell, tidak ada alat bantu penyerang, dan program berjalan sebagai pengguna biasa (uid 65532).
- **Urutan `COPY`**: `go.mod` disalin dan didownload **dulu**, kode belakangan. Docker menyimpan tiap langkah sebagai lapisan; karena
  dependensi jarang berubah, build ulang berikutnya **cepat**.
- **Kenapa harus build ulang saat kode berubah?** Go dikompilasi menjadi biner yang masuk ke image, tidak seperti PHP yang kodenya bisa di-mount.

## 3. `docker-compose.yml`: dua layanan

Layanan `app` (Go) dan `db` (MySQL 8.4), plus `phpmyadmin` opsional (`--profile tools`). Hal penting:

```yaml
services:
  app:
    build: .
    ports: ["${APP_BIND:-127.0.0.1}:${APP_PORT:-8000}:8000"]   # hanya terbuka di komputer sendiri secara default
    environment:
      APP_KEY: ${APP_KEY:?isi APP_KEY di .env (jalankan bin/setup)}   # ":?" = WAJIB diisi, kalau kosong compose berhenti
      DB_HOST: db                                                     # nama layanan = alamat di jaringan Docker
    volumes:
      - storage_data:/app/storage      # foto & dokumen bertahan walau container dihapus
    read_only: true                    # sistem berkas container tidak bisa diubah
    cap_drop: [ALL]                    # buang semua hak khusus Linux
    security_opt: [no-new-privileges:true]
```
Konsep:
- **Nama layanan = nama host**: aplikasi menghubungi MySQL di `db:3306`, bukan `localhost`.
- **Variabel `${NAMA:-default}`**: nilai dari `.env`, atau default bila kosong.
- **Volume**: data MySQL dan berkas unggahan ada di volume. `docker compose down` **tidak** menghapusnya (kecuali pakai `-v`).
- **Pengerasan** (`read_only`, `cap_drop`, `no-new-privileges`): prinsip hak akses minimum.
- **Healthcheck**: Docker memeriksa `/app/server healthcheck` berkala, jadi status container bisa `healthy`/`unhealthy`.

## 4. Konfigurasi dan rahasia: `.env`

`bin/setup` membuat `.env` berisi `APP_KEY` dan kata sandi database **acak**. Aturannya:
- `.env` **tidak** di-commit ke git (ada di `.gitignore`).
- **Jangan ganti `APP_KEY`** setelah ada data (NIK/KK terenkripsi memakainya).
- Jangan menulis rahasia di kode atau di `docker-compose.yml`.
- Untuk produksi: `APP_ENV=production`, `APP_DEBUG=false`, `GRAPHQL_PLAYGROUND=false`, dan siapkan HTTPS (belum disiapkan di proyek ini).

## 5. Perintah yang perlu kamu hafal

```bash
bin/setup                          # sekali: buat .env
docker compose up -d --build       # bangun image + jalankan di latar belakang
docker compose ps                  # lihat status (healthy?)
docker compose logs -f app         # ikuti log aplikasi
bin/artisan db:seed                # isi data contoh
docker compose down                # matikan (data aman di volume)
docker compose down -v             # matikan + HAPUS data (hati-hati!)
```

## 6. Jika build macet tanpa keluaran apa pun

Pengalaman nyata di proyek ini: `docker compose up --build` menggantung 44 menit tanpa satu baris pun.
Penyebabnya **bukan kode**: daemon Docker Desktop di sisi Windows tidak merespons. Biasanya build langsung menampilkan `[+] Building 0.3s ...`;
kalau layar kosong, berarti macet sebelum langkah pertama (saat menghubungi daemon).

Diagnosis berurutan:
1. `docker info` harus menjawab dalam beberapa detik. Kalau diam, daemon bermasalah.
2. **Ctrl+C** pada build yang menggantung.
3. Restart Docker Desktop dari tray.
4. Di PowerShell: `wsl --shutdown`, lalu buka terminal WSL lagi.
5. Pastikan **WSL Integration** aktif (Docker Desktop → Settings → Resources → WSL Integration).

Pelajaran umum: **uji koneksi ke alat dulu (`docker info`) sebelum menyalahkan kode.**

## 7. Yang belum diuji (jujur)
Dockerfile dan compose **belum pernah dijalankan** di mesin pengembang ini; MySQL belum diuji; replika MySQL dan Redis sengaja dibuang
dari backend lama karena Go tidak memakainya (replika di Laravel pun tidak aktif).

## Tebak dulu
Kamu mengubah satu baris CSS di `web/admin/app.css`. Apakah panel yang sedang berjalan di container ikut berubah?
<details><summary>Jawaban</summary>
Tidak. File panel ditanam ke biner lewat <code>go:embed</code> saat kompilasi. Jalankan <code>docker compose up -d --build</code> lagi.
</details>

## Cek pemahaman
1. Beda image dan container?
2. Kenapa `go.mod` disalin sebelum kode?
3. Kenapa `docker compose down` tidak menghapus data?

<details><summary>Jawaban</summary>
1. Image = paket yang tetap; container = instans yang berjalan.
2. Agar lapisan unduhan dependensi di-cache.
3. Data disimpan di volume yang terpisah dari container.
</details>

**Lanjut ke:** [15_alur_end_to_end_dan_latihan.md](15_alur_end_to_end_dan_latihan.md)
