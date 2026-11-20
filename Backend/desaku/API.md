# DesaKu Backend: Panduan API & Panel Admin

Laravel 13 · PHP 8.4 · MySQL 8.4 · Redis · Docker. Semua perintah dijalankan dari folder ini.

## Menjalankan

```bash
bin/setup                          # sekali: buat .env (kata sandi acak)
docker compose up -d --build
bin/install-laravel                # sekali: pasang Laravel ke src/
bin/artisan migrate:fresh --seed   # buat tabel + data contoh
bin/artisan storage:link           # sekali
docker compose --profile workers up -d   # queue + scheduler (untuk push notification)
bin/artisan test                   # 21 tes otomatis (memakai sqlite, tidak menyentuh MySQL)
```

| Alamat | Fungsi |
|---|---|
| http://localhost:8000/admin | Panel admin |
| http://localhost:8000/api/v1 | REST API untuk Flutter |
| http://localhost:8080 | phpMyAdmin (`docker compose --profile tools up -d phpmyadmin`) |

**Akun contoh (hanya development)**

| Peran | Login | Sandi |
|---|---|---|
| Warga terverifikasi | NIK `3603010101900001` | `demo1234` |
| Warga menunggu verifikasi | NIK `3603010303920003` (Budi) | `demo1234` |
| Admin penuh | `admin@desaku.test` | `admin1234` |
| Admin konten | `konten@desaku.test` | `konten1234` |

**Alamat API dari Flutter:** emulator Android `http://10.0.2.2:8000/api/v1`; HP asli `http://<IP-laptop>:8000/api/v1` (ubah `APP_BIND=0.0.0.0` di `.env`, lalu `docker compose up -d`).

## Aturan umum

- Header `Accept: application/json`. Setelah login: `Authorization: Bearer <token>`.
- Respons tunggal dan daftar dibungkus `{"data": ...}`. Daftar berhalaman menambah `links` dan `meta`.
- Waktu berformat ISO 8601 dengan zona (`2026-11-25T08:00:00+07:00`).
- Nomor HP disimpan tanpa awalan 0/62 (`81234567890`); input `0812…`, `+62812…`, `62812…` semuanya diterima.
- Error validasi `422`: `{"message": "...", "errors": {"field": ["pesan"]}}`.
- Pelanggaran aturan bisnis `422` (atau `401`/`403`): `{"message": "pesan siap tampil"}`. Tampilkan `message` langsung ke pengguna.
- `401` token tidak valid · `403` akun belum diverifikasi · `404` bukan milik Anda · `429` terlalu banyak percobaan.

## Endpoint

### Akun (publik)
| Method | Path | Body | Catatan |
|---|---|---|---|
| POST | `/auth/register` | `name, nik(16), kk(16), phone, password(min 8)` | 201 `{token, user}`, status `pending`. NIK/HP dobel → 422 |
| POST | `/auth/login` | `identifier` (NIK atau HP), `password` | 200 `{token, user}`. Salah → 401. Maks 5x/menit |
| POST | `/auth/forgot-password` | `phone` | Selalu 200. Kode OTP dicatat di `storage/logs/laravel.log`; `debug_code` hanya muncul saat `APP_DEBUG=true` |
| POST | `/auth/reset-password` | `phone, code(6), password` | Semua token lama dicabut |

### Akun (login)
| Method | Path | Catatan |
|---|---|---|
| POST | `/auth/logout` | |
| GET | `/me` | `{id,name,nik_masked,kk_masked,phone,verification_status,reject_reason,photo_url}` |
| PATCH | `/me` | `phone` saja (FR-06) |
| POST | `/me/photo` | multipart `photo` (jpg/png ≤ 5 MB) |
| POST / DELETE | `/me/device-token` | `token`, `platform` (`android`/`ios`): token FCM untuk push |

`verification_status`: `pending` · `verified` · `rejected`.

### Berita
`GET /news?category=berita|pengumuman` (berhalaman, 20/hal) · `GET /news/{id}`
Field: `id,title,body,excerpt,category,category_label,image_url,published_at,author`.

### Kegiatan
| Method | Path | Catatan |
|---|---|---|
| GET | `/activities?category=&upcoming=1` | Tidak termasuk yang dibatalkan, urut terdekat |
| GET | `/activities/{id}` | |
| GET | `/me/activities` | Yang saya ikuti |
| POST | `/activities/{id}/register` | 201. Perlu akun `verified` |
| DELETE | `/activities/{id}/register` | Hanya sampai 24 jam sebelum mulai |

Field: `id,title,description,starts_at,location,organizer,category,quota,registered,remaining,is_full,is_past,is_cancelled,cancel_deadline,can_cancel,is_registered`.

### Bantuan
| Method | Path | Catatan |
|---|---|---|
| GET | `/aid-programs` · `/aid-programs/{id}` | Field `my_application_id` (null bila belum mengajukan) |
| GET | `/me/applications` · `/applications/{id}` | Lengkap dengan `program`, `documents`, `history` |
| POST | `/aid-programs/{id}/applications` | multipart, lihat di bawah. Perlu `verified` |
| POST | `/applications/{id}/resubmit` | Hanya status `needs_fix`; dokumen boleh sebagian |
| GET | `/applications/{id}/documents/{docId}` | Unduh berkas (pemilik saja), pakai header Bearer |

**Program:** `id,name,description,icon,requirements[],form_fields[],required_documents[],period_start,period_end,is_open,not_started,my_application_id`.
`form_fields[]` = `{key,label,kind(text|number|multiline|choice),hint?,options?[]}`. Bangun formulir dari sini.
`icon` = nama ikon Material tanpa awalan (`pregnant_woman`, `payments`, `home_repair_service`): petakan di Flutter.

**Kirim pengajuan (multipart/form-data):**
```
data[<key>]   = isian untuk tiap form_fields        (mis. data[pekerjaan]=Buruh tani)
documents[0]  = berkas untuk required_documents[0]  (jpg/png/pdf ≤ 10 MB)
documents[1]  = berkas untuk required_documents[1]  ...
```
**Pengajuan:** `id,program,program_id,answers{key:isian},status,status_label,reason,submitted_at,documents[{id,label,file_name,size_bytes,download_url}],history[{status,status_label,reason,time}]`.
`status`: `sent` · `verifying` · `needs_fix` · `approved` · `rejected`.

### Notifikasi
`GET /notifications` · `GET /notifications/unread-count` · `POST /notifications/{id}/read` · `POST /notifications/read-all`
Field: `id,title,body,type(activity|aid|news|account),target_id,read,time`. `target_id` = id kegiatan / pengajuan / berita sesuai `type`.

## Pemetaan ke model Flutter (`lib/core/models.dart`)

| Flutter | API |
|---|---|
| `ApplicationStatus.needsFix` | `needs_fix` (enum lain sama: sent, verifying, approved, rejected) |
| `Activity.registered/remaining/isFull/canCancel` | `registered/remaining/is_full/can_cancel` (server yang menghitung) |
| `AidApplication.data` | `answers` |
| `AidApplication.docs` / `.history` | `documents` / `history` |
| `ProgramField.kind` | `form_fields[].kind` |
| `UserProfile.password` | tidak pernah dikirim balik |

## Panel admin (`/admin`)

- **Admin penuh:** Warga (verifikasi), Pengajuan (ubah status + alasan, lihat dokumen), Program Bantuan, Kegiatan, Berita, Akun Admin, Log Aktivitas.
- **Admin konten:** hanya Kegiatan dan Berita.
- Kegiatan baru dan pengumuman otomatis menjadi notifikasi ke seluruh warga terverifikasi. Perubahan status pengajuan dan verifikasi warga memberi notifikasi ke warga yang bersangkutan.

## Keamanan & catatan penting

- NIK dan No. KK **terenkripsi** di database (pencarian lewat HMAC `nik_hash`). Di phpMyAdmin tampak acak, itu normal.
- Dokumen pengajuan di `storage/app/private`, tidak punya URL publik; hanya bisa diunduh pemilik atau admin yang login.
- **Jangan hapus/ganti `APP_KEY`** di `src/.env`: NIK dan KK yang sudah tersimpan tidak bisa didekripsi lagi.
- Replica MySQL aktif sebagai salinan (cek: `bin/replica-status`), tetapi Laravel belum membaca darinya (`DB_USE_REPLICA=false`) agar tidak terkena jeda replikasi.
- **Belum selesai / belum diuji:** push notification FCM (kode ada di `FcmService`, butuh `FCM_PROJECT_ID` + `FCM_CREDENTIALS` dari Firebase); pengiriman OTP lewat SMS/WhatsApp (sementara dicatat di log); HTTPS untuk production.
