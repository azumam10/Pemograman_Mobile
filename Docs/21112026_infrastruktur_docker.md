# Infrastruktur Docker DesaKu

Semua file yang dibahas ada di `Backend/desaku/`. Dokumen ini menjelaskan **setiap bagian konfigurasi
Docker: apa isinya, kenapa ditulis begitu, dan bagaimana bagian-bagian itu saling terhubung.**

## 1. Konsep dasar (pakai analogi)

Bayangkan sebuah restoran:

| Istilah Docker | Analogi | Contoh di proyek |
|---|---|---|
| **Image** | Resep + bahan yang sudah ditakar | `mysql:8.4`, `redis:7.4-alpine`, `desaku_php:latest` |
| **Container** | Dapur yang sedang memasak berdasarkan resep itu | `desaku-db_master-1` |
| **Dockerfile** | Cara *membuat* resep sendiri | `docker/php/Dockerfile` |
| **Volume** | Gudang yang tetap ada walau dapurnya dibongkar | `db_master_data` (isi database) |
| **Network** | Interkom antar dapur | `web`, `backend`, `tools` |
| **Docker Compose** | Daftar menu lengkap: dapur mana saja, terhubung bagaimana | `docker-compose.yml` |

Kenapa Docker? Tanpanya kamu memasang PHP 8.4, MySQL, Redis, dan ekstensi-ekstensinya langsung di
laptop. Versi bisa bentrok dengan proyek lain, dan di server nanti kamu harus mengulang semuanya.
Dengan Docker, **seluruh lingkungan tertulis sebagai kode**: siapa pun (kamu, temanmu, server) yang
menjalankan `docker compose up` mendapat lingkungan yang sama.

Kamu sudah mengenal Nginx + PHP di mata kuliah web. Bedanya, dulu semua itu di satu mesin; sekarang
**tiap program berjalan di container-nya sendiri** dan berbicara lewat jaringan Docker.

## 2. Peta layanan

```mermaid
flowchart TB
    Browser["Browser / Flutter<br/>(di laptop)"]
    subgraph web["jaringan: web"]
        nginx["nginx<br/>:8080"]
        app["app (PHP-FPM)<br/>:9000"]
    end
    subgraph backend["jaringan: backend (internal)"]
        db_master[("db_master<br/>MySQL")]
        db_replica[("db_replica<br/>MySQL")]
        redis[("redis")]
        queue["queue worker"]
        scheduler["scheduler"]
        pma["phpmyadmin"]
    end
    subgraph tools["jaringan: tools"]
        node["node (npm)"]
    end
    Browser -- "localhost:8000" --> nginx
    nginx -- "FastCGI" --> app
    app --> db_master
    app --> redis
    db_master -- "replikasi" --> db_replica
    queue --> db_master
    queue --> redis
    scheduler --> db_master
    pma --> db_master
    Browser -. "localhost:8080" .-> pma
```

| Layanan | Image | Fungsi | Menyala secara default? |
|---|---|---|---|
| `nginx` | `nginxinc/nginx-unprivileged:1.27-alpine` | Menerima permintaan HTTP, melayani file statis, meneruskan PHP ke `app` | Ya |
| `app` | `desaku_php:latest` (dibuat dari Dockerfile kita) | Menjalankan Laravel lewat PHP-FPM | Ya |
| `db_master` | `mysql:8.4` | Database utama (baca + tulis) | Ya |
| `db_replica` | `mysql:8.4` | Salinan database yang selalu mengikuti master | Ya |
| `redis` | `redis:7.4-alpine` | Cache, sesi, dan antrean pekerjaan | Ya |
| `queue` | `desaku_php:latest` | Menjalankan pekerjaan antrean (push notification) | **Tidak**, profile `workers` |
| `scheduler` | `desaku_php:latest` | Menjalankan tugas terjadwal Laravel | **Tidak**, profile `workers` |
| `phpmyadmin` | `phpmyadmin:5.2` | Melihat isi database lewat browser | **Tidak**, profile `tools` |
| `node` | `node:22-alpine` | Menjalankan `npm` (bila perlu build aset) | **Tidak**, profile `tools` |

**Profile** adalah label di `docker-compose.yml` (`profiles: [workers]`). Layanan berprofil hanya
menyala kalau diminta: `docker compose --profile workers up -d`. Gunanya agar `docker compose up`
biasa tetap ringan (5 container), dan alat bantu tidak makan RAM ketika tidak dipakai.

## 3. Membedah `docker-compose.yml`

### 3.1 Blok `x-php`: menulis sekali, dipakai tiga kali

```yaml
x-php: &php
  build:
    context: ./docker/php
    args: { HOST_UID: ..., HOST_GID: ... }
  image: desaku_php:latest
  ...
services:
  app:
    <<: *php
  queue:
    <<: *php
    profiles: [workers]
    command: php artisan queue:work redis ...
```

- `x-php:` adalah blok bebas (awalan `x-` diabaikan Compose). `&php` memberi nama **anchor**.
- `<<: *php` menyalin seluruh isi blok itu ke layanan. Tiga layanan PHP (`app`, `queue`, `scheduler`)
  memakai image, volume, dan variabel lingkungan yang sama tanpa menulis ulang. Kalau kamu menambah
  variabel baru, cukup di satu tempat.

### 3.2 Variabel lingkungan yang dikirim ke Laravel

```yaml
environment:
  DB_HOST: db_master
  DB_PASSWORD: ${DB_PASSWORD:?isi DB_PASSWORD di .env (jalankan bin/setup)}
  REDIS_PASSWORD: ${REDIS_PASSWORD:?...}
  CACHE_STORE: redis
  QUEUE_CONNECTION: redis
  SESSION_DRIVER: redis
```

- `DB_HOST: db_master`: di dalam jaringan Docker, **nama layanan menjadi nama host** (DNS otomatis).
  Jadi Laravel menghubungi database dengan `db_master`, bukan `127.0.0.1`.
- `${DB_PASSWORD:?pesan}`: ambil nilai dari file `.env` di folder yang sama. Tanda `:?` berarti
  **wajib ada**; kalau kosong, Compose berhenti dan menampilkan pesan. Ini yang kamu lihat kalau lupa
  menjalankan `bin/setup`. Jauh lebih baik gagal keras daripada diam-diam memakai kata sandi kosong.

### 3.3 Dua file `.env` yang sering bikin bingung

| File | Dibaca oleh | Isi |
|---|---|---|
| `Backend/desaku/.env` | **Docker Compose** | Kata sandi database/Redis, port, UID. Dibuat oleh `bin/setup` |
| `Backend/desaku/src/.env` | **Laravel** | `APP_KEY`, `APP_NAME`, dst. Dibuat saat Laravel dipasang |

Aturan penting: **variabel lingkungan sungguhan mengalahkan isi file `.env` Laravel.** Karena Compose
sudah mengirim `DB_HOST`, `DB_PASSWORD`, dkk. ke container, isi `DB_*` di `src/.env` diabaikan. Itu
sebabnya `src/.env` boleh masih berisi `DB_CONNECTION=sqlite` bawaan tanpa menimbulkan masalah. (Sifat
ini juga yang nanti menjebak tes otomatis; lihat dokumen Keamanan dan pengujian.)

### 3.4 `depends_on` dengan `service_healthy`

```yaml
depends_on:
  db_master:
    condition: service_healthy
```

Urutan menyala yang benar: database harus **siap menerima koneksi**, bukan sekadar "sudah dijalankan".
`service_healthy` menunggu hasil `healthcheck` (bagian 3.7). Tanpa ini, Laravel bisa menyala duluan dan
error karena database belum siap.

### 3.5 `ports`: siapa yang boleh mengakses dari luar

```yaml
ports:
  - "${APP_BIND:-127.0.0.1}:${APP_PORT:-8000}:8080"
```

Format `ALAMAT:PORT_LAPTOP:PORT_CONTAINER`. Default `127.0.0.1` berarti **hanya laptopmu sendiri** yang
bisa membuka `localhost:8000`. Kalau diganti `0.0.0.0` (untuk uji dari HP asli), semua perangkat di
Wi-Fi yang sama bisa mengakses. Hanya `nginx` (dan phpMyAdmin, hanya dari `127.0.0.1`) yang membuka
port. **Database dan Redis tidak membuka port sama sekali**, jadi tidak bisa dijangkau dari luar Docker.

### 3.6 Tiga jaringan

```yaml
networks:
  web:      { driver: bridge }
  backend:  { driver: bridge, internal: true }
  tools:    { driver: bridge }
```

| Jaringan | Anggota | Maksud |
|---|---|---|
| `web` | nginx, app, queue, scheduler | Jalur permintaan HTTP dan akses internet keluar (FCM) |
| `backend` (**internal**) | app, queue, scheduler, db_master, db_replica, redis, phpmyadmin | Tempat data. `internal: true` = tidak punya jalan keluar ke internet dan tidak bisa menerbitkan port |
| `tools` | node, phpmyadmin | Jaringan biasa; dibutuhkan phpMyAdmin dan Node agar port-nya bisa dibuka ke laptop |

Siapa boleh bicara dengan siapa:

| Dari ↓ / ke → | nginx | app | MySQL | Redis |
|---|---|---|---|---|
| **nginx** | – | ✅ | ❌ | ❌ |
| **app** | ✅ | – | ✅ | ✅ |
| **internet / laptop** | ✅ (port 8000) | ❌ | ❌ | ❌ |

Artinya kalau ada celah di web server, penyerang **tidak bisa langsung menyentuh database**, karena
Nginx bahkan tidak berada di jaringan yang sama dengan MySQL. Ini prinsip *defense in depth*:
berlapis-lapis, bukan satu pintu yang dijaga ketat.

### 3.7 `healthcheck`

```yaml
healthcheck:
  test: ["CMD-SHELL", "MYSQL_PWD=\"$$MYSQL_ROOT_PASSWORD\" mysqladmin ping -h 127.0.0.1 -uroot --silent"]
  interval: 10s
  retries: 12
  start_period: 30s
```

Docker menjalankan perintah `test` tiap 10 detik **di dalam container**. Berhasil = `healthy`.
Dua detail halus:

- `$$` di YAML Compose menjadi `$` literal. Tanpa itu, Compose mencoba mengisi variabel itu *dari .env di
  laptop*, padahal yang kita mau adalah variabel *di dalam container*.
- `-h 127.0.0.1` (lewat TCP, bukan socket). Saat pertama dibuat, image MySQL menyalakan server
  sementara tanpa jaringan untuk menjalankan skrip inisialisasi. Dengan memeriksa lewat TCP, kita
  baru dinyatakan `healthy` setelah server **yang sebenarnya** menyala, bukan yang sementara.

### 3.8 Pengamanan per container

```yaml
security_opt: [no-new-privileges:true]   # proses tidak boleh menaikkan hak akses
cap_drop: [ALL]                          # (nginx) cabut semua "kemampuan" khusus Linux
```

Nginx memakai image `nginx-unprivileged`: berjalan sebagai user biasa (bukan root) dan mendengarkan di
port 8080 (port di bawah 1024 butuh hak khusus). Karena itu `ports` memetakan ke `:8080`, bukan `:80`.

### 3.9 `volumes`

```yaml
volumes:
  - ./src:/var/www/html                       # app: kode Laravel (bind mount)
  - ./src/public:/var/www/html/public:ro      # nginx: HANYA folder public, read-only
  - db_master_data:/var/lib/mysql             # database: volume bernama
```

| Jenis | Contoh | Perilaku |
|---|---|---|
| **Bind mount** | `./src:/var/www/html` | Folder laptop "dicolok" ke container. Edit kode di laptop → langsung terlihat di container. Dipakai untuk kode |
| **Volume bernama** | `db_master_data` | Dikelola Docker, bertahan walau container dihapus. Dipakai untuk **data** |
| **`:ro`** | `…:ro` | Read-only; container tidak bisa mengubahnya |

Nginx sengaja hanya melihat `public/` dan `storage/app/public`, bukan seluruh `src/`. Jadi walaupun
Nginx bocor, ia tidak bisa membaca `.env` atau kode aplikasi.

### 3.10 Log

```yaml
logging: { driver: json-file, options: { max-size: "10m", max-file: "3" } }
```

Tanpa batas, log container bisa memenuhi disk. Dengan ini tiap container paling banyak menyimpan 3 file × 10 MB.

## 4. Membedah Dockerfile PHP (`docker/php/Dockerfile`)

```dockerfile
FROM php:8.4-fpm
```
Mulai dari image resmi PHP 8.4 dengan FPM (FastCGI Process Manager, yaitu proses yang menjalankan PHP
untuk Nginx).

```dockerfile
RUN apt-get update && apt-get install -y --no-install-recommends \
        git unzip curl ca-certificates libzip-dev libpng-dev libjpeg-dev libfreetype6-dev libicu-dev \
    && docker-php-ext-configure gd --with-freetype --with-jpeg \
    && docker-php-ext-install -j"$(nproc)" pdo_mysql gd zip intl bcmath exif pcntl opcache \
    && pecl install redis && docker-php-ext-enable redis \
    && rm -rf /var/lib/apt/lists/* /tmp/pear
```

| Ekstensi | Dipakai untuk |
|---|---|
| `pdo_mysql` | Terhubung ke MySQL |
| `gd` | Memproses gambar unggahan (foto profil, gambar berita) |
| `zip`, `intl`, `bcmath` | Dibutuhkan Laravel dan Composer |
| `exif` | Membaca orientasi foto dari kamera HP |
| `pcntl` | Membuat *queue worker* bisa menghentikan pekerjaan yang kelamaan |
| `opcache` | Mempercepat PHP |
| `redis` (via `pecl`) | Berbicara dengan Redis |

Semua dalam **satu `RUN`** supaya menghasilkan satu *layer* dan file sampah (`apt` cache) dihapus
di layer yang sama. Kalau dipecah, file sampah tetap tersimpan di layer sebelumnya dan image membengkak.

```dockerfile
COPY --from=composer:2 /usr/bin/composer /usr/bin/composer
```
*Multi-stage copy*: mengambil biner `composer` dari image resmi Composer tanpa mengunduh dan memasang manual.

```dockerfile
RUN mv "$PHP_INI_DIR/php.ini-production" "$PHP_INI_DIR/php.ini"
COPY local.ini $PHP_INI_DIR/conf.d/zz-local.ini
```
Pakai `php.ini` versi *production* (error tidak ditampilkan ke pengguna, `expose_php` mati), lalu
`local.ini` menimpa hanya yang kita butuhkan (zona waktu, batas unggah 10 MB, memori 256 MB).
Awalan `zz-` memastikan file ini dibaca paling akhir sehingga menang.

```dockerfile
RUN groupadd -o -g ${HOST_GID} laravel && useradd -o -m -u ${HOST_UID} -g laravel laravel
```
Membuat user `laravel` dengan **UID yang sama dengan user WSL kamu (1000)**. Alasannya: file yang
dibuat container (misalnya model hasil `make:model`) harus dimiliki kamu, bukan `root`. Kalau
dimiliki root, kamu tidak bisa mengedit file itu di VS Code tanpa `sudo`.

### `www.conf`: pengaturan PHP-FPM

```ini
user = laravel
group = laravel
listen = 9000
pm = dynamic
pm.max_children = 20
clear_env = no
```

- `user = laravel`: proses worker PHP berjalan sebagai `laravel`, bukan root (induk FPM tetap root
  agar bisa menurunkan hak; ini praktik umum image PHP).
- `listen = 9000`: Nginx menghubungi PHP lewat `app:9000`.
- `pm = dynamic` + `max_children = 20`: jumlah proses PHP naik-turun sesuai beban, maksimal 20.
- **`clear_env = no` sangat penting.** Bawaan PHP-FPM membersihkan semua variabel lingkungan sebelum
  menjalankan skrip, sehingga `DB_HOST`, `DB_PASSWORD` dari Compose *tidak akan terbaca Laravel*.
  Dengan `no`, variabel itu diteruskan.

## 5. Membedah Nginx (`docker/nginx/default.conf`)

```nginx
server {
    listen 8080;
    server_tokens off;
    root /var/www/html/public;
    client_max_body_size 12M;
```
`root` mengarah ke `public/`, satu-satunya folder Laravel yang boleh diakses web.
`server_tokens off` menyembunyikan versi Nginx. `client_max_body_size 12M` menolak unggahan lebih
dari 12 MB sebelum sampai ke PHP.

```nginx
    add_header X-Content-Type-Options "nosniff" always;
    add_header X-Frame-Options "SAMEORIGIN" always;
    add_header Referrer-Policy "strict-origin-when-cross-origin" always;
```
Header keamanan: mencegah browser menebak tipe file (`nosniff`), melarang halaman dipasang di `iframe`
situs lain (`X-Frame-Options`, melawan *clickjacking*).

```nginx
    location / {
        try_files $uri $uri/ /index.php?$query_string;
    }
```
Urutan: "kalau ada file persis itu, sajikan; kalau tidak, serahkan ke `index.php`". Inilah yang membuat
URL cantik seperti `/api/v1/activities` bisa jalan: tidak ada file `activities`, jadi Laravel yang menangani.

```nginx
    location ~ ^/index\.php(/|$) {
        fastcgi_pass app:9000;
        fastcgi_param SCRIPT_FILENAME $realpath_root$fastcgi_script_name;
        fastcgi_hide_header X-Powered-By;
    }
    location ~ \.php$ { return 404; }
    location ~ /\.(?!well-known) { deny all; }
```
- **Hanya `index.php` yang boleh dieksekusi.** File `.php` lain mana pun (misalnya hasil unggahan
  jahat) dijawab 404.
- File tersembunyi (`.env`, `.git`) ditolak, kecuali `.well-known` (dipakai untuk sertifikat HTTPS nanti).

Tambahan (setelah Flutter web dicoba di Chrome):

```nginx
location ^~ /storage/ {
    add_header Access-Control-Allow-Origin "*" always;
    try_files $uri =404;
}
```

Gambar unggahan (gambar berita, foto profil) disajikan langsung oleh Nginx, bukan oleh Laravel. Browser
menolak memuat gambar dari alamat yang berbeda dengan halamannya kecuali server memberi izin lewat header
CORS. Laravel sudah memberi izin itu untuk API, tetapi file statis di `/storage` tidak lewat Laravel,
jadi izinnya ditambahkan di sini. Aplikasi mobile (bukan browser) tidak butuh ini, hanya Flutter web.

## 6. MySQL dan replikasi

### 6.1 Apa itu replikasi?

`db_master` mencatat setiap perubahan (INSERT/UPDATE/DELETE) ke **binary log**. `db_replica` terus
membaca log itu dan menjalankan perubahan yang sama, sehingga isinya selalu mengikuti master.

```mermaid
sequenceDiagram
    participant App as Laravel
    participant M as db_master
    participant R as db_replica
    App->>M: INSERT warga baru
    M->>M: tulis ke binary log
    R->>M: "ada perubahan baru?" (SOURCE_AUTO_POSITION)
    M-->>R: kirim perubahan (lewat SSL)
    R->>R: jalankan perubahan yang sama
```

Gunanya: (1) cadangan hidup, (2) kelak bisa membagi beban baca, (3) latihan memahami konsep yang
dipakai di produksi sungguhan.

**Status sekarang:** replika *aktif dan sehat*, tetapi **Laravel belum membaca darinya**
(`DB_USE_REPLICA=false`). Alasannya: ada jeda sangat kecil sebelum perubahan sampai ke replika. Kalau
login membuat token baru di master lalu permintaan berikutnya dibaca dari replika yang belum
menerimanya, pengguna bisa tiba-tiba "tidak login". Untuk satu desa, satu database sudah sangat cukup.

### 6.2 GTID

`gtid_mode=ON` memberi **nomor unik** pada tiap transaksi (`UUID-server:nomor`). Replika cukup
mengatakan "saya sudah punya transaksi ini sampai nomor sekian, kirim sisanya" (`SOURCE_AUTO_POSITION=1`).
Tanpa GTID kamu harus menyebut nama file log dan posisi byte secara manual, rawan salah.

### 6.3 Skrip inisialisasi

Folder `docker-entrypoint-initdb.d` di image MySQL berisi skrip yang dijalankan **satu kali, saat data
pertama dibuat**.

`docker/mysql/master/init-master.sh`:
1. Membuat user `replicator` yang hanya boleh `REPLICATION SLAVE` (hak minimal).
2. `RESET BINARY LOGS AND GTIDS`: menghapus riwayat inisialisasi dari log.

`docker/mysql/replica/init-replica.sh`:
1. Menunggu master siap (mengetes login sebagai `replicator`, maksimal ±3 menit).
2. `CHANGE REPLICATION SOURCE TO ... SOURCE_SSL=1, SOURCE_AUTO_POSITION=1` lalu `START REPLICA`.
3. `SET PERSIST read_only = ON, super_read_only = ON`: replika tidak boleh ditulisi.

**Kenapa `RESET BINARY LOGS AND GTIDS` di kedua sisi?** Saat pertama dibuat, *masing-masing* server
menjalankan inisialisasi sendiri (membuat user root, database `desaku`, user `desaku`). Kalau
riwayat itu tetap ada, replika akan mencoba menjalankan ulang "buat user desaku" dari master, padahal
user itu sudah ada, lalu **replikasi berhenti dengan error**. Dengan mengosongkan riwayat di kedua
sisi, mereka sepakat memulai dari titik nol yang sama. Hanya perubahan sesudahnya (migrasi, data)
yang direplikasi.

**Kenapa `SET PERSIST`, bukan `SET GLOBAL`?** `SET GLOBAL` hilang saat MySQL restart; `PERSIST`
menyimpannya ke file sehingga replika tetap *read-only* setelah dinyalakan ulang.

### 6.4 File konfigurasi (`conf.d/*.cnf`)

Master: `server-id=1`, `gtid_mode=ON`, `log_bin=mysql-bin`, `binlog_expire_logs_seconds=604800`
(log disimpan 7 hari), `utf8mb4` (mendukung emoji dan aksara lengkap).
Replika sama, dengan `server-id=2` (setiap server dalam replikasi **wajib punya ID berbeda**) dan
`relay_log=relay-bin` (tempat menampung log yang diterima dari master).

### 6.5 Cara memeriksa

```bash
bin/replica-status
# Replica_IO_Running:  Yes   ← replika berhasil terhubung & menerima log
# Replica_SQL_Running: Yes   ← replika berhasil menjalankan perubahan
# Seconds_Behind_Source: 0   ← ketinggalan 0 detik
```

## 7. Redis

```yaml
command: ["sh", "-c", "exec redis-server --requirepass \"$$REDIS_PASSWORD\" --appendonly yes"]
```
- `--requirepass`: Redis **wajib kata sandi**. Redis tanpa sandi adalah celah klasik.
- `--appendonly yes`: perubahan ditulis ke disk sehingga antrean tidak hilang kalau container restart.
- Dipakai untuk tiga hal: **cache**, **sesi login admin**, dan **antrean** pekerjaan.

Kenapa sesi admin di Redis, bukan database? Karena (kalau kelak replika dipakai membaca) sesi yang baru
ditulis bisa belum sampai ke replika. Redis tidak punya masalah itu.

## 8. Skrip bantu `bin/`

| Skrip | Mengerjakan | Perintah aslinya |
|---|---|---|
| `bin/setup` | Membuat `.env` berisi kata sandi acak (`openssl rand -hex 16`), tidak menimpa yang sudah ada | – |
| `bin/install-laravel` | Memasang Laravel ke `src/` (sekali) | `composer create-project` di dalam container, lalu salin ke `src/` |
| `bin/artisan` | Menjalankan `php artisan` di container | `docker compose exec -u laravel app php artisan ...` |
| `bin/composer` | Menjalankan composer di container | `docker compose exec -u laravel app composer ...` |
| `bin/npm` | Menjalankan npm | `docker compose run --rm node npm ...` |
| `bin/replica-status` | Memeriksa replikasi | `SHOW REPLICA STATUS` di `db_replica` |

Kenapa harus lewat container? Karena PHP, MySQL, dan Redis "hidup" di dalam jaringan Docker. `php artisan`
dari WSL tidak bisa menemukan host `db_master`.

## 9. Siklus hidup: perintah yang paling sering dipakai

| Tujuan | Perintah |
|---|---|
| Nyalakan semua | `docker compose up -d` |
| Nyalakan + build ulang image | `docker compose up -d --build` |
| Lihat status | `docker compose ps` |
| Lihat log satu layanan | `docker compose logs -f nginx` |
| Masuk ke container | `docker compose exec -u laravel app bash` |
| Matikan (data aman) | `docker compose down` |
| **Matikan + hapus data database** | `docker compose down -v` ⚠️ |
| Nyalakan queue + scheduler | `docker compose --profile workers up -d` |
| Nyalakan phpMyAdmin | `docker compose --profile tools up -d phpmyadmin` |

**Kapan perlu `--build`?** Hanya kalau `Dockerfile` berubah (menambah ekstensi PHP, misalnya).
Mengubah kode Laravel tidak butuh build karena kode di-*bind mount*. Mengubah `default.conf` Nginx
butuh `docker compose restart nginx`.

⚠️ **`down -v` menghapus volume**, jadi seluruh isi database hilang. Gunakan hanya kalau kamu memang ingin
mulai dari nol. (Kalau begitu, jalankan ulang `bin/artisan migrate:fresh --seed`.)

## 10. Perbandingan dengan konfigurasi SMI-mu

| Aspek | SMI | DesaKu |
|---|---|---|
| Kata sandi | Tertulis di `docker-compose.yml` | Di `.env`, diacak otomatis, tidak di-commit |
| Jaringan | Satu | Tiga; database di jaringan `internal` |
| Port database/Redis | Terbuka ke semua | Tidak terbuka |
| Nginx | Root, membaca seluruh kode | Tanpa hak root, hanya membaca `public/` |
| Redis | Tanpa sandi | Wajib sandi |
| MySQL | 8.0 (sudah EOL), `mysql_native_password` | 8.4 LTS, koneksi replika SSL |
| `read_only` replika | Hilang saat restart | `SET PERSIST` |
| Cron | Cron di dalam container PHP | Service `scheduler` terpisah |
| Nginx `deny` regex | Memblokir `/storage` (merusak file publik) | Dihapus |
| Image PHP | Banyak ekstensi tak terpakai + Node + Xdebug | Hanya yang dipakai |

## Latihan

1. Jalankan `docker compose ps`. Layanan mana yang punya status `healthy`, dan kenapa hanya itu?
2. Coba `docker compose exec app env | grep DB_`. Apa yang kamu lihat, dan dari file mana nilainya datang?
3. Jalankan `docker compose exec nginx nslookup db_master`, lalu `docker compose exec app getent hosts db_master`.
   Mana yang bisa menemukan alamat `db_master`, dan kenapa begitu? (Petunjuk: jaringan.)
4. Matikan replika (`docker compose stop db_replica`), buat data baru lewat API, nyalakan lagi, lalu cek
   `bin/replica-status`. Apa yang terjadi pada `Seconds_Behind_Source`?
5. Ubah `APP_PORT` di `.env` menjadi `8001`, jalankan `docker compose up -d`. Di mana sekarang aplikasi
   bisa dibuka?

## Cek pemahaman

1. Apa beda *image* dan *container*? Beda *bind mount* dan *volume*?
2. Kenapa Laravel memakai `DB_HOST=db_master` dan bukan `localhost`?
3. Apa yang terjadi kalau `clear_env = no` dihapus dari `www.conf`?
4. Kenapa Nginx tidak ada di jaringan `backend`?
5. Kenapa `RESET BINARY LOGS AND GTIDS` dijalankan di kedua server saat inisialisasi?
6. Apa risiko menjalankan `docker compose down -v`?
