# Peta Belajar DesaKu (mulai dari sini)

Halo! Anggap saya dosen pemrograman mobilemu. Materi ini dibuat dari **proyek nyata kita**: aplikasi layanan desa
**DesaKu** (Flutter) dengan backend baru **Go + GraphQL** dan panel admin web. Semua potongan kode di sini ada di repo.

> Aturan kelas: **jangan hanya membaca.** Tiap materi punya bagian **Tebak dulu**, **Coba sendiri**, dan **Cek pemahaman**.
> Jawab dulu di kepala, baru buka jawabannya.

## Gambaran besar dalam satu gambar

```
 ┌──────────────┐   HTTP + JSON    ┌──────────────────────────────┐   SQL   ┌─────────┐
 │ Aplikasi HP  │ ───────────────► │   Backend Go (satu program)  │ ──────► │  MySQL  │
 │  (Flutter)   │ ◄─────────────── │  REST /api/v1  +  GraphQL    │ ◄────── │ (data)  │
 └──────────────┘                  │  + panel admin /admin        │         └─────────┘
 ┌──────────────┐   GraphQL        │  + antrean email/WhatsApp    │
 │ Panel admin  │ ───────────────► └──────────────────────────────┘
 │  (browser)   │
 └──────────────┘          semua dibungkus Docker supaya jalan sama di komputer mana pun
```

## Urutan belajar (ikuti nomornya)

| # | File | Kamu akan paham | Prasyarat |
|---|---|---|---|
| 1 | [01_pondasi_klien_server.md](01_pondasi_klien_server.md) | Apa itu klien-server, HTTP, JSON, API | tidak ada |
| 2 | [02_gambaran_dan_arsitektur.md](02_gambaran_dan_arsitektur.md) | Masalah desa, siapa pemakai, kenapa Go, kenapa berlapis | 1 |
| 3 | [03_go_dan_struktur_proyek.md](03_go_dan_struktur_proyek.md) | Dasar Go yang dipakai + peta folder | 2 |
| 4 | [04_database_dan_model.md](04_database_dan_model.md) | Tabel, relasi, GORM, enkripsi NIK | 3 |
| 5 | [05_service_aturan_bisnis.md](05_service_aturan_bisnis.md) | Tempat aturan bisnis, transaksi, kuota, status | 4 |
| 6 | [06_autentikasi_dan_keamanan.md](06_autentikasi_dan_keamanan.md) | Login, token, peran, pembatas laju | 5 |
| 7 | [07_rest_api.md](07_rest_api.md) | Merancang endpoint, kode status, contoh `curl` | 6 |
| 8 | [08_graphql.md](08_graphql.md) | Schema, resolver, directive, kenapa GraphQL | 7 |
| 9 | [09_otp_dan_notifikasi.md](09_otp_dan_notifikasi.md) | Antrean pesan, email/WhatsApp, fallback | 6 |
| 10 | [10_panel_admin_web.md](10_panel_admin_web.md) | Membuat panel tanpa framework, menu, peran | 8 |
| 11 | [11_grafik_dan_dashboard.md](11_grafik_dan_dashboard.md) | Membuat grafik SVG dari nol | 10 |
| 12 | [12_flutter_klien.md](12_flutter_klien.md) | Flutter memanggil API, state, token | 7 |
| 13 | [13_testing.md](13_testing.md) | Menulis tes yang benar-benar menangkap bug | 5 |
| 14 | [14_docker_dan_deploy.md](14_docker_dan_deploy.md) | Dockerfile, compose, menjalankan semuanya | 3 |
| 15 | [15_alur_end_to_end_dan_latihan.md](15_alur_end_to_end_dan_latihan.md) | Satu fitur dari tap sampai database + proyek akhir | semua |

**Jalur cepat** kalau waktumu sedikit: 1 → 2 → 7 → 12 → 15.
**Jalur backend**: 1 → 2 → 3 → 4 → 5 → 6 → 7 → 8 → 9 → 13 → 14.
**Jalur tampilan**: 1 → 10 → 11 → 12.

## Cara menjalankan proyeknya (untuk latihan)

```bash
cd /home/umam/pemob/Backend/desaku-go
bin/setup                     # sekali: buat .env (kunci & sandi acak)
docker compose up -d --build  # jalankan backend + MySQL
bin/artisan db:seed           # isi data contoh
```
Buka `http://localhost:8000/admin/` (panel) dan `http://localhost:8000/healthz` (cek hidup).
Akun contoh: `super@desaku.test` / `super1234`, `admin@desaku.test` / `admin1234`.

## Catatan jujur tentang status proyek

- Backend Go + panel admin: **jadi dan teruji** (54 tes otomatis) memakai SQLite. Uji dengan MySQL asli dan Docker belum dijalankan.
- Flutter: **login, registrasi, profil dasar, dan berita sudah tersambung ke API.** Modul **kegiatan** dan **pengajuan bantuan**,
  lupa sandi, dan edit profil **masih memakai data contoh** (tandanya komentar `TODO(backend)`). Itu bahan latihanmu di materi 12 dan 15.
- Folder `Docs/` berisi catatan lama untuk backend **Laravel**. Folder `Belajar/` ini untuk backend **Go** yang baru.
  Konsepnya sama, kodenya berbeda.
