# 01. ERD dan Kamus Data

Sumber: `app/models/models.go`. Tabel dibuat oleh GORM `AutoMigrate` (urutan induk dulu, lihat `models.All()`). Tipe di bawah mengikuti tag GORM. Di MySQL, `string` tanpa `size` menjadi `varchar(191)` dan `text` tetap `text`.

## ERD

```mermaid
erDiagram
    USERS ||--o{ PERSONAL_ACCESS_TOKENS : "memiliki sesi"
    USERS ||--o{ DEVICE_TOKENS : "memiliki perangkat"
    USERS ||--o{ NOTIFICATIONS : "menerima"
    USERS ||--o{ ACTIVITY_REGISTRATIONS : "mendaftar"
    ACTIVITIES ||--o{ ACTIVITY_REGISTRATIONS : "diikuti"
    USERS ||--o{ AID_APPLICATIONS : "mengajukan"
    AID_PROGRAMS ||--o{ AID_APPLICATIONS : "menerima"
    AID_APPLICATIONS ||--o{ APPLICATION_STATUS_HISTORIES : "riwayat"
    AID_APPLICATIONS ||--o{ APPLICATION_DOCUMENTS : "berkas"
    USERS ||--o{ NEWS : "menulis (author_id)"
    USERS ||--o{ ACTIVITY_LOGS : "dicatat (admin_id)"
    USERS ||--o{ DELIVERIES : "tujuan (user_id)"

    USERS {
        int id PK
        string name
        string email UK
        string phone UK
        text nik "terenkripsi AES-256-GCM"
        string nik_hash UK "SHA-256 untuk cek unik"
        text kk "terenkripsi"
        string password "bcrypt"
        string role "resident|super_admin|admin|content_admin"
        string verification_status "pending|verified|rejected"
        text reject_reason
        string photo_path
        datetime verified_at
        int verified_by
        datetime disabled_at "NULL = aktif"
        string contact_email
        datetime contact_email_verified_at
        bool whatsapp_opt_out
        bool email_opt_out
    }
    PERSONAL_ACCESS_TOKENS {
        int id PK
        int user_id FK
        string name
        string token_hash UK "SHA-256"
        datetime last_used_at
    }
    VERIFICATION_CODES {
        int id PK
        string phone
        string purpose
        string code_hash
        int attempts
        datetime expires_at
        datetime consumed_at
    }
    DEVICE_TOKENS {
        int id PK
        int user_id FK
        string token UK "token FCM"
        string platform
    }
    NOTIFICATIONS {
        string id PK "UUID"
        int user_id FK
        string type "activity|aid|news|account"
        string title
        text body
        string target_id
        datetime read_at
    }
    ACTIVITIES {
        int id PK
        string title
        text description
        datetime starts_at
        string location
        string organizer
        string category
        int quota
        string status "published|cancelled"
    }
    ACTIVITY_REGISTRATIONS {
        int id PK
        int user_id FK "UK bersama activity_id"
        int activity_id FK
        string status "registered|cancelled"
        datetime registered_at
        datetime cancelled_at
    }
    AID_PROGRAMS {
        int id PK
        string name
        text description
        string icon
        json requirements
        json form_fields "formulir dinamis"
        json required_documents
        date period_start
        date period_end
        bool is_active
    }
    AID_APPLICATIONS {
        int id PK
        int user_id FK "UK bersama aid_program_id"
        int aid_program_id FK
        json data "jawaban formulir"
        string status "sent|verifying|needs_fix|approved|rejected"
        text status_reason
        datetime submitted_at
    }
    APPLICATION_STATUS_HISTORIES {
        int id PK
        int aid_application_id FK
        string status
        text reason
        int changed_by "id admin, NULL = warga"
        datetime created_at
    }
    APPLICATION_DOCUMENTS {
        int id PK
        int aid_application_id FK
        string label
        string original_name
        string path "folder private"
        string mime
        int size
    }
    NEWS {
        int id PK
        string title
        text body
        string category "berita|pengumuman"
        string image_path
        datetime published_at
        int author_id FK
    }
    ACTIVITY_LOGS {
        int id PK
        int admin_id FK
        string action
        string subject_type
        int subject_id
        text description
    }
    DELIVERIES {
        int id PK
        int user_id FK
        string channel "email|whatsapp"
        string kind "otp|status|account|activity|news|verify"
        string recipient
        string subject
        text body "diganti [dihapus] untuk OTP setelah diproses"
        int priority
        string status "pending|sent|failed|skipped"
        int attempts
        int max_attempts
        datetime next_attempt_at
        string fallback "saluran cadangan"
        text last_error
        datetime sent_at
    }
```

Catatan membaca diagram:
- `VERIFICATION_CODES` dan `DELIVERIES` mengacu ke pengguna lewat nomor HP atau `user_id` tanpa kunci asing yang dipaksakan di sebagian kolom, karena OTP dikirim sebelum pengguna login.
- `APPLICATION_STATUS_HISTORIES.changed_by` dan `USERS.verified_by` menyimpan id admin tanpa constraint FK (tidak ada tag `constraint` di model).
- `ACTIVITY_REGISTRATIONS` tidak dihapus saat warga membatalkan. Barisnya diubah menjadi `cancelled`, sehingga warga bisa mendaftar lagi (baris yang sama dihidupkan kembali).

## Relasi dan perilaku hapus (`OnDelete`)

| Tabel anak | Induk | Saat induk dihapus |
|---|---|---|
| `activity_registrations.user_id` | users | CASCADE |
| `aid_applications.user_id` | users | CASCADE |
| `aid_applications.aid_program_id` | aid_programs | CASCADE |
| `application_documents.aid_application_id` | aid_applications | CASCADE |
| `application_status_histories.aid_application_id` | aid_applications | CASCADE |
| `news.author_id` | users | SET NULL |
| `activity_logs.admin_id` | users | SET NULL |

Dalam praktik, program bantuan yang punya pengajuan dan kegiatan yang punya pendaftar **ditolak penghapusannya** oleh service (harus dinonaktifkan atau dibatalkan). Akun juga tidak dihapus untuk warga: dinonaktifkan lewat `disabled_at`.

## Batas unik dan indeks penting

| Nama | Kolom | Fungsi |
|---|---|---|
| `users.email`, `users.phone` | unik | akun tidak ganda |
| `users.nik_hash` | unik | NIK ganda ditolak tanpa menyimpan NIK terang |
| `uq_user_activity` | (`user_id`, `activity_id`) | satu baris pendaftaran per warga per kegiatan |
| `uq_user_program` | (`user_id`, `aid_program_id`) | **satu pengajuan per warga per program** (pertahanan terakhir atas pengajuan ganda) |
| `personal_access_tokens.token_hash` | unik | token tidak bisa ditebak dari DB |
| `device_tokens.token` | unik | satu token FCM satu baris |
| `idx_delivery_due` | (`channel`, `status`, `priority`) | pekerja antrean mengambil pesan yang jatuh tempo |

## Kamus data per tabel

### users
| Kolom | Tipe | Keterangan |
|---|---|---|
| id | int PK | |
| name | varchar(100) | wajib |
| email | varchar(150) unik, boleh NULL | dipakai login pegawai |
| phone | varchar(20) unik, boleh NULL | dipakai login dan OTP warga |
| nik | text | terenkripsi AES-256-GCM, kunci dari `APP_KEY` |
| nik_hash | varchar(64) unik | SHA-256 NIK untuk cek duplikat |
| kk | text | terenkripsi |
| password | varchar(100) | bcrypt |
| role | varchar(20) indeks | `resident`, `super_admin`, `admin`, `content_admin` |
| verification_status | varchar(20) indeks | `pending`, `verified`, `rejected` |
| reject_reason | text | alasan penolakan verifikasi |
| photo_path | string | path relatif di `storage/app/public` |
| verified_at, verified_by | datetime, int | siapa dan kapan memverifikasi |
| disabled_at | datetime | tidak NULL berarti akun nonaktif |
| contact_email, contact_email_verified_at | string, datetime | email pemberitahuan, aktif setelah dikonfirmasi kode |
| whatsapp_opt_out, email_opt_out | bool | warga mematikan saluran (default tetap menyala) |

### activities
| Kolom | Tipe | Keterangan |
|---|---|---|
| title | varchar(150) | |
| description | text | |
| starts_at | datetime indeks | patokan batas batal 24 jam |
| location, organizer | varchar(150) | |
| category | varchar(60) indeks | |
| quota | int | tidak boleh di bawah jumlah pendaftar saat diubah |
| status | varchar(20) | `published` (default) atau `cancelled` |

Kolom turunan (tidak disimpan, dihitung): `registered`, `remaining`, `isFull`, `isPast`, `canCancel`, `cancelDeadline` (= `starts_at − 24 jam`), `isRegistered`.

### aid_programs
`requirements`, `form_fields`, dan `required_documents` disimpan sebagai **JSON** pada kolom `text`. Satu elemen `form_fields` berbentuk `{key, label, kind (TEXT|NUMBER|MULTILINE|CHOICE), hint, options[]}`. Urutan `required_documents` menentukan nomor dokumen saat mengunggah (indeks 0, 1, …).

### aid_applications
`data` berisi pasangan `key → nilai` jawaban formulir. `status_reason` terisi bila status `needs_fix` atau `rejected`.

### deliveries
Antrean pesan WhatsApp dan email. `kind = otp` diberi `priority` tertinggi. Setelah diproses, isi pesan OTP dihapus dari kolom `body`. `fallback` berisi saluran cadangan, misalnya `email` untuk pesan WhatsApp.
