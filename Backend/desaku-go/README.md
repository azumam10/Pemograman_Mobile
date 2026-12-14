# DesaKu Backend (Go + GraphQL)

Backend baru DesaKu. Ditulis dengan **Go**, berstruktur seperti Laravel (route → controller/resolver → service → model),
dan memakai **GraphQL** sebagai API utama. Backend Laravel lama (`../desaku`) tidak diubah.

**Aplikasi Flutter tidak perlu diubah.** Backend ini juga melayani REST `/api/v1/*` dengan bentuk JSON yang
identik dengan Laravel, di port yang sama (8000). REST dan GraphQL memanggil *service* yang sama, jadi aturan bisnisnya
tidak bisa berbeda.

| Alamat | Fungsi |
|---|---|
| `POST /graphql` | GraphQL (API utama, juga untuk panel admin) |
| `GET /graphql` | Playground (hanya saat `GRAPHQL_PLAYGROUND=true`) |
| `/api/v1/*` | REST kompatibel dengan Flutter lama |
| `/storage/*` | Berkas publik (foto profil, gambar berita) |
| `GET /admin/` | **Panel pegawai desa** (web) |
| `GET /healthz` | Pemeriksaan kesehatan |

## Menjalankan

```bash
bin/setup                          # sekali: buat .env (APP_KEY + kata sandi acak)
docker compose up -d --build       # app + MySQL (tabel dibuat otomatis, AUTO_MIGRATE=true)
bin/artisan db:seed                # data contoh (hanya development)
bin/test                           # 54 tes otomatis (SQLite, tidak menyentuh MySQL)
docker compose --profile tools up -d phpmyadmin   # opsional, http://localhost:8080
```

Tanpa Docker (butuh Go 1.26+, memakai SQLite):

```bash
export APP_KEY=$(go run ./cmd/artisan key:generate) DB_CONNECTION=sqlite
go run ./cmd/artisan migrate:fresh --seed
go run ./cmd/server                # http://localhost:8000
```

**Alamat API dari Flutter** tidak berubah: emulator Android `http://10.0.2.2:8000/api/v1`, HP asli
`http://<IP-laptop>:8000/api/v1` (set `APP_BIND=0.0.0.0` di `.env`).

**Akun contoh (hanya development, sama dengan backend lama)**

| Peran | Login | Sandi |
|---|---|---|
| Warga terverifikasi | NIK `3603010101900001` | `demo1234` |
| Warga menunggu verifikasi | NIK `3603010303920003` | `demo1234` |
| Super Admin | `super@desaku.test` | `super1234` |
| Admin penuh | `admin@desaku.test` | `admin1234` |
| Admin konten | `konten@desaku.test` | `konten1234` |

Perintah `artisan`: `key:generate`, `migrate`, `migrate:fresh [--seed]`, `db:seed`, `admin:create <nama> <email> <sandi> [admin|content_admin]`.
`migrate:fresh` dan `db:seed` ditolak saat `APP_ENV=production`.

## Panel pegawai desa

Buka `http://localhost:8000/admin/` lalu masuk dengan akun admin (lihat tabel akun contoh).

Menu dikelompokkan: **Layanan Warga** (verifikasi, pengajuan, program), **Konten & Kegiatan**, **Komunikasi**, dan
**Administrasi**. Beranda berisi KPI, grafik tren warga baru dan pengajuan (rentang 7/30/90 hari), komposisi status
(donat), pengajuan per program, dan keterisian kegiatan. Tiap grafik punya tombol **Tabel** untuk melihat angkanya, tooltip
saat diarahkan atau difokus keyboard, dan mode terang/gelap.

| Peran | Akses |
|---|---|
| **Super Admin** | semua fitur Admin + menu **Pengguna & Peran** dan **Kondisi Sistem** |
| **Admin** | Beranda, Verifikasi Warga, Pengajuan, Program, Kegiatan, Berita, Pengiriman Pesan, Log |
| **Admin Konten** | Beranda, Kegiatan, Berita |

**Pengguna & Peran (khusus Super Admin):** buat akun pegawai, ubah nama/email/peran, reset kata sandi, nonaktifkan/aktifkan
akun (pegawai maupun warga), hapus akun pegawai. Pagar pengaman: tidak bisa mengubah, menonaktifkan, atau menghapus akun
sendiri; selalu tersisa minimal satu Super Admin aktif; mengubah peran, mereset sandi, atau menonaktifkan akun langsung
mencabut semua sesinya; akun warga hanya bisa dinonaktifkan (datanya dipakai pengajuan dan kegiatan). **Kondisi Sistem**
menampilkan lingkungan, saluran pengiriman, jumlah data, dan peringatan konfigurasi berbahaya (mis. debug menyala di
production). Super Admin pertama dibuat lewat `bin/artisan admin:create "Nama" email sandi super_admin`.

Pembatasan peran dijaga **server** (directive GraphQL `@staff`, `@admin`, `@superAdmin`), bukan hanya disembunyikan di menu.
Panel berupa HTML/JS statis yang ditanam di biner Go (tanpa Node, tanpa langkah build) dan memanggil GraphQL yang sama
dengan klien lain. Semua teks dirender tanpa `innerHTML` dan CSP melarang skrip inline, sehingga isian warga tidak bisa
menyuntikkan skrip. Token disimpan di `sessionStorage` (hilang saat tab ditutup).

## OTP dan pemberitahuan (WhatsApp / email)

Pesan masuk **antrean di database** (tidak hilang saat server restart), lalu dikirim pekerja latar belakang dengan
percobaan ulang. Aturan saluran:

| Pesan | Saluran |
|---|---|
| Kode OTP (lupa sandi), konfirmasi email | WhatsApp dulu; bila tidak tersedia atau gagal, **email** |
| Status pengajuan bantuan, akun diverifikasi/ditolak, kegiatan dibatalkan | WhatsApp dulu, cadangan email, **dan** tetap masuk ke notifikasi di aplikasi |
| Kegiatan baru, pengumuman (siaran massal) | `NOTIFY_BROADCAST_CHANNELS` (default hanya **email**) |

Warga dapat memilih saluran lewat GraphQL (`setNotificationPrefs`) dan menambah email lewat `requestEmailVerification`
lalu `confirmEmail`. Email baru dipakai **setelah dikonfirmasi dengan kode**, supaya tak ada yang bisa memasukkan email
orang lain dan menerima kabar bantuannya. Nomor WhatsApp memakai nomor HP akun.

**Email gratis (disarankan, resmi dan stabil):** pakai SMTP penyedia gratis. Brevo menyebut paket gratis 300 email per hari
tanpa batas waktu; SMTP2GO dan Mailgun juga punya paket gratis dengan batas lebih kecil. Batas itu berubah-ubah, jadi cek
halaman harga penyedia sebelum dipakai. Isi `EMAIL_DRIVER=smtp` dan kredensial di `.env`. `EMAIL_DAILY_LIMIT` menjaga agar
kuota harian tidak terlampaui: sisanya ditunda ke besok, bukan dibuang. Gmail dengan sandi aplikasi bisa dipakai untuk uji
coba, tetapi tidak cocok untuk produksi.

**WhatsApp:** tidak ada jalur WhatsApp **resmi** yang gratis untuk pengiriman OTP/notifikasi. WhatsApp Business Platform
milik Meta menagih per pesan template (di Indonesia sekitar US$0,025 untuk utility/authentication per sumber pihak ketiga
yang saya baca; angka itu belum diverifikasi ke Meta dan perlu dicek di halaman harga resmi). Alternatifnya gateway
tidak resmi yang memakai nomor WhatsApp biasa. Backend ini menyediakan konektor HTTP generik (`WHATSAPP_DRIVER=gateway`,
nama field dan header bisa diatur di `.env`) sehingga tidak terkunci ke satu penyedia. **Risiko gateway tidak resmi:**
melanggar ketentuan WhatsApp, nomor pengirim bisa diblokir kapan saja, dan layanan bisa berhenti tanpa pemberitahuan.
Karena itu OTP selalu punya cadangan email, dan siaran massal tidak memakai WhatsApp secara default. Saya belum
memverifikasi paket gratis maupun format API penyedia mana pun, jadi konektornya belum diuji dengan gateway sungguhan.

Pengaman: OTP maksimal 5 kode per jam per warga (mencegah nomor dibanjiri), isi OTP dihapus dari database setelah
diproses, alamat email dibersihkan dari karakter CR/LF (anti header injection), login SMTP ditolak bila tanpa enkripsi,
dan tampilan admin hanya menunjukkan tujuan yang disamarkan (`6281•••••890`) tanpa isi pesan.

## Struktur (padanan Laravel)

```
cmd/server/        titik masuk server          (public/index.php)
cmd/artisan/       perintah operasional        (artisan)
config/            pembacaan .env              (config/*.php)
routes/            semua rute HTTP             (routes/api.php, web.php)
app/enums/         status, peran, kategori     (app/Enums)
app/models/        tabel + metode turunan      (app/Models)
app/services/      ATURAN BISNIS               (app/Services)  ← otak aplikasi
app/graphql/       skema, resolver, directive  (resolver = controller GraphQL)
app/http/          middleware, REST v1, resource JSON
app/support/       galat, validasi, enkripsi, helper
database/          koneksi, migrasi, seeder    (database/)
tests/             tes end-to-end              (tests/Feature)
```

Alur satu permintaan: `middleware (token → user)` → `directive/guard (peran)` → `resolver/controller (tipis)` →
`service (validasi + aturan bisnis + transaksi)` → `model`.

## GraphQL

Skema ada di `app/graphql/schema/schema.graphqls`. Setelah mengubahnya jalankan `bin/generate` (gqlgen).

**Autentikasi:** `mutation { login(identifier:"3603…", password:"…") { token } }` (warga) atau `adminLogin(email, password)`
(admin). Lalu kirim header `Authorization: Bearer <token>`.

**Hak akses** dijaga directive di skema: `@auth` (login), `@verified` (warga terverifikasi, BR-01), `@staff` (admin
penuh atau konten), `@admin` (admin penuh). Peta hak akses mengikuti panel admin lama: admin konten hanya kegiatan
dan berita.

```graphql
# warga
query { aidPrograms { id name isOpen myApplicationId requiredDocuments formFields { key label kind options } } }
mutation { registerForActivity(activityId: "1") { registered remaining isRegistered } }

# admin
query { adminDashboard(range: 30) { kpi { pending waiting waitingLate } statusParts { label value color } } }
mutation { changeApplicationStatus(applicationId: "7", status: NEEDS_FIX, reason: "KK buram") { status history { status time } } }
```

**Unggah berkas** memakai spesifikasi *graphql-multipart-request*. `submitApplication(programId, answers, documents)`
menerima `documents: [{index, file}]`; `index` = urutan di `requiredDocuments`. Contoh lengkap ada di
`tests/graphql_test.go` (`TestGraphQLMultipartUploadSubmitApplication`).

**Galat** selalu membawa `extensions.code`; klien cukup memeriksa kode, bukan teks pesan:
`UNAUTHENTICATED` · `FORBIDDEN` · `NOT_FOUND` · `VALIDATION` (+ `extensions.fields`) · `BUSINESS_RULE` ·
`RATE_LIMITED` · `INTERNAL`. Galat tak terduga tidak membocorkan detail ke klien (hanya dicatat di log server).

**Unduh dokumen pengajuan** tetap lewat REST (`ApplicationDocument.downloadUrl`, butuh header Bearer), karena GraphQL
tidak cocok untuk aliran berkas.

## Perbedaan dengan backend Laravel lama

| Hal | Laravel lama | Go baru |
|---|---|---|
| API | REST | GraphQL (utama) + REST kompatibel |
| Panel admin | Halaman web Blade | HTML/JS statis di `/admin/`, memakai GraphQL |
| Infrastruktur | Nginx, PHP-FPM, MySQL master + replica, Redis, queue, scheduler | App (1 biner) + MySQL |
| Antrean push | Redis queue | Goroutine di dalam proses (antrean memori, 3 percobaan) |
| Sesi | Cookie (admin), token (mobile) | Token untuk semuanya |
| Pembatas laju | Redis | Memori proses |
| Enkripsi NIK/KK | AES-256-CBC (Laravel), kunci `APP_KEY` | AES-256-GCM, kunci turunan `APP_KEY` |
| Migrasi | File migrasi | `AutoMigrate` GORM dari struct model |

## Yang perlu diketahui sebelum dipakai sungguhan

1. **Panel admin sudah ada**, tetapi baru diuji lewat Chrome headless dan tes otomatis (query-nya divalidasi terhadap
   skema). Klik-klik tombol (mis. unggah gambar berita, form program) belum dicoba satu per satu oleh manusia.
2. **Data lama tidak otomatis pindah.** Skema tabel mirip, tetapi NIK/KK memakai enkripsi dan kunci berbeda, dan
   password/token berformat berbeda. Migrasi data dari MySQL Laravel butuh skrip khusus (dekripsi dengan `APP_KEY`
   lama, enkripsi ulang). Belum dibuat.
3. **Dockerfile dan `docker-compose.yml` belum pernah dijalankan** (Docker tidak tersedia di mesin tempat kode ini
   ditulis). Kode Go, tes, dan biner sudah diuji dengan SQLite; koneksi **MySQL** belum diuji, termasuk
   `SELECT … FOR UPDATE` pada pendaftaran kegiatan (di SQLite penulisan dipaksa berurutan, jadi tes kuota
   bersamaan belum membuktikan penguncian baris MySQL).
4. **Pembatas laju hanya berlaku per proses.** Aman untuk satu instance. Bila nanti dijalankan lebih dari satu
   instance, pindahkan ke Redis.
5. **Pengiriman email/WhatsApp belum diuji ke penyedia sungguhan.** Logika antrean, cadangan, batas harian, dan
   konektor diuji dengan pengirim palsu dan server HTTP palsu. Koneksi SMTP ke Brevo/Gmail dan gateway WhatsApp belum
   pernah dijalankan. Selama `EMAIL_DRIVER=log` dan `WHATSAPP_DRIVER=off`, tidak ada pesan keluar; `debug_code` OTP tetap
   muncul di respons saat `APP_DEBUG=true`. Push FCM belum diuji dengan Firebase sungguhan, HTTPS belum disiapkan (pasang
   reverse proxy dan set `TRUST_PROXY=true`).
6. **Jangan hilangkan atau ganti `APP_KEY`** setelah ada data: NIK dan KK tidak bisa didekripsi lagi.
7. Di production set `APP_ENV=production`, `APP_DEBUG=false` (kalau tidak, kode OTP ikut dikirim di respons), dan
   `GRAPHQL_PLAYGROUND=false` (mematikan Playground dan introspeksi).
