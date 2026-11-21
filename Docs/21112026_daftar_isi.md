# Catatan Belajar DesaKu: Daftar Isi

Kumpulan catatan ini menjelaskan **apa yang sudah dibangun, kenapa dipilih begitu, cara membuatnya, dan cara kerjanya**.
Ditulis tanggal 21 November 2026 berdasarkan pekerjaan nyata di repo ini, bukan teori umum. Setiap
nama file, perintah, dan potongan kode di sini benar-benar ada di proyek.

## Urutan membaca yang disarankan

| # | Dokumen | Isinya | Baca kalau kamu ingin... |
|---|---|---|---|
| 1 | [Gambaran sistem](21112026_gambaran_sistem.md) | Masalah desa, siapa pemakainya, 3 komponen aplikasi, alasan memilih tiap teknologi | paham gambaran besarnya dulu |
| 2 | [Infrastruktur Docker](21112026_infrastruktur_docker.md) | 9 container, jaringan, volume, Nginx, PHP-FPM, MySQL, replikasi, Redis, pengamanan | paham "mesin" di balik layar |
| 3 | [Database](21112026_database.md) | 20 tabel, relasi, enkripsi NIK, migrasi, seeder | paham cara data disimpan |
| 4 | [Backend Laravel](21112026_backend.md) | Cerita membangun backend langkah demi langkah, struktur folder, tiap lapisan kode | paham cara kode disusun |
| 5 | [API dan autentikasi](21112026_api_dan_autentikasi.md) | REST, token Sanctum, validasi, unggah dokumen, contoh `curl` | paham cara Flutter akan "berbicara" dengan backend |
| 6 | [Alur kerja](21112026_alur_kerja.md) | Diagram urutan tiap fitur: registrasi, kegiatan, pengajuan bantuan, notifikasi | melihat satu fitur dari awal sampai akhir |
| 7 | [Frontend, Figma, dan Git](21112026_frontend.md) | Struktur Flutter, desain Figma, GitHub, dan rencana menyambung ke API | tahu langkah berikutnya |
| 8 | [Keamanan dan pengujian](21112026_keamanan_dan_pengujian.md) | Ancaman vs pertahanan, 40 tes backend + 21 tes Flutter, cara menulis tes | paham kenapa aman dan terbukti benar |
| 9 | [Catatan error dan solusi](21112026_catatan_error_dan_solusi.md) | Error yang benar-benar terjadi, penyebab, cara diagnosa | tidak panik saat ada error |
| 10 | [Panduan perintah](21112026_panduan_perintah.md) | Contekan perintah dan glosarium istilah | mencari perintah dengan cepat |

Dokumen resmi sebelumnya (`BRD.md`, `PRD.md`) tetap menjadi sumber kebutuhan. Catatan ini menjelaskan
**bagaimana kebutuhan itu diwujudkan**.

## Cara memakai catatan ini

1. **Baca sambil membuka proyek.** Tiap bagian menyebut file aslinya. Buka file itu, cocokkan dengan penjelasan.
2. **Jalankan perintahnya.** Memahami `docker compose ps` lewat membaca jauh kalah dari menjalankannya.
3. **Kerjakan bagian "Latihan" dan "Cek pemahaman"** di akhir tiap dokumen. Kalau tidak bisa menjawab, baca ulang bagian itu.
4. **Jangan menghafal.** Yang perlu diingat adalah *alasannya*. Perintah bisa dicari lagi, alasan desain tidak.

## Peta singkat proyek

```
pemob/
├── Docs/                      ← BRD, PRD, dan catatan belajar ini
├── Frontend/desaku/           ← aplikasi Flutter (20 layar; login, registrasi, verifikasi, dan berita sudah dari API)
├── Backend/desaku/            ← backend Laravel + konfigurasi Docker
│   ├── docker-compose.yml     ← definisi 9 layanan
│   ├── docker/                ← Dockerfile PHP, config Nginx & MySQL
│   ├── bin/                   ← skrip bantu (artisan, composer, setup, ...)
│   ├── src/                   ← kode Laravel (app, routes, database, tests, ...)
│   └── API.md                 ← kontrak API ringkas
├── figma-plugin/              ← plugin untuk membangun desain Figma otomatis
├── praktikum/                 ← tugas praktikum terpisah (tabungku_layout)
└── assets/                    ← aset (pola batik, dll)
```

## Status per 21 November 2026

| Bagian | Status |
|---|---|
| Aplikasi Flutter | 20 layar selesai. **Login, registrasi, verifikasi akun, dan berita (dengan gambar) sudah tersambung ke API**; kegiatan, program bantuan, dan notifikasi masih data dummy |
| Desain Figma (wireframe + prototype) | Dibuat lewat plugin; plugin v2 belum dikonfirmasi berjalan benar |
| Backend Laravel + API | Selesai dan teruji (40 tes otomatis lolos) |
| Panel admin web | Selesai; tampilan dirancang ulang: terang, datar, dengan statistik dan grafik |
| Docker | Berjalan |
| Menyambung Flutter ke API | **Sebagian** (tahap 0–1 dan berita selesai; kegiatan, bantuan, notifikasi, unggah dokumen belum) |
| Push notification (FCM) | Kode ada, **belum diuji** (butuh akun Firebase) |
| Kirim OTP lewat SMS | **Belum** (sementara kode OTP ditulis di log) |
| HTTPS / deploy ke server | **Belum** |
| Commit ke GitHub | Backend dan dokumen sudah; perubahan Flutter + dashboard baru di-commit 21 Nov 2026 |
