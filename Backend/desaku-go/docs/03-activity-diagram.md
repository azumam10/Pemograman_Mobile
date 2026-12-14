# 03. Activity Diagram dan Sequence Diagram

Diagram mengikuti kode di `app/services/`. Nama fungsi dicantumkan agar mudah dicocokkan.

## 1. Pendaftaran dan verifikasi warga
`AuthService.Register`, `ResidentService.Approve` dan `Reject`

```mermaid
flowchart TD
    A([Mulai]) --> B[Warga isi nama, NIK, KK, nomor HP, sandi]
    B --> C{Validasi lolos?}
    C -- Tidak --> C1[Galat per kolom 422] --> B
    C -- Ya --> D{NIK atau nomor HP sudah terdaftar?}
    D -- Ya --> D1[Tolak: data ganda] --> B
    D -- Tidak --> E[Enkripsi NIK dan KK, hash sandi bcrypt, simpan nik_hash]
    E --> F[Simpan akun status PENDING]
    F --> G[Terbitkan token, warga masuk aplikasi]
    G --> H[Warga bisa baca berita, belum bisa daftar kegiatan atau ajukan bantuan]
    H --> I[Admin Penuh membuka Verifikasi Warga]
    I --> J{Keputusan}
    J -- Setujui --> K[Status VERIFIED, catat verified_by dan waktu]
    J -- Tolak --> L[Isi alasan wajib, status REJECTED]
    K --> M[Catat log admin dan kirim pemberitahuan WhatsApp, cadangan email]
    L --> M
    M --> Z([Selesai])
```

## 2. Pendaftaran kegiatan dengan kuota
`ActivityService.Register` (transaksi + `SELECT … FOR UPDATE`)

```mermaid
flowchart TD
    A([Warga menekan Daftar]) --> B{Terverifikasi?}
    B -- Tidak --> B1[403: belum diverifikasi] --> Z
    B -- Ya --> C[Mulai transaksi, kunci baris kegiatan]
    C --> D{Kegiatan ditemukan?}
    D -- Tidak --> D1[404] --> R[Batalkan transaksi] --> Z
    D -- Ya --> E{Dibatalkan?}
    E -- Ya --> E1[Tolak: dibatalkan penyelenggara] --> R
    E -- Tidak --> F{Sudah lewat?}
    F -- Ya --> F1[Tolak: pendaftaran ditutup] --> R
    F -- Tidak --> G{Sudah terdaftar aktif?}
    G -- Ya --> G1[Tolak: sudah terdaftar] --> R
    G -- Tidak --> H[Hitung pendaftar aktif]
    H --> I{Jumlah >= kuota?}
    I -- Ya --> I1[Tolak: kuota penuh] --> R
    I -- Tidak --> J{Pernah mendaftar lalu batal?}
    J -- Ya --> J1[Hidupkan baris lama: registered, hapus cancelled_at]
    J -- Tidak --> J2[Buat baris pendaftaran baru]
    J1 --> K[Commit transaksi]
    J2 --> K
    K --> L[Kirim notifikasi Pendaftaran berhasil]
    L --> Z([Selesai])
```

Kunci baris membuat dua pendaftar bersamaan diproses bergantian, sehingga kursi terakhir tidak bisa terjual dua kali. Tes `TestConcurrentRegistrationNeverExceedsQuota` memeriksa ini, tetapi **baru dijalankan pada SQLite**. Penguncian di MySQL belum terbukti.

## 3. Pengajuan bantuan dan perubahan status
`AidService.Submit`, `Resubmit`, `ChangeStatus`

```mermaid
stateDiagram-v2
    [*] --> SENT: Warga mengirim pengajuan
    SENT --> VERIFYING: Admin mulai verifikasi
    SENT --> NEEDS_FIX: Admin minta perbaikan (alasan wajib)
    SENT --> APPROVED: Admin setujui
    SENT --> REJECTED: Admin tolak (alasan wajib)
    VERIFYING --> NEEDS_FIX
    VERIFYING --> APPROVED
    VERIFYING --> REJECTED
    NEEDS_FIX --> SENT: Warga kirim ulang perbaikan
    NEEDS_FIX --> APPROVED
    NEEDS_FIX --> REJECTED
    APPROVED --> [*]: final, tidak bisa diubah
    REJECTED --> [*]: final, tidak bisa diubah
```

```mermaid
flowchart TD
    A([Warga membuka program]) --> B{Program aktif dan periode terbuka?}
    B -- Tidak --> B1[Tolak] --> Z
    B -- Ya --> C[Isi formulir dinamis, unggah dokumen wajib]
    C --> D{Jawaban dan berkas valid? jpg, jpeg, png, pdf}
    D -- Tidak --> D1[Galat per kolom 422] --> C
    D -- Ya --> E{Sudah pernah mengajukan program ini?}
    E -- Ya --> E1[Tolak: pengajuan ganda] --> Z
    E -- Tidak --> F[Transaksi: simpan pengajuan SENT, simpan berkas, tulis riwayat]
    F --> G{Transaksi berhasil?}
    G -- Tidak --> G1[Hapus berkas yang sudah tertulis] --> Z
    G -- Ya --> H[Notifikasi: Pengajuan terkirim]
    H --> I[Admin membuka pengajuan]
    I --> J[Admin pilih status baru]
    J --> K{Status saat ini final?}
    K -- Ya --> K1[Tolak: tidak dapat diubah lagi] --> Z
    K -- Tidak --> L{Status perlu alasan dan alasan kosong?}
    L -- Ya --> L1[Tolak: alasan wajib] --> J
    L -- Tidak --> M[Transaksi: ubah status + tulis riwayat]
    M --> N[Catat log admin, kirim WhatsApp cadangan email ke warga]
    N --> O{Status NEEDS_FIX?}
    O -- Ya --> P[Warga memperbaiki dan kirim ulang, dokumen berlabel sama diganti] --> H
    O -- Tidak --> Z([Selesai])
```

## 4. Login dan lupa sandi (OTP)
`AuthService.Login`, `ForgotPassword`, `ResetPassword`, `OTPService`

```mermaid
sequenceDiagram
    actor W as Warga
    participant A as Aplikasi Flutter
    participant S as Server Go
    participant Q as Antrean deliveries
    participant G as WhatsApp lalu Email

    W->>A: Lupa sandi, isi nomor HP
    A->>S: POST /auth/forgot-password
    S->>S: Cek pembatas laju (5 per menit per IP)
    S->>S: Cari akun, bangkitkan kode 6 digit, simpan hash, berlaku 5 menit
    S->>Q: Antre pesan OTP (prioritas tertinggi)
    S-->>A: Pesan netral (tidak membocorkan nomor terdaftar atau tidak)
    Q->>G: Pekerja kirim WhatsApp
    alt WhatsApp gagal atau nonaktif
        Q->>G: Kirim email cadangan
    end
    G-->>W: Kode OTP
    W->>A: Isi kode dan sandi baru
    A->>S: POST /auth/reset-password
    S->>S: Cek kode: belum kedaluwarsa, percobaan kurang dari 5
    alt Kode benar
        S->>S: Ganti sandi, tandai kode terpakai, cabut semua sesi
        S-->>A: Berhasil
    else Kode salah
        S->>S: Tambah jumlah percobaan
        S-->>A: Kode OTP salah
    end
```

## 5. Alur pengiriman pemberitahuan
`NotificationService`, `DeliveryService.ToChannels` dan `Run`, `ProcessDue`

```mermaid
flowchart TD
    E([Peristiwa: status bantuan, verifikasi akun, kegiatan dibatalkan, siaran]) --> T{Tingkat}
    T -- 1: Notify --> N1[Simpan riwayat dalam aplikasi + push FCM]
    T -- 2: NotifyExternal --> N2[Tingkat 1 + pilih saluran]
    T -- 3: Broadcast --> N3[Tingkat 1 + saluran sesuai NOTIFY_BROADCAST_CHANNELS, default email]
    N2 --> C{Pilih saluran per warga}
    N3 --> C
    C --> C1[WhatsApp dipakai bila warga tidak opt-out dan punya nomor HP]
    C --> C2[Email dipakai bila warga tidak opt-out dan email kontak sudah dikonfirmasi]
    C1 --> Q[(Tabel deliveries status pending, ada saluran cadangan)]
    C2 --> Q
    Q --> W[Pekerja goroutine tiap 2 detik atau saat dibangunkan]
    W --> P[Ambil maksimal 25 pesan jatuh tempo, urut prioritas lalu id]
    P --> X{Sudah melewati expires_at?}
    X -- Ya --> SK[Status skipped: kedaluwarsa sebelum terkirim] --> Z
    X -- Tidak --> L{Email dan batas harian tercapai?}
    L -- Ya --> DL[Tunda sampai besok, bukan dibuang] --> Z
    L -- Tidak --> K[Kirim lewat saluran]
    K --> R{Berhasil?}
    R -- Ya --> OK[Status sent, isi OTP diganti [dihapus]] --> Z
    R -- Tidak --> F{Ada saluran cadangan atau sisa percobaan?}
    F -- Ya --> RT[Pindah ke cadangan atau jadwalkan ulang dengan jeda bertahap] --> Q
    F -- Tidak --> FL[Status failed, admin dapat mengulang lewat retryDelivery] --> Z
    Z([Selesai])
```

Pembersihan: pesan berstatus `sent` atau `skipped` yang lebih tua dari 30 hari dihapus.
