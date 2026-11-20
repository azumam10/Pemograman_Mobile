# Catatan Error dan Solusi

Error bukan tanda kamu gagal; itu cara komputer memberi tahu **apa yang belum ia pahami**. Dokumen ini
mencatat error yang **benar-benar terjadi** selama proyek ini dibangun, lengkap dengan cara menemukan
penyebabnya. Bagian akhir berisi error yang sering muncul pada setup seperti ini, beserta jalan keluarnya.

## Cara mendiagnosa: urutan yang berguna

1. **Baca pesan error utuh, pelan-pelan.** Hampir selalu ada kata kuncinya (`permission denied`,
   `must be compatible`, `Too Many Attempts`). Salin kata kuncinya.
2. **Tentukan di lapisan mana error terjadi:** shell/Docker → Nginx → PHP/Laravel → database → aplikasi Flutter.
3. **Lihat lognya:**
   - `docker compose logs -f nginx` / `app` / `db_master`
   - `docker compose exec app tail -n 50 storage/logs/laravel.log`
4. **Kecilkan masalahnya.** Ulangi dengan satu perintah `curl` sederhana, bukan lewat aplikasi lengkap.
5. **Periksa asumsimu.** Variabel apa yang sebenarnya terbaca? (`docker compose exec app env | grep DB_`)
6. **Ubah satu hal dalam satu waktu**, lalu uji lagi.

## Bagian A: Error yang benar-benar terjadi

### A1. `permission denied ... /var/run/docker.sock`

| | |
|---|---|
| **Gejala** | `docker compose up -d --build` → `permission denied while trying to connect to the Docker daemon socket at unix:///var/run/docker.sock` |
| **Penyebab** | Pengguna `umam` *sudah* anggota grup `docker`, tetapi **sesi terminal yang sedang terbuka dimulai sebelum itu**, jadi keanggotaan grup belum berlaku di sesi tersebut |
| **Menemukan** | `id` menampilkan daftar grup sesi ini (tanpa `docker`), sedangkan `getent group docker` menampilkan `docker:x:1001:root,umam` (ada). Perbedaan dua perintah itu adalah petunjuknya. `ls -l /var/run/docker.sock` menunjukkan socket dimiliki grup `docker` |
| **Solusi** | Tutup semua terminal WSL → di PowerShell Windows jalankan `wsl --shutdown` → buka WSL lagi |
| **Pelajaran** | Perubahan keanggotaan grup baru berlaku pada **sesi login baru**. Hindari `sudo docker ...`: file yang dibuat bisa menjadi milik root |

### A2. `zsh: command not found: newgrp`

| | |
|---|---|
| **Gejala** | Mencoba `newgrp docker` untuk menyegarkan grup tanpa menutup terminal |
| **Penyebab** | Perintah `newgrp` tidak terpasang di distro WSL ini |
| **Solusi** | Alternatif `sg docker -c "perintah"`, atau cara yang pasti: `wsl --shutdown` |
| **Pelajaran** | Selalu siapkan rencana cadangan; tidak semua utilitas ada di setiap distro |

### A3. `docker: command not found` (WSL integration)

| | |
|---|---|
| **Gejala** | `The command 'docker' could not be found in this WSL 2 distro. We recommend to activate the WSL integration in Docker Desktop settings.` |
| **Penyebab** | Docker belum terhubung ke distro WSL |
| **Solusi** | Pastikan Docker aktif untuk WSL (di Docker Desktop: Settings → Resources → WSL Integration, nyalakan distro Ubuntu → Apply & Restart), lalu buka terminal baru dan cek `docker --version` |
| **Pelajaran** | Pesan error yang baik sering sudah memberi petunjuk solusinya |

### A4. `400 Bad Request` dari Nginx pada semua `curl`

| | |
|---|---|
| **Gejala** | Skrip uji menjalankan puluhan `curl` dan **semuanya** dijawab `400 Bad Request <center>nginx</center>`, padahal `curl` manual tunggal berhasil |
| **Penyebab** | Skrip memakai `H='-H Accept:application/json'` lalu `curl $H ...`. Di **bash**, `$H` yang tak berkutip dipecah menjadi dua argumen (`-H`, `Accept:...`). Di **zsh**, variabel tak berkutip **tidak dipecah**, jadi `curl` menerima satu argumen utuh `"-H Accept:application/json"` dan mengirim header yang rusak, yang ditolak Nginx |
| **Menemukan** | `curl -i` manual dengan `-H "Accept: application/json"` bekerja, lalu `docker compose logs nginx` menunjukkan `400 150` untuk permintaan skrip. Maka masalah ada di cara memanggil, bukan di aplikasi |
| **Solusi** | Pakai array (`ACC=(-H "Accept: application/json")` lalu `"${ACC[@]}"`), tulis skrip ke file dan jalankan dengan `bash skrip.sh`, atau tulis header langsung di tiap perintah |
| **Pelajaran** | **Bedakan "aplikasi salah" dari "cara menguji salah".** Pembanding yang sederhana (satu `curl` manual) memisahkan keduanya dengan cepat. Zsh dan bash berbeda dalam pemecahan kata |

### A5. `KeyError: 'name'` pada skrip uji

| | |
|---|---|
| **Gejala** | Skrip menampilkan `KeyError: 'name'` saat membaca respons `/me` |
| **Penyebab** | Respons dibungkus: `{"data": {"name": ...}}`, sedangkan skrip membaca `d['name']` |
| **Solusi** | Baca `d['data']['name']` |
| **Pelajaran** | Lihat bentuk JSON **mentah** sebelum menulis kode pembacanya. Ini sekaligus alasan kenapa konsistensi bentuk JSON penting (lihat A6) |

### A6. Detail pengajuan tidak dibungkus `data` (bug nyata di API)

| | |
|---|---|
| **Gejala** | Semua respons dibungkus `data`, kecuali detail pengajuan yang langsung berupa `{"id":1,"program":...}`. Skrip yang membaca `d['data']['status']` malah menghasilkan `KeyError: 'status'` |
| **Penyebab** | Laravel tidak membungkus resource jika di dalam array-nya **sudah ada kunci bernama `data`**. Resource pengajuan memang punya kunci `data` untuk jawaban formulir, jadi `d['data']` yang terbaca justru jawaban formulir |
| **Menemukan** | Mencetak JSON mentah (`curl ... \| head -c 700`) menunjukkan bentuk yang berbeda dari respons lain |
| **Solusi** | Ganti nama kunci jawaban formulir menjadi `answers` di `AidApplicationResource` |
| **Pelajaran** | Konsistensi kontrak API lebih penting daripada kenyamanan satu nama kunci. Bug seperti ini tidak terlihat oleh tes jika tes sendiri tidak memeriksa bentuk jawaban; karena itu ada `assertJsonPath('data.answers.pekerjaan', ...)` di tes |

### A7. Registrasi uji "gagal": NIK bertabrakan dengan data seeder

| | |
|---|---|
| **Gejala** | Uji registrasi baru mendapat `422` dan `KeyError: 'user'` |
| **Penyebab** | NIK uji `3603019900000001` ternyata sama dengan NIK warga pengisi nomor 1 dari seeder (`'36030199' + 8 digit`). Aturan "satu NIK satu akun" justru bekerja benar |
| **Solusi** | Pakai NIK lain untuk data uji (`3603019955550001`) |
| **Pelajaran** | Data uji bisa bertabrakan dengan data seeder. Waktu uji gagal, tanyakan dulu: *apakah aplikasinya yang benar dan ujinya yang salah?* |

### A8. Tes otomatis hampir menghapus database development ⚠️

| | |
|---|---|
| **Gejala** | Setelah menulis tes dan mengunci `phpunit.xml` ke SQLite (`force="true"`), tes tetap berhenti dengan `Tes harus memakai sqlite, bukan mysql` |
| **Penyebab** | Container membawa variabel `DB_CONNECTION=mysql` dari `docker-compose.yml`. Variabel lingkungan sungguhan mengalahkan `phpunit.xml`, termasuk dengan `force="true"` |
| **Menemukan** | Pengaman yang sengaja ditambahkan di `TestCase::createApplication()` **menghentikan tes sebelum menyentuh MySQL**, dan menunjukkan nilai konfigurasi yang terbaca |
| **Solusi** | Paksa variabel tes (`putenv` + `$_ENV` + `$_SERVER`) **sebelum** aplikasi dibuat, plus pengaman tetap dipertahankan |
| **Pelajaran** | `RefreshDatabase` menjalankan `migrate:fresh`, yang **menghapus semua tabel**. Pasang pengaman untuk kesalahan yang mahal, jangan hanya mengandalkan "ingat". Urutan prioritas konfigurasi: variabel lingkungan nyata > `.env` > nilai bawaan |

Setelah diperbaiki, jumlah data development diperiksa dan **utuh** (76 warga, 6 kegiatan).

### A9. `Declaration of ...::beforeRefreshingDatabase() must be compatible`

| | |
|---|---|
| **Gejala** | `PHP Fatal error: Declaration of Illuminate\Foundation\Testing\RefreshDatabase::beforeRefreshingDatabase() must be compatible with Tests\TestCase::beforeRefreshingDatabase(): void` |
| **Penyebab** | Pengaman ditulis di kelas induk `TestCase` dengan nama metode yang **sama dengan metode milik trait** `RefreshDatabase`, dan dengan tipe kembalian yang berbeda (`: void`) |
| **Solusi** | Metode trait menimpa metode induk, jadi pengaman di sana tidak akan pernah dipanggil. Dipindahkan ke `createApplication()` yang tidak bentrok |
| **Pelajaran** | Cek **siapa yang memenangkan** kalau dua tempat mendefinisikan metode yang sama (urutan: kelas sendiri > trait > induk) |

### A10. `Too Many Attempts.` pada OTP

| | |
|---|---|
| **Gejala** | Uji `forgot-password` dan `reset-password` menjawab `Too Many Attempts.` |
| **Penyebab** | Dua rute itu dibatasi **5 permintaan per menit per IP**, dan skrip uji sebelumnya sudah memakai kuota itu |
| **Solusi** | Tunggu semenit lalu ulangi; hasilnya normal |
| **Pelajaran** | Itu bukan bug, melainkan fitur keamanan yang bekerja. Saat uji beruntun, ingat pembatas laju (`429`/"Too Many Attempts") |

### A11. Pengaturan SMI: regex `deny` yang memblokir `/storage`

Ditemukan saat meninjau konfigurasi lama (bukan error yang muncul, tetapi bug tersembunyi):

```nginx
location ~ ^/(storage|bootstrap|vendor|database|tests|\.env) { deny all; return 404; }
```

Regex ini mencocokkan **awalan** URL. Akibatnya `/storage/foto.jpg` (jalur `storage:link` untuk file publik)
ikut diblokir, begitu pula rute seperti `/vendors` atau `/tests`. Blok itu juga tidak perlu karena `root`
sudah di `public/`. **Pelajaran:** aturan keamanan yang terlalu lebar bisa merusak fitur sah; yang tepat
adalah menutup yang memang berbahaya (`/\.` dan hanya `index.php` yang dieksekusi).

### A12. `create-project` ke folder tidak kosong (dicegah sejak awal)

`composer create-project` menolak folder yang sudah berisi. Di `bin/install-laravel`, Laravel dipasang ke
`/tmp/lv` dulu lalu disalin (`cp -rn`) ke `src/`. Folder `src/public` dan `src/storage/app/public` dibuat
lebih dulu oleh kita sendiri, supaya Docker tidak membuatnya sebagai milik `root`.

## Bagian B: Error yang sering muncul pada setup ini

| Gejala | Kemungkinan penyebab | Pemeriksaan | Solusi |
|---|---|---|---|
| `isi DB_PASSWORD di .env (jalankan bin/setup)` | File `.env` Docker belum ada | `ls Backend/desaku/.env` | `bin/setup` |
| `port is already allocated` (8000) | Ada program lain memakai port itu | `ss -ltnp \| grep 8000` | Ubah `APP_PORT` di `.env`, `docker compose up -d` |
| Halaman `502 Bad Gateway` | Nginx tidak bisa menghubungi `app` (PHP-FPM mati) | `docker compose ps`; `docker compose logs app` | `docker compose restart app` |
| `404` / halaman kosong di `/` | Laravel belum terpasang | `ls src/artisan` | `bin/install-laravel` |
| `SQLSTATE[HY000] [2002]` / `php_network_getaddresses` saat menjalankan `php artisan` | `artisan` dijalankan **di WSL**, bukan di container, sehingga host `db_master` tidak dikenal | Cek apakah perintahmu `php artisan` polos | Pakai `bin/artisan ...` |
| `SQLSTATE[HY000] [1045] Access denied` | Kata sandi di `.env` Docker berubah setelah volume database dibuat | Volume lama memakai sandi lama | Pulihkan `.env` yang lama, atau (jika data boleh hilang) `docker compose down -v` lalu naikkan lagi |
| `419 Page Expired` pada form admin | Token CSRF hilang/kedaluwarsa | Form punya `@csrf`? | Tambah `@csrf`; muat ulang halaman |
| Perubahan `.env` Laravel tidak berpengaruh | Konfigurasi ter-cache, atau variabel dari Compose menimpanya | `bin/artisan optimize:clear`; `docker compose exec app env \| grep NAMA` | Ubah di `docker-compose.yml`/`.env` Docker bila itu variabel dari Compose |
| `Permission denied` menulis `storage/` | File dimiliki root | `ls -l src/storage` | `sudo chown -R $USER:$USER src/storage`; selalu pakai `bin/artisan`, bukan `sudo` |
| `Replica_SQL_Running: No` + error 1396/1062 | Data di replika berbenturan dengan perubahan dari master | `bin/replica-status` → baca `Last_SQL_Error` | Pada setup baru: `docker compose down -v` lalu naikkan ulang (init menyamakan titik awal) |
| `Replica_IO_Running: Connecting` terus | Replika tak bisa login ke master | `docker compose logs db_replica` | Pastikan `REPL_PASSWORD` sama dan `db_master` healthy |
| `Unauthenticated.` (401) pada API | Token hilang/ salah / sudah logout | `curl -i` lihat header | Login lagi; periksa `Authorization: Bearer <token>` |
| `422` padahal data tampak benar | Validasi menolak salah satu kolom | Baca `errors` di JSON | Perbaiki kolom yang disebut; pada pengajuan cek `documents[N]` |
| Flutter tak bisa terhubung (emulator) | Memakai `localhost` | Alamat yang dipakai? | `http://10.0.2.2:8000` |
| Flutter tak bisa terhubung (HP asli) | `APP_BIND` masih `127.0.0.1`, atau firewall | `docker compose ps` lihat port | `APP_BIND=0.0.0.0`; izinkan port 8000 di firewall Windows |
| Android: `Cleartext HTTP traffic not permitted` | Android memblokir HTTP polos | – | `usesCleartextTraffic="true"` (hanya untuk development) |
| Gambar berita/foto tidak tampil | Belum `storage:link` | `ls src/public/storage` | `bin/artisan storage:link` |
| Queue tidak memproses | Profile `workers` belum menyala | `docker compose ps` | `docker compose --profile workers up -d` |

## Latihan

1. Sengaja hapus file `.env` Docker (salin dulu!). Jalankan `docker compose up -d`. Pesan apa yang muncul? Pulihkan.
2. Hentikan container `app` (`docker compose stop app`). Buka `localhost:8000`. Kode status apa yang muncul, dan kenapa?
3. Jalankan `php artisan --version` dari WSL, lalu `bin/artisan --version`. Mana yang menghasilkan jawaban, dan kenapa?
4. Dengan `docker compose exec app env | grep DB_`, tunjukkan bahwa `DB_PASSWORD` di container sama dengan `.env` Docker, bukan `src/.env`.
5. Buat error 422 sengaja (kirim NIK 15 digit saat registrasi) dan baca bentuk JSON `errors`-nya.

## Cek pemahaman

1. Pada A4, bagaimana kamu membuktikan bahwa penyebabnya cara menguji, bukan aplikasi?
2. Pada A8, kenapa `force="true"` di `phpunit.xml` tidak cukup?
3. Pada A6, kenapa resource tidak dibungkus `data`, dan bagaimana mencegahnya terulang?
4. Urutkan prioritas konfigurasi: `.env`, nilai bawaan di `config/*.php`, variabel lingkungan nyata.
5. Kenapa `bin/artisan` bisa menjangkau database sedangkan `php artisan` dari WSL tidak?
