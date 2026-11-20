# Gambaran Sistem DesaKu

Dokumen ini menjawab: **apa yang kita bangun, untuk siapa, dan kenapa dengan teknologi itu.**
Kalau kamu hanya sempat membaca satu dokumen, baca yang ini.

## 1. Masalah yang diselesaikan

Dari BRD/PRD: informasi kegiatan desa tersebar, pendaftaran kegiatan dan bantuan masih manual,
dan status pengajuan tidak transparan. Akibatnya partisipasi rendah, warga antre di kantor desa,
dan perangkat desa sulit merekap data.

DesaKu adalah satu aplikasi yang memindahkan hal-hal itu ke ponsel:

- warga melihat berita dan kegiatan, lalu mendaftar,
- warga mengajukan bantuan (BLT, bantuan ibu hamil, dst.) dan memantau statusnya,
- admin desa mengelola semuanya dari satu panel web.

## 2. Siapa pemakainya

| Aktor | Perangkat | Yang dilakukan |
|---|---|---|
| **Warga** | Aplikasi Android (Flutter) | Daftar akun, menunggu diverifikasi, ikut kegiatan, mengajukan bantuan, membaca berita |
| **Admin penuh** | Panel web | Verifikasi warga, proses pengajuan, kelola program bantuan, kegiatan, berita, akun admin, lihat log |
| **Admin konten** | Panel web | Hanya kelola kegiatan dan berita |
| Kepala desa | (rilis lanjutan) | Melihat rekap. Belum dibuat: ini BR-11 berstatus "Should" |

Pembagian "admin penuh" dan "admin konten" berasal dari FR-28 di PRD.

## 3. Tiga komponen dan cara mereka terhubung

```mermaid
flowchart LR
    subgraph HP["HP warga"]
        A["Aplikasi Flutter<br/>(Frontend/desaku)"]
    end
    subgraph PC["Komputer admin"]
        B["Browser<br/>/admin"]
    end
    subgraph SRV["Server (Docker)"]
        N["Nginx"] --> P["Laravel<br/>(PHP-FPM)"]
        P --> M[("MySQL")]
        P --> R[("Redis")]
        P --> F["Penyimpanan<br/>dokumen privat"]
    end
    A -- "JSON lewat HTTP<br/>/api/v1/..." --> N
    B -- "halaman HTML<br/>/admin/..." --> N
    P -. "push (FCM)" .-> A
```

Poin penting: **satu backend Laravel melayani dua "klien" yang berbeda.**

| | Aplikasi Flutter | Panel admin |
|---|---|---|
| Alamat | `/api/v1/...` | `/admin/...` |
| Format jawaban | JSON | Halaman HTML (Blade) |
| Login | Token (Sanctum) | Sesi + cookie |
| Kode | `Controllers/Api/V1/` | `Controllers/Admin/` |

Keduanya memakai **model, service, dan aturan bisnis yang sama**. Aturan "kuota tidak boleh
terlampaui" ditulis sekali di `ActivityService`, lalu dipakai oleh API dan oleh panel admin.
Itu sebabnya tidak ada dua versi kebenaran.

## 4. Pilihan teknologi dan alasannya

Tabel ini penting: di ujian atau sidang, pertanyaan "kenapa pakai X?" hampir pasti muncul.

| Kebutuhan | Dipilih | Alasan utama | Alternatif yang ditimbang |
|---|---|---|---|
| Aplikasi mobile | **Flutter** | Satu kode untuk Android dan (nanti) iOS; PRD merekomendasikannya | React Native, Kotlin native |
| Backend | **Laravel 13** (PHP 8.4) | Auth, validasi, ORM, antrean, tes sudah bawaan; PRD menyebutnya; kamu sudah belajar PHP + Nginx | Node.js/Express (harus merakit banyak bagian sendiri) |
| Panel admin | **Blade** (HTML dari server) | Tidak perlu proyek frontend terpisah, satu deploy, cukup untuk skala desa | React (lebih fleksibel, tetapi dua kali kerja) |
| Database | **MySQL 8.4** | Data berelasi (warga ↔ kegiatan ↔ pengajuan), kamu sudah mengenalnya, 8.4 adalah versi LTS | PostgreSQL (juga cocok) |
| Login API | **Laravel Sanctum** | Bawaan Laravel, token sederhana, cukup untuk aplikasi mobile milik sendiri | JWT (lebih rumit, tidak ada keuntungan di skala ini) |
| Cache, antrean, sesi | **Redis** | Cepat; antrean dibutuhkan agar push notification tidak memperlambat respons | Database sebagai antrean (lebih lambat) |
| Menjalankan semuanya | **Docker Compose** | Lingkungan sama di laptop dan server; tidak "di laptop saya jalan" | Install PHP/MySQL langsung di WSL |
| Web server | **Nginx + PHP-FPM** | Pola standar Laravel, sama dengan yang kamu pelajari | Apache, FrankenPHP |
| Push notification | **Firebase Cloud Messaging** | Disebut di PRD, gratis, standar Android | OneSignal |

### Kenapa bukan microservice atau teknologi yang lebih "canggih"?

PRD menyebut satu desa pada tahap awal. Satu aplikasi Laravel (sering disebut *monolith*) sudah
lebih dari cukup, jauh lebih mudah dirawat, dan bisa dipecah nanti kalau memang perlu.
**Kompleksitas yang tidak dibutuhkan adalah biaya, bukan kemajuan.**

## 5. Dari kebutuhan ke kode (keterlacakan)

BRD dan PRD memberi nomor pada kebutuhan. Berikut di mana masing-masing diwujudkan.

### Kebutuhan bisnis (BR)

| BR | Isi singkat | Diwujudkan di |
|---|---|---|
| BR-01 | Registrasi warga | `AuthController::register` |
| BR-02 | Daftar dan detail kegiatan | `Api\V1\ActivityController`, `Admin\ActivityController` |
| BR-03 | Daftar kegiatan | `ActivityService::register` |
| BR-04 | Notifikasi kegiatan dan berita | `NotificationService`, `AppNotification`, `FcmService` |
| BR-05, 06 | Program bantuan dan pengajuan | `AidProgram`, `AidApplicationService::submit` |
| BR-07 | Admin memverifikasi pengajuan | `Admin\AidApplicationController::status` |
| BR-08 | Status pengajuan terlihat warga | `AidApplicationResource` (+ riwayat status) |
| BR-09 | Berita | `News`, `Api\V1\NewsController`, `Admin\NewsController` |
| BR-10 | Panel admin | folder `Controllers/Admin` + `resources/views/admin` |
| BR-11 | Laporan rekap | **Belum dibuat** (rilis lanjutan) |
| BR-12 | Perlindungan data pribadi | enkripsi NIK/KK, dokumen privat, jaringan internal |
| BR-14 | Kanal pengaduan | **Belum dibuat** (rilis lanjutan) |

### Aturan bisnis (AB)

| AB | Aturan | Di mana ditegakkan |
|---|---|---|
| AB-01 | Hanya warga terverifikasi yang boleh memakai layanan | middleware `EnsureResidentVerified` |
| AB-02 | Satu NIK satu akun | kolom `nik_hash` bersifat `unique` + validasi saat registrasi |
| AB-03 | Persyaratan ditentukan admin per program | kolom JSON `requirements`, `form_fields`, `required_documents` |
| AB-04 | Pengajuan hanyalah permohonan | status `Disetujui` tidak otomatis menyalurkan dana; hanya mencatat |
| AB-05 | Penolakan/perbaikan wajib beralasan | `ApplicationStatus::requiresReason()` di `AidApplicationService::changeStatus` |
| AB-06 | Hanya admin berwenang yang menerbitkan kegiatan/berita | middleware `EnsureAdminRole` |
| AB-07 | Data pribadi hanya untuk layanan desa | pembatasan hak akses + log aktivitas admin |

### Persyaratan fungsional yang menonjol (FR)

- **FR-02** NIK tidak boleh dobel → validasi + `unique`.
- **FR-04** admin verifikasi warga → `ResidentController::approve/reject`.
- **FR-06** warga hanya boleh mengubah nomor HP dan foto → `ProfileController::update` hanya menerima `phone`.
- **FR-10** kuota → `lockForUpdate` di dalam transaksi (dijelaskan di dokumen Backend).
- **FR-22** warga memperbaiki pengajuan → `AidApplicationService::resubmit`.
- **FR-24/25** admin ubah status + notifikasi otomatis → `changeStatus`.
- **FR-28** dua peran admin → `UserRole` + `EnsureAdminRole`.
- **FR-30** log aktivitas admin → tabel `activity_logs`.

## 6. Yang sengaja belum dikerjakan

Penting untuk jujur soal batas pekerjaan:

- Laporan rekap yang bisa diunduh (BR-11) dan kanal pengaduan (BR-14).
- Pengingat otomatis H-1 kegiatan (rilis lanjutan di PRD). Perangkat dasarnya sudah ada (`scheduler` dan antrean), tinggal ditulis.
- Pengiriman OTP lewat SMS/WhatsApp. Butuh layanan pihak ketiga berbayar.
- FCM sungguhan. Butuh project Firebase milikmu.
- HTTPS dan deploy ke server. Butuh domain dan VPS.

## Cek pemahaman

1. Sebutkan tiga komponen DesaKu dan bagaimana masing-masing terhubung ke backend.
2. Kenapa admin dan aplikasi mobile memakai *satu* backend, bukan dua?
3. Kenapa Sanctum dipilih daripada JWT?
4. AB-02 (satu NIK satu akun): di dua tempat mana aturan ini dijaga?
5. Kalau dosen bertanya "kenapa bukan Node.js?", apa jawabanmu dalam dua kalimat?
