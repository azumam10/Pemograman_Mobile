# 15. Alur End-to-End dan Proyek Akhir

**Tujuan:** menyatukan semuanya: mengikuti **satu ketukan jari** dari layar HP sampai database dan kembali.
**Prasyarat:** materi 1–14 (atau minimal jalur cepat).

## 1. Satu fitur dari ujung ke ujung: "Daftar Kegiatan"

Skenario: Budi (warga **terverifikasi**) menekan **Daftar** pada "Senam Lansia Sehat". Kuota 50, sudah 49 orang.

```
[1] FLUTTER   tombol Daftar → appState.registerActivity(5)
        │
[2] FLUTTER   ApiClient.post('/activities/5/register')
        │      • tambah header  Authorization: Bearer <token dari Keychain>
        │      • batas waktu 20 detik
        ▼
═════════════════════════  HTTP POST /api/v1/activities/5/register  ═════════════════════════
        ▼
[3] GO        middleware.Authenticate: hash token → cari di personal_access_tokens → user = Budi
        │
[4] GO        routes.go: c.Verified(c.ActivityRegister)
        │      • Budi terverifikasi? ya → lanjut (kalau tidak: 403 "Akun Anda belum diverifikasi admin desa.")
        │
[5] GO        controller ActivityRegister: ambil {id}=5 → panggil service
        │
[6] GO        ActivityService.Register  ── di dalam TRANSAKSI ──
        │      a. kunci baris kegiatan 5 (SELECT … FOR UPDATE)
        │      b. dibatalkan? lewat? sudah terdaftar?
        │      c. hitung peserta = 49 < kuota 50 → boleh
        │      d. INSERT ke activity_registrations
        │      e. COMMIT (kunci dilepas)
        │
[7] GO        setelah commit: NotifyTarget → simpan notifikasi di riwayat aplikasi (+ push FCM bila aktif).
        │      Konfirmasi pendaftaran TIDAK dikirim lewat WhatsApp/email (bukan kabar kritis).
        │
[8] GO        resources.Activity(a) → JSON (snake_case)  →  201 Created
        ▼
═════════════════════════  HTTP 201 {"message":"Pendaftaran berhasil.","activity":{...}} ═════
        ▼
[9] FLUTTER   ApiClient mengembalikan Map → AppState memuat ulang → notifyListeners()
[10] FLUTTER  ListenableBuilder menggambar ulang: tombol jadi "Batalkan", sisa kuota 0

 (kontras)            bila admin MENOLAK pengajuan bantuan, jalurnya NotifyExternal: riwayat + antrean deliveries,
                      pekerja 2 detik kemudian kirim WhatsApp; gagal? → email.
 (di panel admin)     "Pengiriman Pesan" menampilkan pesan antrean (mis. kabar status bantuan) dengan tujuan tersamar; grafik "Keterisian kegiatan" ikut naik.
```

### Bagaimana jika yang menekan **Citra**, 1 detik setelah Budi?
Kuota sudah 50. Di langkah 6c ia mendapat "Kuota kegiatan sudah penuh." → `BusinessError` 422 → `writeError` →
`ApiException.displayMessage` → ditampilkan di Flutter. **Tidak ada satu baris pun kode Flutter yang tahu aturan kuota.**

### Bagaimana jika Budi **dan** Citra menekan di milidetik yang sama?
Karena langkah 6a mengunci baris, salah satunya menunggu. Itulah gunanya transaksi + kunci (materi 5).

## 2. Peta: konsep → materi → file

| Konsep | Materi | File |
|---|---|---|
| Klien-server, HTTP | 1 | n/a |
| Berlapis (route → controller → service → model) | 2, 3 | `routes/`, `app/*` |
| Model & enkripsi NIK | 4 | `app/models/models.go`, `app/support/support.go` |
| Transaksi, kuota, mesin status | 5 | `app/services/activity.go`, `aid.go` |
| Token, peran, pembatas laju | 6 | `app/services/auth.go`, `app/http/middleware/` |
| REST & kontrak JSON | 7 | `app/http/controllers/apiv1/`, `resources/` |
| GraphQL & directive | 8 | `app/graphql/` |
| Antrean pesan, fallback | 9 | `app/services/delivery.go`, `senders.go` |
| Panel tanpa framework | 10 | `web/admin/app.js` |
| Grafik SVG | 11 | `web/admin/charts.js` |
| Flutter, state, token aman | 12 | `Frontend/desaku/lib/core/` |
| Tes | 13 | `tests/` |
| Docker | 14 | `Dockerfile`, `docker-compose.yml` |

## 3. Latihan bertingkat

### Level 1: membaca
1. Telusuri "ubah status pengajuan menjadi Ditolak" dari panel sampai database. File mana yang dilewati? (Petunjuk: `appDetail` di `app.js` → mutation `changeApplicationStatus` → resolver → `AidService.ChangeStatus`.)
2. Temukan semua tempat yang memeriksa `IsFinal()`.

### Level 2: mengubah kecil
3. Ubah batas pembatalan kegiatan dari 24 jam menjadi 12 jam (`ActivityService.Cancel`). Tes mana yang gagal? Perbarui tesnya.
4. Tambahkan field `phone` kontak penyelenggara pada kegiatan: model → migrasi otomatis → resources → schema GraphQL → panel.

### Level 3: fitur baru
5. **Ekspor CSV peserta kegiatan** (fitur FR-29 yang belum ada). Rancang: query GraphQL atau endpoint REST? siapa yang boleh (`@admin`)? Tulis tesnya dulu.
6. **Sambungkan modul kegiatan di Flutter** memakai resep materi 12 bagian 6.
7. **Grafik baru** "Pendaftar kegiatan per minggu": tambahkan deret di `DashboardService`, field di schema, `Charts.line` di panel (warna baru? ingat aturan satu entitas satu warna).

### Level 4: tantangan arsitektur
8. Pembatas laju kita hanya per proses. Bagaimana jika dijalankan dua instance? (Petunjuk: simpan hitungan di database atau Redis.)
9. Skrip migrasi data lama dari Laravel: NIK/KK terenkripsi dengan format berbeda, sandi dengan hash berbeda. Apa langkahnya?

## 4. Proyek akhir (untuk dikumpulkan sebagai tugas)

Bangun **fitur "Pengaduan Warga"** secara penuh:

| Bagian | Yang harus ada |
|---|---|
| Aturan | warga terverifikasi mengirim pengaduan (judul, isi, foto opsional); admin mengubah status: Diterima → Diproses → Selesai; status Selesai final; alasan wajib bila Ditolak |
| Database | model `Complaint` + relasi ke `User` |
| Service | `ComplaintService` dengan semua aturan, transaksi bila perlu, notifikasi saat status berubah |
| REST | `POST /complaints`, `GET /me/complaints` (+ bentuk JSON snake_case) |
| GraphQL | query & mutation admin dengan directive yang tepat |
| Panel | halaman baru di grup "Layanan Warga" + 1 grafik status (donat) |
| Flutter | layar daftar + form + tersambung ke API |
| Tes | minimal 6 tes, termasuk satu yang kamu **rusak sengaja** untuk membuktikan ia menangkap bug |
| Dokumen | satu halaman menjelaskan alurnya dengan diagram urutan |

Rubrik: kebenaran aturan (30), keamanan/hak akses (20), kualitas tes (20), tampilan & grafik (15), kebersihan kode & dokumen (15).

## 5. Kesalahan umum pemula (daftar waspada)

- Menaruh aturan bisnis di controller/Flutter saja → bisa dilewati pintu lain.
- Mengira menyembunyikan tombol = aman.
- Menyimpan token/sandi mentah.
- Mengubah bentuk JSON tanpa memperhatikan aplikasi yang sudah terpasang.
- Mengirim email/WhatsApp langsung di dalam request.
- Tes yang tidak pernah dilihat gagal.
- `innerHTML` dengan data pengguna.
- Mengganti `APP_KEY` setelah ada data.
- Menyalahkan kode padahal daemon Docker yang macet.

## 6. Penutup: cara berpikir yang dibawa pulang

1. **Server yang berwenang.** Klien hanya tampilan dan kenyamanan.
2. **Satu aturan, satu tempat.** Banyak pintu, satu service.
3. **Gagal dengan jujur.** Galat berkode, pesan jelas, jangan bocorkan yang rahasia.
4. **Buktikan, jangan percaya.** Tes yang pernah kamu lihat merah.
5. **Batas itu jujur.** Tahu apa yang belum diuji sama pentingnya dengan apa yang sudah.

Selesai. Kembali ke [00_peta_belajar.md](00_peta_belajar.md) untuk mengulang jalur lain.
