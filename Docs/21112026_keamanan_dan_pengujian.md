# Keamanan dan Pengujian

Dua topik ini disatukan karena saling berkaitan: **keamanan yang tidak diuji hanyalah niat baik.**
Dokumen ini menjelaskan apa saja yang dilindungi, dengan cara apa, apa yang *belum* terlindungi, dan
bagaimana kita membuktikan aturan-aturannya benar lewat 40 tes backend dan 21 tes Flutter.

## Bagian A: Keamanan

### 1. Cara berpikir: apa yang dilindungi, dari siapa

BRD (BR-12, AB-07) dan PRD (NFR-02, NFR-03) mewajibkan perlindungan data pribadi warga. Mari rinci.

**Aset yang dilindungi**

| Aset | Kenapa sensitif |
|---|---|
| NIK dan nomor KK | Identitas resmi; bisa disalahgunakan |
| Foto KTP/KK dan dokumen pengajuan | Lebih sensitif lagi: berisi wajah, alamat, dan data keluarga |
| Kata sandi | Orang sering memakai sandi yang sama di banyak tempat |
| Token login | Siapa memegangnya, ia "menjadi" warga itu |
| Integritas data | Kuota, status pengajuan: tidak boleh dimanipulasi |

**Kemungkinan penyerang**

| Siapa | Contoh tindakan |
|---|---|
| Orang iseng di internet | Menebak kata sandi, mengirim ribuan permintaan |
| Warga yang nakal | Membuka pengajuan warga lain dengan menebak nomor id, mendaftar dobel, melewati batas kuota |
| Orang di Wi-Fi yang sama | Memindai port yang terbuka di laptop/server |
| Pencuri database | Mendapat salinan database (mis. dari cadangan yang bocor) |
| Admin yang ceroboh | Menghapus data, menyalahgunakan akses |

### 2. Ancaman → pertahanan → lokasinya

| # | Ancaman | Pertahanan | Lokasi di proyek |
|---|---|---|---|
| 1 | Database bocor, NIK terbaca | NIK dan KK **dienkripsi** (AES); pencarian lewat **HMAC**, bukan NIK polos | `User` (casts + `booted`); migrasi `users` |
| 2 | Database bocor, kata sandi terbaca | Kata sandi **di-hash dengan bcrypt** (satu arah) | `User` cast `'password' => 'hashed'` |
| 3 | Database bocor, token login terpakai | Token disimpan sebagai **hash** | Sanctum (`personal_access_tokens`) |
| 4 | Menebak kata sandi berulang-ulang | **Pembatas laju**: 5 percobaan/menit per IP+akun → `429` | `AppServiceProvider` (`RateLimiter::for('login')`) |
| 5 | Menebak nomor yang terdaftar | Pesan login selalu sama; `forgot-password` selalu menjawab sama | `AuthController` |
| 6 | Warga membuka pengajuan/dokumen warga lain | Pemeriksaan kepemilikan → `404` | `AidApplicationController::authorizeOwner` |
| 7 | Dokumen dibuka lewat URL | Disimpan di **disk privat**, tanpa URL publik; unduh hanya dengan login + kepemilikan | `storage/app/private`; `AidApplicationController::document` |
| 8 | Warga belum verifikasi memakai layanan | Middleware `verified.resident` | `EnsureResidentVerified` |
| 9 | Admin konten membuka fitur admin penuh | Middleware `admin.role:admin` (bukan sekadar menyembunyikan menu) | `EnsureAdminRole`, `routes/web.php` |
| 10 | Pemalsuan permintaan di panel admin (CSRF) | Token `@csrf` pada setiap form | Blade + middleware web Laravel |
| 11 | Pencurian sesi admin | `session()->regenerate()` setelah login; sesi di Redis | `Admin\AuthController` |
| 12 | Mengirim jutaan data/kebohongan lewat unggahan | Batas ukuran (Nginx 12 MB, PHP 10 MB), **hanya jpg/png/pdf**, nama berkas diacak | `www.conf`, `default.conf`, validasi `mimes` |
| 13 | Menjalankan skrip PHP hasil unggahan | Nginx hanya mengeksekusi `index.php`; `.php` lain → 404 | `default.conf` |
| 14 | Mengintip `.env`, `.git` lewat web | `root` di `public/`; file tersembunyi ditolak; Nginx hanya melihat `public/` | `default.conf`, `docker-compose.yml` |
| 15 | Menyerang database/Redis dari luar | Tidak ada port dibuka; jaringan `internal`; Redis berkata sandi | `docker-compose.yml` |
| 16 | Kuota terlampaui oleh permintaan bersamaan | Transaksi + `lockForUpdate` | `ActivityService::register` |
| 17 | Pengajuan ganda | `unique(user_id, aid_program_id)` + pengecekan | Migrasi + `AidApplicationService::submit` |
| 18 | Mengubah data yang tidak boleh (mis. NIK) | `PATCH /me` hanya menerima `phone` | `ProfileController::update` |
| 19 | Status pengajuan diubah sembarangan | Status final tidak bisa diubah; alasan wajib | `AidApplicationService::changeStatus` |
| 20 | Admin menyangkal tindakannya | **Log aktivitas** (siapa, apa, kapan), tahan walau akun dihapus (`nullOnDelete`) | `ActivityLog::record`, tabel `activity_logs` |
| 21 | Kesalahan konfigurasi (kata sandi kosong) | `${VAR:?}` memaksa terisi; kata sandi diacak otomatis | `docker-compose.yml`, `bin/setup` |
| 22 | Kebocoran rahasia ke GitHub | `.env` di `.gitignore` | `.gitignore` |
| 23 | Replika dipakai menulis | `super_read_only` + user replikasi hak minimal | `init-replica.sh`, `init-master.sh` |

### 3. Prinsip yang mendasarinya

- **Defense in depth (berlapis).** Contoh dokumen: (a) tidak ada URL publik, (b) harus login, (c) harus pemilik,
  (d) Nginx tidak melihat folder penyimpanan, (e) nama berkas acak. Satu lapis jebol, yang lain masih menahan.
- **Least privilege (hak minimal).** Setiap bagian hanya diberi hak yang ia butuhkan: user replikasi,
  Nginx tanpa root, admin konten.
- **Jangan percaya klien.** Semua yang datang dari Flutter/browser divalidasi ulang di server.
- **Gagal aman.** Bila ragu, tolak (`403`/`404`), bukan izinkan.
- **Menyembunyikan menu bukan keamanan.** Penjaganya ada di route/middleware.

### 4. Keterbatasan yang diketahui (jujur)

Bagian ini sama pentingnya dengan daftar di atas. Mengetahui apa yang *belum* aman adalah bagian dari keamanan.

| Hal | Kondisi sekarang | Yang perlu dilakukan sebelum produksi |
|---|---|---|
| **HTTPS** | Belum ada; lalu lintas HTTP polos | **Wajib.** Pasang sertifikat (Let's Encrypt) dan paksa HTTPS. Token dan kata sandi lewat HTTP polos bisa disadap |
| **Masa berlaku token** | Tidak ada (`expiration => null`); token berlaku sampai logout/ganti sandi | Beri batas (mis. 30 hari) |
| **Akun demo** | Seeder membuat `admin@desaku.test / admin1234` dkk. | Seeder menolak jalan di `production`, tetapi pastikan tidak ada akun itu di server; buat admin asli |
| **`APP_DEBUG`** | Bernilai `true` di development (menampilkan `debug_code` OTP dan detail error) | Harus `false` di produksi |
| **OTP** | Hanya dicatat di log, belum lewat SMS | Pasang gateway SMS/WhatsApp; hapus `debug_code` |
| **CORS** | API menjawab `Access-Control-Allow-Origin: *` (bawaan Laravel) | Tidak berbahaya untuk aplikasi mobile, tetapi bisa dibatasi |
| **Admin** | Hanya email + kata sandi, tanpa 2FA | Pertimbangkan autentikasi dua faktor |
| **Kebijakan kata sandi** | Hanya minimal 8 karakter | Bisa ditambah (huruf+angka, daftar sandi umum) |
| **Pemindaian berkas** | Tidak ada antivirus untuk unggahan | Pertimbangkan bila berkas dibuka oleh banyak admin |
| **Cadangan (backup)** | Belum ada | Jadwalkan `mysqldump` + salinan `storage/app/private` + `APP_KEY`, dan **uji pemulihannya** |
| **Registrasi** | Dibatasi 10/menit per IP, belum per perangkat | Bisa ditambah CAPTCHA bila ada penyalahgunaan |
| **FCM** | Kode belum diuji dengan Firebase asli | Uji sebelum diandalkan |

> **Soal cadangan:** `APP_KEY` dan isi `storage/app/private` sama pentingnya dengan database. Database
> tanpa `APP_KEY` yang sama berarti NIK/KK tidak bisa dibuka; database tanpa berkas dokumen berarti
> pengajuan kehilangan lampirannya.

## Bagian B: Pengujian

### 5. Kenapa menulis tes?

Tanpa tes, cara memastikan "kuota tidak bocor" adalah mencoba manual lagi setiap kali kode berubah.
Itu lambat dan sering terlewat. Dengan tes otomatis, satu perintah memeriksa seluruh aturan dalam
satu detik:

```bash
bin/artisan test
#  Tests:  21 passed (97 assertions)
#  Duration: 0.62s
```

Manfaat lain: tes adalah **dokumentasi yang bisa dijalankan**. Judul tes seperti
`test_cancel_only_until_24_hours_before_start` menceritakan aturan bisnisnya.

### 6. Yang diuji (40 tes backend)

| File | Tes | Mengunci aturan |
|---|---|---|
| `AuthApiTest` (5) | register membuat akun `pending` + NIK terenkripsi; NIK dan HP dobel ditolak; login via NIK atau HP (berbagai format); admin tidak bisa login lewat API; endpoint butuh token | FR-01/02/05, AB-02 |
| `ActivityApiTest` (5) | warga belum verifikasi ditolak; daftar lalu daftar lagi ditolak; kuota penuh / sudah lewat / dibatalkan ditolak; batal hanya sampai H-24 jam; bisa daftar ulang setelah batal | FR-09/10, AB-01 |
| `AidApplicationApiTest` (5) | kirim pengajuan menyimpan data + dokumen + riwayat + notifikasi; validasi isian dinamis & dokumen wajib; pengajuan ganda dan periode ditutup ditolak; perbaikan hanya saat `needs_fix`; warga lain tidak bisa melihat/mengunduh | FR-18..22, NFR-03 |
| `DashboardTest` (12) | angka statistik benar (menunggu, terlambat, delta vs periode lalu), urutan dan warna status pada grafik, deret harian terisi nol, meter kuota (hampir penuh, penuh), filter rentang menolak nilai asing, admin konten tidak melihat grafik admin penuh, **nama program berisi skrip di-escape**, lencana sidebar, semua halaman admin tetap terbuka | FR-27, NFR-02 |
| `ChartsTest` (7, tes unit) | pembagian skala sumbu, spesifikasi tanda (garis 2px, area 10%, cincin 2px, tanpa garis putus), tooltip memuat nilai dan tanggal, pesan data kosong, label di-escape, sparkline | – |
| `AdminPanelTest` (6) | tamu dialihkan, warga ditolak; admin konten hanya mengakses konten (403 sisanya); ubah status wajib alasan, memberi notifikasi, tercatat di log; status final tidak bisa diubah; setujui/tolak warga; kegiatan baru memberi notifikasi hanya ke warga terverifikasi | FR-24/25/28/30, AB-05 |

### 6b. Tes di sisi Flutter (21 tes)

| File | Isi |
|---|---|
| `test/widget_test.dart` (8) | Alur layar: login, registrasi, navigasi tab, kegiatan, bantuan, notifikasi, serta beranda tanpa kartu Notifikasi. Memakai **server palsu** (`test/fake_api.dart`), jadi tidak butuh jaringan |
| `test/news_item_test.dart` (4) | `NewsItem.fromJson` membaca gambar dari pegawai desa; kartu berita memakai gambar dari server atau batik sebagai cadangan |
| `test/live_api_test.dart` (9) | **Tes ke backend sungguhan**: login benar/salah, registrasi NIK ganda, NIK tersamar, logout mencabut token, pulihkan sesi, token palsu dibuang, 401 memanggil `onUnauthorized`, berita dimuat, server mati → pesan ramah |

Tes live **otomatis dilewati** bila backend tidak menyala, dan hanya membaca data (tidak membuat akun baru). Dua hal yang perlu diingat:
- Login dibatasi 5x/menit per akun, jadi jangan menjalankannya berulang dalam semenit.
- Satu tes bergantung pada data awal seeder (Budi Santoso masih menunggu verifikasi). Bila ia sudah disetujui, tes itu dilewati, bukan gagal.

Jalankan: `flutter test` (dari `Frontend/desaku`).

### 7. Cara kerja satu tes

```php
public function test_full_quota_past_and_cancelled_activities_are_rejected(): void
{
    $other = $this->resident();                  // ① siapkan data: warga pertama
    $full  = $this->activity(['quota' => 1]);    //    kegiatan dengan kuota 1
    Sanctum::actingAs($other);                   // ② "login" sebagai warga pertama
    $this->postJson("/api/v1/activities/{$full->id}/register")->assertCreated();   // ③ ambil satu-satunya kursi

    Sanctum::actingAs($this->resident());        //    ganti ke warga kedua
    $this->postJson("/api/v1/activities/{$full->id}/register")
        ->assertStatus(422)                      // ④ yang diharapkan: ditolak
        ->assertJsonPath('message', 'Kuota kegiatan sudah penuh.');
}
```

Pola **Arrange – Act – Assert**: siapkan keadaan, lakukan aksi, periksa hasil.
Bagian-bagian yang dipakai:

| Alat | Fungsi |
|---|---|
| `RefreshDatabase` | Membuat database kosong untuk tiap tes lalu menghapusnya: tes saling tidak mengganggu |
| `Sanctum::actingAs($user)` | Berpura-pura sudah login, tanpa harus memanggil `/login` |
| `$this->postJson(...)` | Mengirim permintaan ke aplikasi **tanpa menjalankan server sungguhan** |
| `assertCreated()`, `assertStatus(422)` | Memeriksa kode status |
| `assertJsonPath(...)` | Memeriksa isi JSON |
| `Storage::fake('local')` | Mengganti penyimpanan berkas dengan palsu, sehingga tes tidak menulis file sungguhan |
| `UploadedFile::fake()->image('ktp.png')` | Berkas unggahan buatan |
| Helper di `tests/TestCase.php` | `resident()`, `staff()`, `activity()`, `program()`: pembuat data cepat |

### 8. Tes memakai SQLite, bukan MySQL: dan jebakannya

Tes memakai **SQLite di memori**: kilat dan tidak menyentuh data. Tetapi di proyek ini ada jebakan nyata:

> Container Docker membawa variabel `DB_CONNECTION=mysql`. Variabel lingkungan sungguhan **lebih kuat**
> daripada pengaturan di `phpunit.xml`. Akibatnya tes akan berjalan terhadap MySQL *development* dan
> `RefreshDatabase` akan **menghapus seluruh tabel**.

Penanganannya, dua lapis, di `tests/TestCase.php`:

```php
public function createApplication()
{
    // ① Paksa variabel tes SEBELUM aplikasi dibuat
    foreach (['DB_CONNECTION' => 'sqlite', 'DB_DATABASE' => ':memory:', ...] as $key => $value) {
        putenv("$key=$value");
        $_ENV[$key] = $_SERVER[$key] = $value;
    }
    $app = parent::createApplication();

    // ② Pengaman: kalau tetap bukan sqlite, HENTIKAN sebelum menyentuh apa pun
    if ($app['config']->get('database.default') !== 'sqlite') {
        throw new \RuntimeException('Tes harus memakai sqlite, ...');
    }
    return $app;
}
```

Pengaman ② terbukti berguna: saat percobaan pertama ia menghentikan tes dan database development
**tidak tersentuh**. Pelajarannya: *rancang agar kesalahan paling berbahaya tidak mungkin terjadi, bukan
sekadar berharap ingat.*

### 9. Yang tidak (atau belum) dijangkau tes

Mengakui batas tes sama pentingnya dengan menulisnya.

- **Persaingan sungguhan (concurrency).** Tes memanggil permintaan satu per satu. `lockForUpdate`
  dan race condition kuota **tidak benar-benar diuji dengan permintaan paralel**, dan SQLite pun tidak
  menjalankan penguncian baris seperti MySQL. Kebenarannya bertumpu pada desain transaksi yang kita
  tulis. Pengujian beban (mis. dengan `k6` atau `ab`) bisa ditambahkan nanti.
- **FCM, OTP via SMS:** tidak diuji karena belum ada layanan sungguhannya.
- **Tampilan panel admin:** hanya diuji "halaman terbuka dan aksi berjalan", bukan tampilan visual.
- **Replikasi MySQL dan Docker:** diuji manual (`bin/replica-status`), bukan oleh tes PHP.
- **Aplikasi Flutter di browser/HP sungguhan:** 21 tes Flutter ada (lihat bagian 6b), tetapi tidak ada otomasi yang mengklik layar di Chrome. Panel admin berbeda: tampilannya diperiksa lewat tangkapan layar nyata (lihat dokumen Dashboard).

### 10. Pengujian manual (pelengkap tes otomatis)

Selama pengembangan kita juga menguji manual dengan skrip `curl` dan mengklik panel admin. Bentuk
ceknya sederhana:

```
✔ login salah → 401
✔ daftar kegiatan penuh → 422 "Kuota kegiatan sudah penuh."
✔ ajukan dobel → 422 "Anda sudah mengajukan ..."
✔ warga lain membuka pengajuan → 404
✔ admin konten membuka /admin/residents → 403
```

Pengujian manual bagus untuk *menjelajah* dan menemukan hal tak terduga; tes otomatis bagus untuk
*mengunci* hasil temuan itu agar tidak muncul lagi (**regression test**). Alur sehat: temukan bug →
tulis tes yang gagal karena bug itu → perbaiki → tes lolos.

### 11. Menulis tes baru: templat

```php
<?php
namespace Tests\Feature;

use Illuminate\Foundation\Testing\RefreshDatabase;
use Laravel\Sanctum\Sanctum;
use Tests\TestCase;

class ContohTest extends TestCase
{
    use RefreshDatabase;

    public function test_deskripsi_aturan_yang_dijaga(): void
    {
        Sanctum::actingAs($this->resident());          // Arrange
        $a = $this->activity(['quota' => 5]);

        $this->postJson("/api/v1/activities/{$a->id}/register")   // Act
            ->assertCreated();                                    // Assert

        $this->assertDatabaseCount('activity_registrations', 1);
    }
}
```

Jalankan satu file: `bin/artisan test tests/Feature/ContohTest.php`. Jalankan satu tes:
`bin/artisan test --filter=test_deskripsi_aturan_yang_dijaga`.

## Latihan

1. Jalankan `bin/artisan test`. Lalu ubah satu aturan di `ActivityService` (misalnya hapus pengecekan kuota)
   dan jalankan lagi. Tes mana yang gagal? Kembalikan aturannya.
2. Tulis tes: warga tidak boleh mengubah `name` lewat `PATCH /me` (kirim `name` dan pastikan tidak berubah).
3. Tulis tes: `POST /auth/login` ke-6 dengan sandi salah berturut-turut mengembalikan `429`.
4. Di phpMyAdmin, bandingkan kolom `password` dan `nik` pada tabel `users`. Apa bedanya, dan kenapa
   yang satu bisa dibuka lagi sedangkan yang lain tidak?
5. Dari tabel keterbatasan, pilih tiga hal yang menurutmu paling mendesak sebelum aplikasi dipakai warga sungguhan. Jelaskan alasannya.

## Cek pemahaman

1. Jelaskan *defense in depth* dengan contoh perlindungan dokumen pengajuan.
2. Apa beda enkripsi (NIK) dan hashing (kata sandi)? Kapan memilih yang mana?
3. Kenapa menyembunyikan menu admin dari admin konten tidak cukup?
4. Kenapa tes memakai SQLite, dan apa bahaya yang hampir terjadi karenanya?
5. Apa yang **tidak** dibuktikan oleh tes `ActivityApiTest` tentang race condition kuota?
6. Apa itu *regression test* dan kapan menulisnya?
