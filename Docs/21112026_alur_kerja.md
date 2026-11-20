# Alur Kerja Sistem

Dokumen ini menunjukkan **bagaimana satu fitur berjalan dari awal sampai akhir**, lintas aplikasi
Flutter, backend, database, dan panel admin. Tiap alur diberi diagram dan langkah yang bisa kamu
coba sendiri. Membaca alur ini membantu melihat bagaimana potongan-potongan kode di dokumen lain
saling menyambung.

## Legenda

```
Warga   = pengguna aplikasi Flutter
Admin   = pengguna panel web /admin
API     = backend Laravel (Controller → Service → Model)
```

## Alur 1: Registrasi sampai akun terverifikasi

```mermaid
sequenceDiagram
    actor W as Warga
    participant API as Backend
    participant DB as Database
    actor A as Admin
    W->>API: POST /auth/register (nama, NIK, KK, HP, sandi)
    API->>DB: NIK sudah ada? (cari nik_hash) / HP sudah ada?
    alt sudah terdaftar
        API-->>W: 422 "NIK sudah terdaftar pada akun lain..."
    else baru
        API->>DB: simpan user (NIK/KK terenkripsi, status = pending)
        API-->>W: 201 {token, user}
        Note over W: layar "Menunggu verifikasi"
    end
    A->>API: buka /admin/residents → detail warga
    A->>A: cocokkan NIK & KK dengan data kependudukan desa
    alt data cocok
        A->>API: klik "Setujui akun"
        API->>DB: status = verified, verified_by = admin, verified_at = sekarang
        API->>DB: notifikasi "Akun Anda telah diverifikasi"
        API->>DB: catat di activity_logs
    else tidak cocok
        A->>API: isi alasan, klik "Tolak akun"
        API->>DB: status = rejected + reject_reason
        API->>DB: notifikasi berisi alasan penolakan
    end
    W->>API: GET /me (Flutter memeriksa status)
    API-->>W: verification_status = verified
    Note over W: semua fitur layanan terbuka
```

Aturan yang bekerja di sini: **FR-01/02/03/04**, **AB-01** (hanya warga terverifikasi memakai layanan),
**AB-02** (satu NIK satu akun), **FR-30** (log admin).

**Status akun:**

```mermaid
stateDiagram-v2
    [*] --> pending : registrasi
    pending --> verified : admin menyetujui
    pending --> rejected : admin menolak (alasan wajib)
    rejected --> verified : admin menyetujui ulang
    verified --> rejected : admin menolak
```

**Coba sendiri:** login ke `/admin` (`admin@desaku.test` / `admin1234`) → menu **Warga** → pilih
*Budi Santoso* (menunggu verifikasi) → **Setujui akun**. Lalu login sebagai Budi lewat `curl` dan
daftarkan dia ke kegiatan: sebelumnya `403`, sekarang `201`.

## Alur 2: Mendaftar kegiatan

```mermaid
sequenceDiagram
    actor W as Warga
    participant MW as Middleware
    participant S as ActivityService
    participant DB as Database
    W->>MW: POST /activities/3/register (Bearer token)
    MW->>MW: token valid? akun verified?
    alt belum login
        MW-->>W: 401
    else belum diverifikasi
        MW-->>W: 403 "Akun Anda belum diverifikasi admin desa."
    else lolos
        MW->>S: register(user, kegiatan)
        S->>DB: BEGIN transaksi
        S->>DB: SELECT ... FOR UPDATE (kunci baris kegiatan)
        S->>S: dibatalkan? sudah lewat? sudah terdaftar? kuota penuh?
        alt salah satunya benar
            S-->>W: 422 + pesan spesifik (transaksi dibatalkan)
        else semua aman
            S->>DB: simpan pendaftaran (registered)
            S->>DB: COMMIT
            S->>DB: notifikasi "Pendaftaran kegiatan berhasil"
            S-->>W: 201 {message, activity{registered, remaining, is_registered}}
        end
    end
```

Urutan pengecekan di `ActivityService::register`, beserta pesan yang akan dilihat warga:

| # | Cek | Pesan |
|---|---|---|
| 1 | Kegiatan dibatalkan admin | "Kegiatan ini telah dibatalkan oleh penyelenggara." |
| 2 | Waktu mulai sudah lewat | "Kegiatan ini sudah lewat, pendaftaran ditutup." |
| 3 | Warga sudah terdaftar | "Anda sudah terdaftar pada kegiatan ini." |
| 4 | Kuota sudah penuh | "Kuota kegiatan sudah penuh." |

**Membatalkan** (`DELETE /activities/{id}/register`): hanya boleh sampai **24 jam sebelum mulai**.
Setelah itu: "Batas waktu pembatalan telah lewat." Pembatalan tidak menghapus baris; statusnya menjadi
`cancelled`, jadi warga bisa mendaftar lagi (selama kuota ada).

## Alur 3: Admin menerbitkan kegiatan, warga diberi tahu

```mermaid
sequenceDiagram
    actor A as Admin / Admin konten
    participant API as Backend
    participant DB as Database
    participant Q as Antrean (Redis)
    participant FCM as Firebase
    actor W as Semua warga terverifikasi
    A->>API: isi form kegiatan di /admin/activities/create
    API->>API: validasi (judul, waktu harus di masa depan, kuota ≥ 1, dst.)
    API->>DB: simpan kegiatan
    API->>DB: catat di activity_logs
    loop per 200 warga terverifikasi
        API->>DB: notifikasi "Kegiatan baru: ..." untuk tiap warga
        opt FCM sudah dikonfigurasi
            API->>Q: antre push notification
        end
    end
    Q->>FCM: worker `queue` mengirim
    FCM-->>W: push muncul di HP
    W->>API: GET /notifications (buka tab notifikasi)
    API-->>W: daftar notifikasi, type "activity", target_id = id kegiatan
```

Pengumuman (kategori `pengumuman`) mengalir sama. Berita biasa **tidak** memicu notifikasi, agar warga
tidak kebanjiran pemberitahuan.

## Alur 4: Pengajuan bantuan dari awal sampai keputusan

Ini alur paling kaya, karena melibatkan formulir dinamis, dokumen, status berjenjang, dan alasan.

```mermaid
sequenceDiagram
    actor W as Warga
    participant API as Backend
    participant DB as Database
    participant FS as Disk privat
    actor A as Admin
    W->>API: GET /aid-programs
    API-->>W: program + form_fields + required_documents + is_open
    Note over W: Flutter menggambar formulir dari form_fields
    W->>API: POST /aid-programs/2/applications (multipart: data[...] + documents[N])
    API->>API: warga terverifikasi? periode dibuka? belum pernah mengajukan?
    API->>API: validasi isian per tipe + 3 dokumen wajib
    API->>DB: simpan pengajuan (status sent) + riwayat pertama
    API->>FS: simpan 3 berkas (nama acak)
    API->>DB: notifikasi "Pengajuan terkirim"
    API-->>W: 201
    A->>API: /admin/applications → buka pengajuan
    A->>FS: lihat dokumen (hanya admin login)
    A->>API: ubah status → "Perlu Perbaikan" + alasan "KK buram"
    API->>DB: status = needs_fix, riwayat +1, activity_logs +1
    API->>DB: notifikasi "Status pengajuan berubah"
    W->>API: GET /applications/1
    API-->>W: status needs_fix, reason, history (linimasa)
    W->>API: POST /applications/1/resubmit (isian + dokumen yang diperbaiki)
    API->>DB: status = sent lagi, riwayat +1 "Warga mengirim ulang perbaikan."
    A->>API: ubah status → "Disetujui"
    API->>DB: status = approved (final), notifikasi ke warga
```

**Status pengajuan:**

```mermaid
stateDiagram-v2
    [*] --> sent : warga mengirim
    sent --> verifying : admin
    sent --> needs_fix : admin + alasan
    sent --> approved : admin
    sent --> rejected : admin + alasan
    verifying --> needs_fix : admin + alasan
    verifying --> approved : admin
    verifying --> rejected : admin + alasan
    needs_fix --> sent : warga memperbaiki
    approved --> [*]
    rejected --> [*]
```

- `approved` dan `rejected` bersifat **final**: setelah itu tombol ubah status tidak tersedia dan server
  menolak ("Pengajuan yang sudah Disetujui atau Ditolak tidak dapat diubah lagi.").
- Alasan **wajib** untuk `needs_fix` dan `rejected` (AB-05).
- Warga hanya bisa memperbaiki saat status `needs_fix` (FR-22).
- **Disetujui ≠ dana cair.** Sesuai AB-04, aplikasi hanya mencatat permohonan; penetapan akhir penerima
  tetap keputusan pemerintah desa.

Setiap perubahan status terjadi di `AidApplicationService::changeStatus` dalam satu transaksi:
ubah status, tambah riwayat, tulis log admin. Setelah itu baru notifikasi dikirim.

## Alur 5: Notifikasi

```mermaid
flowchart TD
    E["Peristiwa:<br/>verifikasi, kegiatan baru, pengumuman,<br/>status pengajuan, daftar/batal kegiatan"] --> N["NotificationService::notify"]
    N --> T["tabel notifications<br/>(riwayat di dalam aplikasi)"]
    N --> C{"FCM aktif?"}
    C -- ya --> J["job di Redis"] --> W["worker queue"] --> F["Firebase"] --> H["notifikasi di HP"]
    C -- tidak --> X["selesai"]
    T --> L["GET /notifications<br/>GET /notifications/unread-count"]
    L --> U["Flutter: daftar + lencana angka"]
    U --> R["POST /notifications/{id}/read<br/>POST /notifications/read-all"]
```

Setiap notifikasi membawa `type` dan `target_id`, misalnya `type: "aid"`, `target_id: "1"`. Dengan itu
Flutter tahu: ketuk notifikasi ini → buka detail pengajuan nomor 1. Jenis `type`:
`activity` (kegiatan), `aid` (bantuan), `news` (berita/pengumuman), `account` (akun/verifikasi).

## Alur 6: Satu hari di Desa Sukamaju (skenario utuh)

| Waktu | Kejadian | Komponen yang bekerja |
|---|---|---|
| 08.00 | Bu Siti mengunduh aplikasi dan mendaftar | `POST /auth/register` → status `pending` |
| 09.00 | Mas Rizki (admin) memeriksa NIK dan KK Bu Siti, lalu menyetujui | Panel admin → notifikasi ke Bu Siti |
| 09.05 | Bu Siti menerima notifikasi, membuka aplikasi | `GET /notifications`, `GET /me` |
| 09.10 | Ia melihat Posyandu minggu depan, lalu mendaftar | `POST /activities/{id}/register` (kuota dikunci) |
| 10.00 | Ia membuka program "Bantuan Ibu Hamil", mengisi formulir, memotret KTP/KK/KIA | `GET /aid-programs`, `POST .../applications` (multipart) |
| 13.00 | Mas Rizki memeriksa dokumen, KK terlihat buram: "Perlu Perbaikan" + alasan | Panel admin → status + riwayat + notifikasi |
| 13.10 | Bu Siti membaca alasan di aplikasi, memotret ulang KK, mengirim perbaikan | `GET /applications/{id}`, `POST .../resubmit` |
| 15.00 | Mas Rizki menyetujui | Status `approved`, final |
| 15.01 | Bu Siti menerima notifikasi "kini berstatus Disetujui" | Linimasa di aplikasi lengkap dengan alasan |

Semua ini **sudah bisa dijalankan sekarang** lewat `curl` + panel admin, sebelum Flutter tersambung.

## Siapa boleh apa

| Kemampuan | Warga belum verifikasi | Warga terverifikasi | Admin konten | Admin penuh |
|---|:-:|:-:|:-:|:-:|
| Login | ✅ | ✅ | via /admin | via /admin |
| Membaca berita, kegiatan, program | ✅ | ✅ | – | – |
| Mendaftar kegiatan | ❌ | ✅ | – | – |
| Mengajukan bantuan | ❌ | ✅ | – | – |
| Mengubah nomor HP / foto sendiri | ✅ | ✅ | – | – |
| Kelola kegiatan | – | – | ✅ | ✅ |
| Kelola berita/pengumuman | – | – | ✅ | ✅ |
| Verifikasi warga | – | – | ❌ | ✅ |
| Proses pengajuan, kelola program bantuan | – | – | ❌ | ✅ |
| Kelola akun admin, lihat log | – | – | ❌ | ✅ |

## Latihan

1. Ikuti **Alur 4** sendiri: login sebagai warga demo, ajukan program 1 (lihat `API.md` untuk perintahnya),
   lalu di panel admin ubah ke "Perlu Perbaikan" dengan alasan, lalu perbaiki lewat `resubmit`. Perhatikan
   `history` bertambah di setiap langkah.
2. Di panel admin, tolak sebuah akun **tanpa** alasan. Apa yang terjadi? Lalu dengan alasan.
3. Buat kegiatan dengan kuota 1. Daftarkan dua warga berbeda secara berurutan. Apa pesan untuk warga kedua?
4. Ubah status pengajuan menjadi "Disetujui", lalu coba ubah lagi. Di mana penolakannya terjadi: di tombol
   atau di server? (Petunjuk: coba lewat `curl`/form dan baca `AidApplicationService::changeStatus`.)
5. Setelah admin memublikasikan kegiatan, cek `GET /notifications` milik warga demo. Notifikasi apa yang bertambah?

## Cek pemahaman

1. Pada Alur 2, kenapa pengecekan kuota dan penyimpanan harus berada dalam satu transaksi?
2. Kenapa pengumuman memicu notifikasi, tetapi berita biasa tidak?
3. Sebutkan dua hal yang membedakan status `needs_fix` dari `rejected`.
4. Kenapa status `approved` bersifat final dan tidak dihapus dari riwayat?
5. Dalam skenario Bu Siti, di langkah mana tepatnya `lockForUpdate` bekerja?
