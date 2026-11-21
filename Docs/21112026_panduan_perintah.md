# Panduan Perintah dan Glosarium

Contekan untuk dipakai sehari-hari. Semua perintah proyek dijalankan dari `Backend/desaku/`
kecuali disebut lain.

## 1. Rutinitas harian

### Mulai bekerja

```bash
cd /home/umam/pemob/Backend/desaku
docker ps                       # Docker hidup? (kalau error, nyalakan Docker dulu)
docker compose up -d            # nyalakan 5 layanan inti
docker compose --profile workers up -d    # (opsional) queue + scheduler
docker compose ps               # periksa: db_master, db_replica, redis harus "healthy"
```

Buka http://localhost:8000/admin untuk memastikan semuanya hidup.

> Container **tidak otomatis menyala** setelah laptop/WSL restart (`RESTART_POLICY=no`).
> Setelah restart, jalankan `docker compose up -d` lagi. Data **tidak hilang** karena ada di volume.
> Mau otomatis? Ubah `RESTART_POLICY=unless-stopped` di `.env`, lalu `docker compose up -d`.

### Selesai bekerja

```bash
docker compose down             # matikan container (data database TETAP aman)
```

⚠️ Jangan tambahkan `-v`. Itu menghapus volume, berarti **seluruh isi database hilang**.

Bila pernah menyalakan queue/scheduler/phpMyAdmin (profile), `down` biasa melewatinya dan jaringan tetap "in use". Gunakan
`docker compose --profile '*' down`, atau tulis `COMPOSE_PROFILES=workers` di `.env` Docker.

### Setelah `git pull` atau pindah komputer

```bash
bin/setup                       # bila .env Docker belum ada
docker compose up -d --build
bin/composer install            # pasang pustaka PHP (folder vendor/ tidak ada di git)
bin/artisan migrate --seed      # buat tabel + data contoh
bin/artisan storage:link
```

Catatan: `src/.env` (berisi `APP_KEY`) **tidak ikut git**; komputer baru butuh `src/.env`
(salin dari `src/.env.example`, lalu `bin/artisan key:generate`). `key:generate` hanya aman di
proyek **baru/kosong**; jangan dijalankan pada database yang sudah berisi NIK.

## 2. Docker Compose

| Tujuan | Perintah |
|---|---|
| Nyalakan (latar belakang) | `docker compose up -d` |
| Nyalakan + build ulang image | `docker compose up -d --build` |
| Status | `docker compose ps` |
| Log satu layanan (ikuti) | `docker compose logs -f nginx` |
| 50 baris log terakhir | `docker compose logs --tail 50 app` |
| Restart satu layanan | `docker compose restart nginx` |
| Hentikan satu layanan | `docker compose stop db_replica` |
| Masuk ke container (shell) | `docker compose exec -u laravel app bash` |
| Jalankan satu perintah | `docker compose exec -u laravel app php -v` |
| Matikan semua | `docker compose down` |
| Matikan + **hapus data** | `docker compose down -v` ⚠️ |
| Lihat variabel lingkungan container | `docker compose exec app env \| sort` |
| Validasi file compose | `docker compose config` |
| Pakai profile | `docker compose --profile workers up -d` |
| phpMyAdmin | `docker compose --profile tools up -d phpmyadmin` → http://localhost:8080 |
| Pemakaian disk Docker | `docker system df` |

Kapan butuh apa:

| Yang kamu ubah | Yang perlu dilakukan |
|---|---|
| Kode Laravel (`src/app`, `routes`, `views`) | Tidak ada (langsung terbaca) |
| `src/.env` | `bin/artisan optimize:clear` |
| `docker-compose.yml` / `.env` Docker | `docker compose up -d` (container dibuat ulang) |
| `docker/nginx/default.conf` | `docker compose restart nginx` |
| `docker/php/Dockerfile`, `local.ini`, `www.conf` | `docker compose up -d --build` |
| `docker/mysql/**/*.cnf` | `docker compose restart db_master db_replica` |

## 3. Skrip `bin/`

| Perintah | Fungsi |
|---|---|
| `bin/setup` | Buat `.env` Docker dengan kata sandi acak (tidak menimpa) |
| `bin/install-laravel` | Pasang Laravel ke `src/` (sekali di awal) |
| `bin/artisan <perintah>` | `php artisan` di dalam container |
| `bin/composer <perintah>` | `composer` di dalam container |
| `bin/npm <perintah>` | `npm` di dalam container |
| `bin/replica-status` | Cek replikasi MySQL |

## 4. Artisan (alat perintah Laravel)

| Tujuan | Perintah |
|---|---|
| Daftar perintah | `bin/artisan list` |
| Jalankan migrasi | `bin/artisan migrate` |
| Status migrasi | `bin/artisan migrate:status` |
| Batalkan migrasi terakhir | `bin/artisan migrate:rollback` |
| **Hapus semua + buat ulang + isi data contoh** ⚠️ | `bin/artisan migrate:fresh --seed` |
| Isi data contoh saja | `bin/artisan db:seed` |
| Lihat semua route API | `bin/artisan route:list --path=api` |
| Lihat semua route admin | `bin/artisan route:list --path=admin` |
| Buat model + migrasi | `bin/artisan make:model Complaint -m` |
| Buat controller | `bin/artisan make:controller Api/V1/ComplaintController` |
| Buat tes | `bin/artisan make:test ComplaintTest` |
| Bersihkan cache konfigurasi/route/view | `bin/artisan optimize:clear` |
| Jalankan tes | `bin/artisan test` |
| Satu file / satu tes | `bin/artisan test tests/Feature/AuthApiTest.php` · `--filter=nama_tes` |
| Konsol interaktif (coba kode PHP) | `bin/artisan tinker` |
| Hubungkan `public/storage` | `bin/artisan storage:link` |
| Jalankan antrean manual | `bin/artisan queue:work` |
| Pekerjaan antrean yang gagal | `bin/artisan queue:failed` |
| Daftar tugas terjadwal | `bin/artisan schedule:list` |

Contoh `tinker` yang berguna untuk belajar:

```bash
bin/artisan tinker
>>> App\Models\User::count()
>>> App\Models\User::findByNik('3603010101900001')->name
>>> App\Models\Activity::withRegisteredCount()->get()->map->registered_count
```

## 5. Composer

| Tujuan | Perintah |
|---|---|
| Pasang semua pustaka sesuai `composer.lock` | `bin/composer install` |
| Tambah pustaka | `bin/composer require nama/paket` |
| Perbarui pustaka | `bin/composer update` |

## 6. Git

| Tujuan | Perintah |
|---|---|
| Apa yang berubah? | `git status` |
| Rincian perubahan | `git diff` |
| Tambah folder tertentu | `git add Backend Docs` |
| Commit | `git commit -m "Tambah ..."` |
| Kirim ke GitHub | `git push` |
| Ambil perubahan | `git pull` |
| Riwayat ringkas | `git log --oneline` |
| Apakah file ini diabaikan? | `git check-ignore -v Backend/desaku/.env` |
| Batalkan `git add` | `git restore --staged <file>` |

Sebelum `git commit`, **selalu** jalankan `git status` dan pastikan tidak ada `.env`, `vendor/`, atau kunci rahasia.

## 7. MySQL dari terminal

```bash
# Masuk ke master sebagai root
docker compose exec db_master sh -c 'MYSQL_PWD="$MYSQL_ROOT_PASSWORD" mysql -uroot desaku'

# Satu query cepat
docker compose exec db_master sh -c 'MYSQL_PWD="$MYSQL_ROOT_PASSWORD" mysql -uroot desaku -e "SHOW TABLES;"'

# Bandingkan jumlah baris master vs replika
docker compose exec db_replica sh -c 'MYSQL_PWD="$MYSQL_ROOT_PASSWORD" mysql -uroot desaku -e "SELECT COUNT(*) FROM users;"'
```

Mengetik kata sandi langsung di perintah (`-pSANDI`) membuatnya terlihat di riwayat shell dan daftar proses;
itu sebabnya kita memakai `MYSQL_PWD` dari lingkungan container.

## 8. Mencoba API

Contoh lengkap ada di `21112026_api_dan_autentikasi.md` bagian 7. Pola dasarnya:

```bash
curl -s -H "Accept: application/json" -H "Authorization: Bearer $TOKEN" http://localhost:8000/api/v1/me
```

## 9. Flutter

**Menjalankan di Chrome** (tanpa emulator; paling ringan untuk laptop):

```bash
cd /home/umam/pemob/Frontend/desaku
flutter run -d web-server --web-port 5000   # lalu buka http://localhost:5000 di Chrome Windows
```

Pastikan backend menyala (`docker compose up -d`). Alamat API otomatis `http://localhost:8000/api/v1` untuk Chrome dan
`http://10.0.2.2:8000/api/v1` untuk emulator Android; ganti dengan `--dart-define=API_BASE_URL=...`.
Tekan **Ctrl+Shift+R** di Chrome bila tampilan tidak berubah setelah kode diganti. Di web, ganti foto profil dan unggah dokumen
belum jalan (butuh `bytes`, bukan `path`).

```bash
cd /home/umam/pemob/Frontend/desaku
flutter pub get                 # unduh dependensi
flutter analyze                 # periksa kode
flutter test                    # 21 tes (tes live dilewati bila backend mati)
flutter run                     # jalankan di emulator / HP
flutter build apk --debug       # bangun file APK
```

## 10. Lokasi penting

| Apa | Di mana |
|---|---|
| Kode backend | `Backend/desaku/src/app/` |
| Route API / admin | `Backend/desaku/src/routes/api.php`, `web.php` |
| Migrasi | `Backend/desaku/src/database/migrations/` |
| Tampilan admin | `Backend/desaku/src/resources/views/admin/` |
| Tes | `Backend/desaku/src/tests/` |
| Log Laravel | `Backend/desaku/src/storage/logs/laravel.log` |
| Dokumen pengajuan (privat) | `Backend/desaku/src/storage/app/private/documents/` |
| Gambar publik (berita, foto) | `Backend/desaku/src/storage/app/public/` |
| `.env` Docker (kata sandi) | `Backend/desaku/.env` |
| `.env` Laravel (`APP_KEY`) | `Backend/desaku/src/.env` |
| Kontrak API ringkas | `Backend/desaku/API.md` |
| Kode Flutter | `Frontend/desaku/lib/` |
| Plugin Figma | `figma-plugin/` |

## 11. Alamat dan akun (development)

| Apa | Nilai |
|---|---|
| Panel admin | http://localhost:8000/admin |
| API | http://localhost:8000/api/v1 |
| phpMyAdmin | http://localhost:8080 |
| Admin penuh | `admin@desaku.test` / `admin1234` |
| Admin konten | `konten@desaku.test` / `konten1234` |
| Warga terverifikasi | NIK `3603010101900001` / `demo1234` |
| Warga menunggu verifikasi | NIK `3603010303920003` / `demo1234` |
| Login phpMyAdmin | user `desaku`, sandi di baris `DB_PASSWORD=` pada `Backend/desaku/.env` |

## 12. Glosarium

| Istilah | Arti singkat |
|---|---|
| **Anchor (`&`/`*`/`<<`)** | Fitur YAML untuk menyalin blok konfigurasi (dipakai di `x-php`) |
| **API** | Antarmuka agar program berbicara dengan program lain (Flutter ↔ backend) |
| **APP_KEY** | Kunci rahasia Laravel untuk enkripsi (NIK/KK) dan HMAC. Jangan hilang/ganti |
| **Artisan** | Alat baris perintah milik Laravel (`php artisan ...`) |
| **Bearer token** | Token yang dibawa di header `Authorization: Bearer ...` |
| **Bind mount** | Folder laptop yang "dicolok" ke container |
| **Binary log (binlog)** | Catatan semua perubahan database; bahan replikasi |
| **Blade** | Mesin templat HTML Laravel (`*.blade.php`) |
| **Cast** | Konversi otomatis tipe kolom di model (tanggal, enum, enkripsi) |
| **Container** | Program yang berjalan terisolasi dari sebuah image |
| **Controller** | Kelas penerima permintaan; tipis, memanggil service |
| **CSRF** | Serangan memalsukan permintaan form; dicegah token `@csrf` |
| **Dependency injection** | Laravel otomatis menyediakan objek yang diminta parameter fungsi |
| **Docker Compose** | Alat mendefinisikan dan menjalankan banyak container sekaligus |
| **Eloquent** | ORM bawaan Laravel: tabel diakses lewat model |
| **Enkripsi** | Mengacak data agar hanya bisa dibuka dengan kunci (bisa dikembalikan) |
| **Enum** | Daftar nilai tetap yang bertipe (mis. `ApplicationStatus`) |
| **FCM** | Firebase Cloud Messaging: layanan push notification Google |
| **FPM (PHP-FPM)** | Pengelola proses PHP yang dipanggil Nginx |
| **GTID** | Nomor unik tiap transaksi MySQL; memudahkan replikasi |
| **Hash** | Pengacakan satu arah (tak bisa dikembalikan); dipakai untuk kata sandi dan token |
| **Healthcheck** | Perintah yang menentukan apakah container sehat |
| **HMAC** | Hash dengan kunci rahasia; dipakai untuk `nik_hash` |
| **Image** | Cetakan/resep untuk membuat container |
| **Job / Queue** | Pekerjaan yang diantrekan dan dikerjakan di latar belakang |
| **JSON** | Format teks pertukaran data (`{"kunci": "nilai"}`) |
| **Middleware** | Penjaga di jalur permintaan (cek login, peran) |
| **Migrasi** | File yang mendefinisikan perubahan struktur database |
| **Model** | Kelas PHP yang mewakili satu tabel |
| **Multipart** | Format permintaan HTTP untuk mengirim berkas |
| **Network (Docker)** | Jaringan virtual antar container |
| **Nginx** | Web server yang menerima permintaan HTTP |
| **ORM** | Memetakan tabel database ke objek kode |
| **Profile (Compose)** | Label agar layanan hanya menyala bila diminta |
| **Race condition** | Hasil salah karena dua proses bersaing pada data yang sama |
| **Rate limit** | Pembatas jumlah permintaan per waktu (cegah tebak sandi) |
| **Replikasi** | Database kedua yang selalu mengikuti database utama |
| **Resource (Laravel)** | Kelas yang membentuk JSON jawaban dari model |
| **REST** | Gaya API: alamat = benda, metode HTTP = kata kerja |
| **Route** | Pemetaan URL ke kode yang menanganinya |
| **Sanctum** | Paket Laravel untuk token login API |
| **Scheduler** | Penjalan tugas terjadwal Laravel (pengganti cron) |
| **Seeder** | Kelas yang mengisi data contoh ke database |
| **Service** | Kelas berisi aturan bisnis (`app/Services`) |
| **Sesi (session)** | Ingatan server tentang siapa yang sedang login di browser |
| **Transaksi** | Beberapa operasi database yang berhasil semua atau batal semua |
| **UID/GID** | Nomor identitas pengguna/grup Linux; disamakan agar file tidak jadi milik root |
| **Validasi** | Memeriksa data masuk sesuai aturan sebelum diproses |
| **Volume** | Penyimpanan Docker yang bertahan walau container dihapus |
| **Wireframe** | Kerangka kasar layar tanpa desain visual |
| **WSL2** | Linux yang berjalan di dalam Windows (tempat proyek ini berada) |

## Cek pemahaman akhir

Kalau kamu bisa menjawab ini tanpa membuka catatan, berarti kamu sudah menguasai intinya:

1. Gambarkan perjalanan `POST /api/v1/activities/3/register` dari Flutter sampai database, sebut tiap komponen yang dilewati.
2. Kenapa NIK perlu dua kolom (`nik` dan `nik_hash`)?
3. Kenapa Nginx tidak boleh bicara langsung dengan MySQL, dan bagaimana Docker menegakkannya?
4. Apa yang terjadi jika dua warga mendaftar ke kursi terakhir bersamaan, dan apa yang mencegah kuota terlampaui?
5. Kenapa server tetap harus memvalidasi walau Flutter sudah memvalidasi?
6. Apa yang harus dicadangkan selain database?
