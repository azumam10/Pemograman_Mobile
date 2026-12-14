# DesaKu — Konteks Proyek untuk AI (Backend Go + GraphQL)

> **Cara memakai berkas ini.** Berkas ini ditulis agar AI lain (atau Claude di sesi baru) bisa memahami seluruh proyek DesaKu tanpa membaca kodenya satu per satu, lalu menyusun **laporan akhir** dan **presentasi (PPT)**. Semua fakta diambil dari kode di `/home/umam/pemob` pada 2026-12-14. Bagian 14 memuat **hal yang belum terbukti**. Jangan menyatakannya sebagai sudah selesai di laporan.
>
> Jika berkas ini bertentangan dengan kode, **kode yang benar**. Tempat memeriksa ada di bagian 15.

---

## 1. Ringkasan satu paragraf

**DesaKu** adalah sistem layanan digital desa. Warga memakai **aplikasi mobile (Flutter)** untuk mendaftar akun, mengikuti kegiatan desa, mengajukan bantuan sosial, membaca berita, dan menerima pemberitahuan. **Pegawai desa** memakai **panel admin web** untuk memverifikasi warga, memproses pengajuan bantuan, mengelola kegiatan dan berita, serta melihat grafik analisis. **Super Admin** mengelola pengguna, peran, dan kondisi sistem. Backend sekarang ditulis ulang dari **Laravel (PHP)** ke **Go dengan GraphQL**. REST lama tetap ada supaya aplikasi Flutter tidak perlu diubah.

## 2. Masalah yang diselesaikan

- Warga harus datang ke kantor desa untuk mengurus bantuan, mendaftar kegiatan, dan menanyakan status.
- Pegawai desa memproses berkas kertas, sehingga status sulit dilacak dan mudah ada pengajuan ganda.
- Kuota kegiatan sering terlampaui karena pendaftaran dicatat manual.
- Data pribadi warga (NIK, KK) perlu dilindungi.

## 3. Pengguna dan peran

| Peran | Nilai di sistem | Alat | Hak utama |
|---|---|---|---|
| Warga | `RESIDENT` | Aplikasi Flutter | Daftar, login, lihat berita. Warga **terverifikasi** boleh mendaftar kegiatan dan mengajukan bantuan |
| Admin Konten | `CONTENT_ADMIN` | Panel web | Kelola kegiatan dan berita, lihat peserta |
| Admin Penuh | `ADMIN` | Panel web | Semua hak Admin Konten, plus verifikasi warga, program bantuan, pengajuan, log aktivitas, antrean pengiriman |
| Super Admin | `SUPER_ADMIN` | Panel web | Semua hak Admin, plus CRUD pengguna dan peran, nonaktifkan akun, reset sandi, Kondisi Sistem |

Hierarki: `SUPER_ADMIN ⊃ ADMIN ⊃ CONTENT_ADMIN`. `RESIDENT` terpisah. Hak akses dipasang lewat *directive* GraphQL `@auth`, `@verified`, `@staff` (admin penuh atau konten), `@admin`, `@superAdmin`.

## 4. Fitur

### Aplikasi warga (Flutter)
- Daftar akun dengan nama, NIK, KK, nomor HP, dan sandi. Akun baru berstatus **menunggu verifikasi**.
- Login dengan NIK atau nomor HP, logout, lupa sandi dengan OTP.
- Beranda dan berita (kategori **Berita** dan **Pengumuman**).
- Kegiatan desa: daftar, detail, daftar atau batal daftar, riwayat kegiatan saya.
- Bantuan sosial: daftar program, formulir dinamis, unggah dokumen, riwayat status, kirim ulang perbaikan.
- Notifikasi dalam aplikasi, dengan hitungan belum dibaca dan tombol tandai semua dibaca.
- Profil: foto, nomor HP, email kontak (perlu konfirmasi kode), pilihan saluran pemberitahuan.

### Panel admin web (`/admin/`)
Menu berkelompok:
- **Layanan Warga:** Verifikasi Warga, Program Bantuan, Pengajuan Bantuan.
- **Konten dan Kegiatan:** Kegiatan (beserta peserta), Berita.
- **Komunikasi:** Antrean Pengiriman WhatsApp/email.
- **Administrasi:** Log Aktivitas, Pengguna dan Peran (Super Admin), Kondisi Sistem (Super Admin).

**Beranda** menampilkan kartu KPI dengan sparkline, dua grafik garis (warga baru, pengajuan masuk), dua donat (status pengajuan, verifikasi warga), batang bertumpuk pengajuan per program, dan meter keterisian kegiatan. Ada pilihan rentang 7, 30, atau 90 hari, mode terang dan gelap, serta tombol **Tabel** di tiap grafik. Admin Konten hanya melihat bagian kegiatan dan berita.

### Pemberitahuan di luar aplikasi
OTP dan kabar penting dikirim lewat **WhatsApp lebih dulu, cadangan email**. Siaran massal (kegiatan baru, pengumuman) default hanya lewat email. Lihat bagian 9.

## 5. Arsitektur

```
Flutter (HP warga) ──REST /api/v1/*──┐
Panel admin (browser) ──GraphQL /graphql──┤
                                          ▼
                    ┌── Go: satu biner ─────────────────────────┐
                    │ routes → controller / resolver            │
                    │            ▼                              │
                    │  services  (SEMUA aturan bisnis)          │
                    │            ▼                              │
                    │  models (GORM) ──► MySQL 8.4              │
                    │  + pekerja antrean (goroutine) ──► SMTP / │
                    │    gateway WhatsApp / FCM                 │
                    └───────────────────────────────────────────┘
```

Prinsip penting:
1. **Berlapis ala Laravel.** Route → controller/resolver → **service** → model. Controller dan resolver tipis, hanya menerjemahkan masukan dan keluaran.
2. **REST dan GraphQL memanggil service yang sama.** Aturan bisnis tidak diduplikasi, jadi keduanya tidak bisa berbeda perilaku.
3. **Server yang berwenang.** Validasi dan aturan ada di server, bukan di klien.
4. **Satu biner.** Panel admin (HTML/JS/CSS) ikut dikemas ke dalam biner Go dengan `go:embed`. Tidak ada server frontend terpisah.

### Padanan dengan Laravel (untuk pembaca yang mengenal PHP)
| Laravel | Go di proyek ini |
|---|---|
| `routes/*.php` | `routes/routes.go` |
| Controller | `app/http/controllers/apiv1/`, `app/graphql/resolvers/` |
| Service class | `app/services/*.go` |
| Eloquent model | `app/models/models.go` (GORM) |
| Migration | `AutoMigrate` GORM (`AUTO_MIGRATE=true`) |
| Seeder | `database/seeders/seeder.go` |
| `artisan` | `cmd/artisan` dibungkus `bin/artisan` |
| Middleware | `app/http/middleware/middleware.go` |
| API Resource | `app/http/resources/resources.go` |

## 6. Teknologi dan alasan

| Pilihan | Alasan |
|---|---|
| **Go 1.26** | Satu biner kecil, cepat, penyebaran sederhana, konkurensi bawaan untuk antrean |
| **GraphQL (gqlgen, schema-first)** | Panel admin butuh banyak bentuk data. Klien meminta persis field yang dibutuhkan. Skema menjadi kontrak bertipe |
| **REST `/api/v1` dipertahankan** | Aplikasi Flutter tidak perlu berubah. JSON dijaga identik dengan Laravel |
| **GORM + MySQL 8.4** | ORM umum di Go. MySQL sama dengan backend lama |
| **SQLite (glebarez, tanpa CGO)** | Hanya untuk tes, supaya tes cepat tanpa Docker |
| **bcrypt** | Hash sandi |
| **AES-256-GCM** | Enkripsi NIK dan KK. Kunci diturunkan dari `APP_KEY` |
| **Docker multi-stage + distroless** | Image kecil, berjalan sebagai non-root |
| **Grafik SVG buatan sendiri** | Tanpa pustaka luar. CSP ketat, ukuran kecil |

## 7. Struktur folder

```
/home/umam/pemob
├── Frontend/desaku/            Flutter (lib/core, lib/features, lib/widgets)
├── Backend/desaku/             Laravel LAMA (referensi, tidak dipakai lagi)
├── Backend/desaku-go/          ← BACKEND BARU (fokus laporan ini)
│   ├── cmd/server, cmd/artisan titik masuk
│   ├── config/                 pembacaan .env
│   ├── routes/routes.go        semua pintu HTTP
│   ├── app/
│   │   ├── enums/              peran, status, jenis notifikasi
│   │   ├── models/             tabel (GORM)
│   │   ├── services/           aturan bisnis (activity, aid, auth, users, dashboard,
│   │   │                       delivery, notification, senders, fcm, storage, system, ...)
│   │   ├── graphql/            schema.graphqls, resolvers, server
│   │   ├── http/               controllers/apiv1, middleware, resources
│   │   └── support/            galat berkode, validator, helper
│   ├── database/               koneksi dan seeders
│   ├── web/admin/              panel (index.html, app.js, app.css, charts.js)
│   ├── tests/                  54 fungsi tes
│   ├── Dockerfile, docker-compose.yml, .env.example, README.md
│   └── bin/                    setup, artisan, generate, test
├── Docs/                       dokumentasi backend Laravel lama
└── Belajar/                    16 materi belajar (00–15), bahasa Indonesia
```

Ukuran: ±9.300 baris Go (termasuk tes, tanpa kode hasil generate), 54 fungsi tes.

## 8. Model data

Tabel utama (nama struct di `app/models/models.go`):

| Tabel | Isi penting |
|---|---|
| `User` | nama, email, phone, `nik` (terenkripsi), `nik_hash` (unik, untuk cek duplikat), `kk` (terenkripsi), sandi bcrypt, `role`, `verification_status`, alasan tolak, foto, `contact_email` + status konfirmasi, preferensi WhatsApp/email, waktu nonaktif |
| `PersonalAccessToken` | `token_hash` (SHA-256), pemilik, terakhir dipakai |
| `VerificationCode` | OTP: hash kode, tujuan, kedaluwarsa, jumlah percobaan |
| `DeviceToken` | token FCM per perangkat |
| `Notification` | riwayat dalam aplikasi: UUID, jenis, judul, isi, `target_id`, sudah dibaca |
| `Activity` | judul, deskripsi, waktu mulai, lokasi, penyelenggara, kategori, **kuota**, status (`published`/`cancelled`) |
| `ActivityRegistration` | pendaftaran kegiatan. Unik per (user, kegiatan) |
| `AidProgram` | nama, deskripsi, ikon, syarat, **`form_fields` (JSON, formulir dinamis)**, dokumen wajib, periode mulai–selesai, aktif |
| `AidApplication` | pengajuan: `data` (JSON jawaban), status, alasan. Unik per (user, program) |
| `ApplicationStatusHistory` | riwayat tiap perubahan status |
| `ApplicationDocument` | berkas unggahan (disimpan privat, hanya lewat REST dengan Bearer) |
| `News` | judul, isi, kategori, gambar, tanggal terbit, penulis |
| `ActivityLog` | jejak aksi admin (siapa, aksi, deskripsi) |
| `Delivery` | antrean pesan WhatsApp/email |

Pilihan desain yang bisa dijelaskan di presentasi:
- **NIK dan KK terenkripsi AES-256-GCM.** NIK tetap bisa dicek unik lewat `nik_hash`. Hanya bentuk tersamar yang ditampilkan (`3603 •••• •••• 0001`).
- **Formulir bantuan dinamis.** Struktur formulir disimpan sebagai JSON di program, jadi program baru tidak butuh perubahan kode. Jenis field: `TEXT`, `NUMBER`, `MULTILINE`, `CHOICE`.
- **Batas unik di database** (`uq_user_activity`, `uq_user_program`) sebagai pertahanan terakhir atas pendaftaran ganda.

## 9. Alur bisnis dan aturan

### 9.1 Daftar akun dan verifikasi warga
1. Warga mendaftar (`register`). NIK dan KK dienkripsi. NIK ganda ditolak lewat `nik_hash`.
2. Status awal `PENDING`. Warga bisa login dan membaca berita, tetapi **tidak** bisa mendaftar kegiatan atau mengajukan bantuan (aturan **BR-01**). Server menjawab 403 "Akun Anda belum diverifikasi admin desa.".
3. Admin Penuh memeriksa di menu Verifikasi Warga lalu memilih **setujui** (`VERIFIED`) atau **tolak** (`REJECTED`, alasan wajib).
4. Warga diberi pemberitahuan lewat riwayat dan WhatsApp/email.

### 9.2 Kegiatan desa
- Admin membuat kegiatan dengan **kuota**.
- Warga terverifikasi mendaftar. Penolakan terjadi bila: kegiatan dibatalkan, sudah lewat, sudah terdaftar, atau **kuota penuh**.
- **Anti kelebihan kuota:** pendaftaran berjalan dalam transaksi dengan penguncian baris (`SELECT … FOR UPDATE`), sehingga dua pendaftar bersamaan tidak bisa merebut kursi terakhir.
- **Pembatalan oleh warga** hanya boleh sampai **24 jam sebelum kegiatan mulai**.
- Admin boleh mengubah kuota, tetapi tidak di bawah jumlah pendaftar saat ini.
- Kegiatan yang sudah punya pendaftar **tidak boleh dihapus**, hanya dibatalkan. Pembatalan mengabari pendaftar lewat WhatsApp, cadangan email.

### 9.3 Bantuan sosial
Contoh program pada data awal: *Bantuan Ibu Hamil & Menyusui*, *BLT Dana Desa*, *Bantuan Rehabilitasi Rumah*.

1. Admin membuat **program** berisi syarat, formulir dinamis, daftar dokumen wajib, dan periode.
2. Warga terverifikasi mengisi formulir dan mengunggah dokumen. Jawaban dan dokumen divalidasi sesuai definisi program.
3. Aturan: periode harus masih terbuka, dan **tidak boleh ada pengajuan ganda** pada program yang sama.
4. Status pengajuan:

```
SENT ──► VERIFYING ──► APPROVED   (final)
  │          │    └──► REJECTED   (final, alasan wajib)
  └──────────┴───────► NEEDS_FIX (alasan wajib) ──► warga kirim ulang ──► SENT
```

- Admin memilih status dari `VERIFYING`, `NEEDS_FIX`, `APPROVED`, `REJECTED`.
- `APPROVED` dan `REJECTED` **final**, tidak bisa diubah lagi.
- Alasan **wajib** untuk `NEEDS_FIX` dan `REJECTED`.
- Hanya status `NEEDS_FIX` yang boleh dikirim ulang. Dokumen lama berlabel sama diganti.
- Setiap perubahan dicatat di **riwayat status** dan **log aktivitas admin**. Warga menerima pemberitahuan lewat WhatsApp, cadangan email.
- Program yang sudah punya pengajuan tidak boleh dihapus, hanya dinonaktifkan.

### 9.4 Lupa sandi (OTP)
- Kode **6 digit**, berlaku **5 menit**, maksimal **5 percobaan**.
- Dikirim lewat WhatsApp, cadangan email, lewat antrean di latar belakang.
- Isi OTP dihapus dari database setelah pesan diproses. Di database hanya tersimpan hash kode.

### 9.5 Kelola pengguna (Super Admin)
- CRUD akun pegawai, ubah peran, nonaktifkan atau aktifkan akun, reset sandi.
- Menonaktifkan akun **mencabut semua sesi**.
- Pagar keselamatan: tidak boleh mengubah peran, menonaktifkan, atau menghapus akun sendiri. **Harus tersisa minimal satu Super Admin aktif.**
- Data identitas warga tidak diedit dari menu ini. Alurnya lewat Verifikasi Warga.

## 10. Pemberitahuan dan pengiriman

**Tiga tingkat** (`app/services/notification.go`):

| Tingkat | Fungsi | Hasil | Dipakai untuk |
|---|---|---|---|
| 1 | `Notify`, `NotifyTarget` | Riwayat dalam aplikasi + push FCM | pendaftaran kegiatan, berita |
| 2 | `NotifyExternal`, `NotifyTargetExternal` | Tingkat 1 + WhatsApp (cadangan email) | status bantuan, verifikasi akun, kegiatan dibatalkan |
| 3 | `Broadcast` | Saluran menurut `NOTIFY_BROADCAST_CHANNELS` (default email) | kegiatan baru, pengumuman |

**Antrean (`Delivery`):**
- Pesan masuk tabel dulu, lalu pekerja goroutine memprosesnya (tiap 2 detik atau saat dibangunkan). Pesan tidak hilang saat server restart.
- Ada percobaan ulang dengan jeda bertahap. OTP diprioritaskan di atas siaran.
- **Batas email harian** (`EMAIL_DAILY_LIMIT`, default 300). Kelebihannya ditunda ke besok, tidak dibuang.
- **Fallback:** WhatsApp gagal atau tidak aktif, lalu pindah ke email.
- Email kontak warga baru dipakai setelah **dikonfirmasi kode**, supaya orang lain tidak bisa mendaftarkan email warga dan menerima kabar bantuannya. Permintaan kode dibatasi 5 per jam per warga.
- Admin hanya melihat tujuan yang disamarkan dan tidak melihat isi pesan.

**Soal "gratis":**
- **Email:** SMTP penyedia gratis. Brevo menyebut 300 email per hari (angka bisa berubah, cek halaman harga mereka).
- **WhatsApp: tidak ada jalur resmi yang gratis.** Jalur resmi Meta berbayar per pesan. Alternatif gateway tidak resmi berisiko nomor diblokir. Konektornya generik (`WHATSAPP_DRIVER=gateway`, diatur lewat `.env`). Karena itu OTP selalu punya cadangan email.
- Konfigurasi default `EMAIL_DRIVER=log` dan `WHATSAPP_DRIVER=off` **tidak mengirim pesan sungguhan**.

## 11. Keamanan

| Ancaman | Pertahanan |
|---|---|
| Pencurian token dari DB | Token opaque, yang disimpan hanya hash SHA-256. Bisa dicabut |
| Kebocoran NIK/KK | AES-256-GCM. Tampilan tersamar |
| Tebak sandi | bcrypt, pembatas laju login 5 per menit per IP+identitas, pesan galat sama untuk NIK salah dan sandi salah |
| Bypass pembatas lewat GraphQL | REST dan GraphQL **memakai satu objek pembatas laju** |
| Eskalasi hak | Directive per field, pagar Super Admin |
| Pendaftaran ganda dan kuota | Batas unik di DB, transaksi dan kunci baris |
| XSS pada panel | CSP ketat, helper `h()` tanpa `innerHTML` |
| Akses dokumen pemohon | Berkas privat, hanya lewat REST dengan Bearer. Pemohon dan admin saja |
| Akun dinonaktifkan | Sesi dicabut, login ditolak |
| Rahasia | `.env` tidak di-commit, `bin/setup` mengacak `APP_KEY` dan sandi DB. **Jangan ganti `APP_KEY` setelah ada data** |

Batas laju lain: registrasi 10 per menit per IP, OTP 5 per menit per IP. Kode galat GraphQL: `UNAUTHENTICATED`, `FORBIDDEN`, `NOT_FOUND`, `VALIDATION`, `BUSINESS_RULE`, `RATE_LIMITED`, `INTERNAL`. Di REST, aturan bisnis yang dilanggar menghasilkan HTTP **422**, validasi 422, tidak ditemukan 404, belum login 401, dilarang 403.

## 12. API

### REST (`/api/v1`, untuk Flutter)
- Publik: `POST auth/register`, `auth/login`, `auth/forgot-password`, `auth/reset-password`.
- Login: `auth/logout`, `GET/PATCH me`, `POST me/photo`, `me/device-token` (POST/DELETE), `news`, `news/{id}`, `activities`, `activities/{id}`, `me/activities`, `aid-programs`, `aid-programs/{id}`, `me/applications`, `applications/{id}`, `applications/{id}/documents/{doc}`, `notifications`, `notifications/unread-count`, `notifications/read-all`, `notifications/{id}/read`.
- Khusus warga terverifikasi: `POST/DELETE activities/{id}/register`, `POST aid-programs/{id}/applications`, `POST applications/{id}/resubmit`.
- Lain: `GET /healthz` (cek DB), `GET /storage/*` (berkas publik, tanpa daftar isi folder).

### GraphQL (`POST /graphql`, dipakai panel)
Skema lengkap: `Backend/desaku-go/app/graphql/schema/schema.graphqls`. Ringkasan:
- **Auth:** `login(identifier, password)`, `adminLogin(email, password)`, `register`, `forgotPassword`, `resetPassword`, `logout`.
- **Warga:** `me`, `news`, `activities`, `aidPrograms`, `myApplications`, `notifications`; mutasi `registerForActivity`, `cancelActivityRegistration`, `submitApplication`, `resubmitApplication`, `setNotificationPrefs`, `requestEmailVerification`, `confirmEmail`.
- **Staff:** `adminDashboard(range)`, kelola kegiatan dan berita (CRUD + `cancelActivity`, `activityParticipants`).
- **Admin:** `residents`, `approveResident`, `rejectResident`, CRUD program bantuan, `adminApplications`, `changeApplicationStatus`, `activityLogs`, `deliveries`, `retryDelivery`.
- **Super Admin:** `users`, `createAdminUser`, `updateUser`, `setUserDisabled`, `resetUserPassword`, `deleteAdminUser`, `systemInfo`.
- Unggah berkas memakai scalar `Upload` (multipart).
- Playground aktif di `GET /graphql` hanya bila `GRAPHQL_PLAYGROUND=true`. Matikan di produksi.

## 13. Infrastruktur dan cara menjalankan

Layanan Docker Compose: `app` (Go, distroless, non-root, `read_only`, `cap_drop ALL`, healthcheck) dan `db` (MySQL 8.4, volume `db_data`). `phpmyadmin` hanya muncul dengan profil `tools`. Redis dan replica MySQL dari versi Laravel **tidak dipakai lagi**.

```bash
cd /home/umam/pemob/Backend/desaku-go
bin/setup                       # sekali: membuat .env (APP_KEY dan sandi acak)
docker compose up -d --build
bin/artisan db:seed             # opsional, data contoh (ditolak di production)
bin/test                        # menjalankan 54 tes
```

Panel: `http://localhost:8000/admin/` · Health: `http://localhost:8000/healthz`.
Buat admin di produksi: `bin/artisan admin:create "Nama" email sandi super_admin`.

**Akun demo (hanya development):**

| Peran | Login | Sandi |
|---|---|---|
| Warga terverifikasi | NIK `3603010101900001` | `demo1234` |
| Warga menunggu verifikasi | NIK `3603010303920003` | `demo1234` |
| Super Admin | `super@desaku.test` | `super1234` |
| Admin penuh | `admin@desaku.test` | `admin1234` |
| Admin konten | `konten@desaku.test` | `konten1234` |

## 14. Status jujur: apa yang sudah dan belum (WAJIB dibaca sebelum menulis laporan)

### Sudah dan terbukti
- **54 fungsi tes** untuk REST, GraphQL, unggah berkas, hak akses per peran, antrean pengiriman, dan panel. Lulus pada pemeriksaan terakhir di SQLite.
- Dua aturan penting diuji dengan **merusaknya sengaja** (status final tidak bisa diubah, batas percobaan login GraphQL). Tes gagal dengan benar.
- Biner sungguhan dijalankan: migrasi, seed, login akun demo lewat REST.
- Panel diperiksa dengan Chrome headless (Beranda terang dan gelap, Pengguna dan Peran, Kondisi Sistem, Admin Konten).
- Bug nyata yang ditemukan dan diperbaiki: admin tidak bisa membuka dokumen pemohon, login warga nonaktif sempat lolos, berita terbaru kosong untuk admin.

### Belum terbukti atau belum ada (jangan klaim selesai)
1. **Docker dan MySQL belum pernah dijalankan.** Daemon Docker Desktop macet di sisi Windows. Semua tes memakai SQLite. Penguncian baris `FOR UPDATE` untuk kuota **belum terbukti di MySQL**.
2. **Email dan WhatsApp belum diuji dengan penyedia sungguhan.** Hanya dengan pengirim palsu, termasuk skenario fallback.
3. **Push FCM belum diuji** dengan project Firebase. Di Flutter belum ada paket `firebase_messaging`, sehingga token perangkat belum didaftarkan.
4. **Flutter belum sepenuhnya tersambung ke backend.** Yang tersambung: login, daftar, profil dasar, berita. Yang **masih data contoh** (komentar `TODO(backend)`): daftar kegiatan, pengajuan bantuan, lupa sandi (OTP di-hardcode `123456`), edit profil, serta sebagian notifikasi. Layar tidak diperiksa satu per satu.
5. **Panel admin belum diuji klik oleh manusia.** Hanya lewat tes otomatis, API, dan tangkapan layar. **Tampilan mobile/responsif belum terverifikasi.**
6. **Data lama Laravel tidak otomatis pindah.** Format enkripsi NIK/KK dan sandi berbeda, jadi perlu skrip migrasi khusus yang belum ada.
7. **Pembatas laju hanya berlaku per proses**, aman untuk satu instance saja.
8. **HTTPS belum disiapkan** untuk produksi.
9. **Belum ada ekspor rekap** (CSV/PDF) peserta kegiatan dan pengajuan bantuan, serta laporan untuk Kepala Desa.
10. **Diagram Mermaid di `docs/` belum pernah dirender** (tidak ada Node atau browser untuk memeriksanya). Jika ada yang gagal tampil, perbaiki sintaksnya di mermaid.live.
11. **Belum ada commit git** untuk folder `desaku-go` dan `Belajar` saat berkas ini ditulis (statusnya untracked).

## 15. Di mana memeriksa fakta

| Pertanyaan | Berkas |
|---|---|
| Semua endpoint | `Backend/desaku-go/routes/routes.go` |
| Skema GraphQL | `Backend/desaku-go/app/graphql/schema/schema.graphqls` |
| Tabel dan relasi | `Backend/desaku-go/app/models/models.go` |
| Aturan kegiatan | `app/services/activity.go` |
| Aturan bantuan dan mesin status | `app/services/aid.go` |
| Login, OTP | `app/services/auth.go` |
| Pengguna dan peran | `app/services/users.go` |
| Antrean dan fallback | `app/services/delivery.go`, `senders.go`, `notification.go` |
| Data dashboard | `app/services/dashboard.go` |
| Panel | `web/admin/app.js`, `charts.js`, `app.css` |
| Konfigurasi | `.env.example`, `config/config.go` |
| Tes | `Backend/desaku-go/tests/` |
| Cara menjalankan | `Backend/desaku-go/README.md` |
| **Diagram dan bahan laporan** (ERD, use case, activity, class, black box, implementasi) | `Backend/desaku-go/docs/` (indeks di `docs/README.md`; diagram berformat Mermaid) |
| Penjelasan pembelajaran per topik | `/home/umam/pemob/Belajar/` (materi 00–15) |
| Klien Flutter | `Frontend/desaku/lib/core/api_client.dart`, `app_state.dart`, `models.dart` |

---

## 16. Panduan untuk AI: membuat laporan akhir dan PPT

### Prinsip
- Gunakan hanya fakta di berkas ini. Bila butuh angka lain, **periksa kode**, jangan mengarang.
- Tulis **status jujur** (bagian 14) dalam laporan. Jangan menulis "sistem sudah berjalan di produksi" atau "Flutter sudah terintegrasi penuh".
- Jangan menaruh nilai dari `.env`, `APP_KEY`, atau sandi nyata di dokumen. Akun demo di bagian 13 boleh disebut sebagai akun **contoh pengembangan**.
- Bahasa Indonesia baku, ringkas, dan kalimat aktif.

### Kerangka laporan akhir (usulan)
1. Pendahuluan: latar belakang, rumusan masalah, tujuan, batasan (bagian 1–2).
2. Analisis kebutuhan: aktor dan peran, kebutuhan fungsional, aturan bisnis (bagian 3, 4, 9).
3. Perancangan: arsitektur, alasan teknologi, model data, API (bagian 5, 6, 8, 12).
4. Implementasi: struktur proyek, fitur kunci (transaksi kuota, enkripsi NIK, antrean pengiriman, grafik dashboard).
5. Keamanan (bagian 11).
6. Pengujian: 54 tes, uji mutasi manual, Chrome headless, dan keterbatasan (bagian 14).
7. Hasil dan pembahasan: apa yang sudah jalan, apa yang belum.
8. Kesimpulan dan saran: sambungkan Flutter ke API, uji MySQL dan Docker, ekspor rekap, HTTPS, skrip migrasi data, FCM.
9. Lampiran: diagram alur, daftar endpoint, skema GraphQL, akun demo.

### Kerangka PPT (±12–14 slide)
1. Judul dan identitas
2. Masalah di desa
3. Solusi: DesaKu dalam satu gambar (tiga pengguna: warga, pegawai, Super Admin)
4. Peran dan hak akses (tabel bagian 3)
5. Fitur aplikasi warga
6. Fitur panel admin (sertakan tangkapan layar Beranda)
7. Alur bisnis bantuan sosial (diagram status bagian 9.3)
8. Alur kegiatan dan anti kelebihan kuota
9. Arsitektur sistem (diagram bagian 5)
10. Kenapa Go dan GraphQL (migrasi dari Laravel)
11. Keamanan data warga
12. Pemberitahuan WhatsApp/email dengan fallback dan sisi biayanya
13. Pengujian dan status jujur
14. Rencana lanjutan dan penutup

Tiap slide: satu pesan utama, maksimal 5 butir, satu visual. Diagram yang sudah siap pakai ada di bagian 5 dan 9.3.

### Visual yang bisa diambil dari proyek
- Beranda panel admin berisi KPI, grafik garis, donat, dan batang bertumpuk (jalankan server lalu ambil tangkapan layar, atau minta pengguna).
- Diagram arsitektur dan status (salin dari berkas ini).
- Tabel peran dan tabel pertahanan keamanan.
