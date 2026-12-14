# 09. OTP dan Notifikasi (Email, WhatsApp, Antrean)

**Tujuan:** paham cara pesan dikirim dengan andal: antrean, percobaan ulang, cadangan saluran, dan batas gratis.
**Prasyarat:** materi 6.

## 1. Kebutuhan

- **OTP** (kode sekali pakai) untuk lupa sandi dan konfirmasi email.
- **Kabar penting**: status bantuan berubah, akun terverifikasi, kegiatan dibatalkan.
- **Siaran**: kegiatan baru, pengumuman.
- Syarat dari pengguna: lewat **WhatsApp atau email, cari yang gratis.**

## 2. Fakta soal "gratis" (jujur)

- **Email**: ada layanan SMTP dengan kuota gratis harian (kami memakai batas harian yang bisa diatur, default 300). Angka layanan bisa berubah, cek halaman harga penyedia.
- **WhatsApp**: jalur resmi dari Meta **berbayar per pesan**. Gateway tidak resmi memang murah/gratis tetapi **berisiko nomor diblokir**.
  Maka desainnya: **WhatsApp opsional, email adalah cadangan yang selalu ada.**
- Selama pengaturan default (`EMAIL_DRIVER=log`, `WHATSAPP_DRIVER=off`) **tidak ada pesan yang benar-benar keluar**; isinya hanya dicatat di log. Aman untuk belajar.

## 3. Kenapa pakai antrean, bukan kirim langsung?

Mengirim email butuh jaringan ke pihak luar: bisa lambat atau gagal. Kalau dikirim di tengah request:
- warga menunggu lama,
- kalau gagal, pesan hilang,
- kalau server restart di tengah jalan, pesan lenyap.

Solusi: **simpan dulu ke tabel `deliveries`, kirim belakangan oleh pekerja.**

```
  request warga                          pekerja latar belakang (goroutine)
  ────────────                           ──────────────────────────────────
  Ubah status → simpan baris di          setiap 2 detik (atau saat dibangunkan):
  tabel deliveries (status: queued) ──►   ambil baris yang sudah jatuh tempo
  langsung balas 200 (cepat!)             kirim lewat saluran
                                          ├ berhasil → sent
                                          ├ gagal    → jadwalkan ulang (backoff), attempts+1
                                          └ WhatsApp gagal → coba EMAIL (fallback)
```
Ini disebut **pola outbox/antrean**. Pesan tersimpan di database, jadi **tahan restart**.

Pekerjanya dinyalakan di `cmd/server/main.go`: `go svc.Delivery.Run(ctx)` (goroutine = kerja paralel ringan).

## 4. Aturan saluran

Ada tiga tingkat pemberitahuan (`app/services/notification.go`):

| Fungsi | Yang terjadi | Dipakai untuk |
|---|---|---|
| `Notify` / `NotifyTarget` | simpan di riwayat aplikasi + push FCM bila aktif | konfirmasi pendaftaran kegiatan |
| `NotifyExternal` / `NotifyTargetExternal` | `Notify` **ditambah** WhatsApp (cadangan email) lewat antrean | kabar penting: status bantuan, verifikasi akun, kegiatan dibatalkan |
| `Broadcast` | ke semua warga terverifikasi, saluran sesuai `NOTIFY_BROADCAST_CHANNELS` | kegiatan baru, pengumuman |

Memilih fungsi yang tepat adalah keputusan produk: tidak semua pesan layak mengeluarkan kuota email/WhatsApp.


| Jenis pesan | Saluran |
|---|---|
| OTP dan kabar penting | **WhatsApp dulu**, gagal/tidak ada → **email** |
| Siaran massal | default hanya **email** (`NOTIFY_BROADCAST_CHANNELS=email`) |

Fungsi di `app/services/delivery.go`, intinya: `SendOTP` (kode sekali pakai), `ToFirst` (coba saluran berurutan), `ToChannels` (semua saluran), `ToAddress`.
Pekerja: `Run` → `ProcessDue` (kirim yang jatuh tempo); admin bisa `Retry`.

## 5. Detail keamanan yang sengaja dibuat

| Risiko | Pencegahan |
|---|---|
| OTP bocor lewat database | isi OTP **dihapus dari DB** setelah diproses |
| spam OTP ke satu warga | maksimal **5 kode per jam** per warga |
| orang memasukkan email warga lain agar menerima kabar bantuannya | email kontak baru dipakai **setelah dikonfirmasi dengan kode** |
| admin melihat nomor/email lengkap | tujuan **disamarkan** (`MaskRecipient`) |
| kuota email harian habis | kelebihan **ditunda ke besok**, tidak dibuang |
| header email disusupi baris baru (CRLF injection) | input dibersihkan |
| warga tidak mau menerima | opt-out per saluran (`WhatsappOptOut`, `EmailOptOut`) |

Kenapa field-nya **opt-out** (bool `false` = mau menerima) bukan opt-in? Karena nilai nol di GORM adalah `false`; dengan opt-out, data lama otomatis berarti "mau menerima" dan nilai default aman.

## 6. Pola Driver (bisa diganti lewat `.env`)

Sama seperti interface di materi 3. Pilihan `EMAIL_DRIVER`: `log` (hanya catat) atau `smtp`. `WHATSAPP_DRIVER`: `off`, `log`, atau gateway HTTP generik
(nama field dan header bisa diatur: `WA_GATEWAY_*`). Di tes dipakai **pengirim palsu** sehingga kita bisa menguji "WhatsApp gagal → pindah ke email" tanpa mengirim apa pun.

Mengganti penyedia = mengubah `.env`, **tanpa menyentuh kode bisnis**. Inilah gunanya interface.

## Tebak dulu
Server mati tepat setelah menyimpan pesan di `deliveries` tetapi sebelum mengirim. Apakah pesan hilang?
<details><summary>Jawaban</summary>
Tidak. Barisnya sudah di database; saat server hidup lagi, pekerja mengambilnya.
</details>

## Coba sendiri
Jalankan dengan `EMAIL_DRIVER=log`, minta lupa sandi lewat `curl`, lalu cari kode OTP di log server (`docker compose logs app`). Buka panel admin → **Pengiriman Pesan** dan lihat tujuan yang disamarkan.

## Cek pemahaman
1. Kenapa pesan masuk antrean dulu?
2. Apa yang terjadi bila WhatsApp gagal saat mengirim OTP?
3. Kenapa email kontak harus dikonfirmasi?

<details><summary>Jawaban</summary>
1. Tahan restart, tidak memperlambat request, bisa diulang.
2. Otomatis pindah ke email (fallback).
3. Agar orang lain tak bisa mendaftarkan emailnya untuk menerima kabar bantuan warga lain.
</details>

**Lanjut ke:** [10_panel_admin_web.md](10_panel_admin_web.md)
