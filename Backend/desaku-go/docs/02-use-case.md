# 02. Use Case

Aktor sesuai peran di sistem: **Warga belum terverifikasi**, **Warga terverifikasi**, **Admin Konten**, **Admin Penuh**, **Super Admin**. Pewarisan hak: Super Admin ⊃ Admin Penuh ⊃ Admin Konten. Pembatasan diterapkan oleh *directive* GraphQL `@auth`, `@verified`, `@staff`, `@admin`, `@superAdmin` dan guard REST `Auth` dan `Verified`.

## Diagram use case

```mermaid
flowchart LR
    W0([Warga belum terverifikasi])
    W1([Warga terverifikasi])
    AK([Admin Konten])
    AP([Admin Penuh])
    SA([Super Admin])

    W1 -. "mewarisi semua use case Warga belum terverifikasi" .-> W0
    AP -. "mewarisi" .-> AK
    SA -. "mewarisi" .-> AP

    subgraph AKUN[Akun dan profil]
        UC1(Daftar akun)
        UC2(Login NIK atau nomor HP)
        UC3(Lupa dan reset sandi via OTP)
        UC4(Kelola profil, foto, nomor HP)
        UC5(Konfirmasi email kontak)
        UC6(Atur saluran pemberitahuan)
    end
    subgraph INFO[Informasi]
        UC7(Baca berita dan pengumuman)
        UC8(Lihat daftar dan detail kegiatan)
        UC9(Lihat program bantuan)
        UC10(Lihat dan baca notifikasi)
    end
    subgraph LAYANAN[Layanan - wajib terverifikasi]
        UC11(Daftar kegiatan)
        UC12(Batalkan pendaftaran kegiatan)
        UC13(Ajukan bantuan dan unggah dokumen)
        UC14(Kirim ulang pengajuan perbaikan)
        UC15(Pantau status dan riwayat pengajuan)
    end
    subgraph KONTEN[Konten dan kegiatan]
        UC16(Kelola kegiatan)
        UC17(Batalkan kegiatan)
        UC18(Lihat peserta kegiatan)
        UC19(Kelola berita dan pengumuman)
        UC20(Lihat dashboard kegiatan dan berita)
    end
    subgraph LAYANANADMIN[Layanan warga - admin]
        UC21(Verifikasi warga: setujui atau tolak)
        UC22(Kelola program bantuan)
        UC23(Proses pengajuan: ubah status)
        UC24(Lihat dashboard penuh dan grafik)
        UC25(Lihat log aktivitas)
        UC26(Pantau dan ulang antrean pengiriman)
    end
    subgraph SISTEM[Administrasi sistem]
        UC27(Kelola pengguna: buat, ubah peran, hapus)
        UC28(Nonaktifkan atau aktifkan akun)
        UC29(Reset sandi pengguna)
        UC30(Lihat kondisi sistem)
    end

    W0 --- UC1 & UC2 & UC3 & UC4 & UC5 & UC6 & UC7 & UC8 & UC9 & UC10
    W1 --- UC11 & UC12 & UC13 & UC14 & UC15
    AK --- UC16 & UC17 & UC18 & UC19 & UC20
    AP --- UC21 & UC22 & UC23 & UC24 & UC25 & UC26
    SA --- UC27 & UC28 & UC29 & UC30
```

> Pegawai tidak memakai "Daftar akun". Akun pegawai dibuat oleh Super Admin (UC27) atau lewat `bin/artisan admin:create`. Pegawai masuk dengan email lewat `adminLogin`.

## Spesifikasi use case utama

### UC13. Ajukan bantuan
| | |
|---|---|
| Aktor | Warga terverifikasi |
| Prakondisi | Login. Status verifikasi `VERIFIED`. Program aktif dan periodenya terbuka |
| Alur utama | 1) Pilih program. 2) Isi formulir dinamis. 3) Unggah semua dokumen wajib (jpg, jpeg, png, pdf). 4) Kirim. 5) Sistem menyimpan pengajuan berstatus **Dikirim** dan mencatat riwayat. 6) Warga menerima notifikasi "Pengajuan terkirim" |
| Alur alternatif | Validasi gagal, galat per kolom (422). Periode ditutup: "Periode pendaftaran program ini sudah ditutup." Sudah pernah mengajukan: "Pengajuan ganda tidak diperbolehkan." Belum terverifikasi: 403 |
| Pascakondisi | Satu `aid_applications`, satu riwayat `sent`, dokumen tersimpan di folder privat |

### UC23. Proses pengajuan
| | |
|---|---|
| Aktor | Admin Penuh, Super Admin |
| Prakondisi | Pengajuan belum berstatus final (`approved` atau `rejected`) |
| Alur utama | 1) Buka pengajuan, tinjau jawaban dan dokumen. 2) Pilih status: Sedang Diverifikasi, Perlu Perbaikan, Disetujui, atau Ditolak. 3) Isi alasan bila Perlu Perbaikan atau Ditolak. 4) Simpan. 5) Sistem mencatat riwayat status dan log admin. 6) Warga diberi tahu lewat notifikasi dan WhatsApp (cadangan email) |
| Alur alternatif | Status final: "tidak dapat diubah lagi". Alasan kosong untuk status yang mewajibkannya: ditolak |
| Pascakondisi | Status baru dan satu baris riwayat berisi id admin |

### UC11. Daftar kegiatan
| | |
|---|---|
| Aktor | Warga terverifikasi |
| Prakondisi | Kegiatan `published` dan belum lewat. Kuota masih ada. Belum terdaftar aktif |
| Alur utama | Sistem membuka transaksi, mengunci baris kegiatan, menghitung pendaftar aktif, lalu menyimpan pendaftaran. Warga menerima notifikasi "Pendaftaran kegiatan berhasil" |
| Alur alternatif | Dibatalkan, sudah lewat, sudah terdaftar, atau kuota penuh: pesan galat aturan bisnis |
| Catatan | Pendaftar yang pernah membatalkan dihidupkan kembali pada baris yang sama |

### UC27. Kelola pengguna
| | |
|---|---|
| Aktor | Super Admin |
| Aturan | Tidak boleh mengubah peran, menonaktifkan, atau menghapus akun sendiri. Harus tersisa minimal satu Super Admin aktif. Data identitas warga tidak diedit dari menu ini |
| Efek samping | Ubah peran, nonaktif, dan reset sandi **mencabut semua sesi** pengguna itu |

## Matriks hak akses

| Kemampuan | Warga belum verif | Warga verif | Admin Konten | Admin Penuh | Super Admin |
|---|:-:|:-:|:-:|:-:|:-:|
| Daftar, login, profil, notifikasi | ✔ | ✔ | | | |
| Baca berita, kegiatan, program | ✔ | ✔ | | | |
| Daftar kegiatan, ajukan bantuan | ✘ | ✔ | | | |
| Kelola kegiatan dan berita | | | ✔ | ✔ | ✔ |
| Dashboard kegiatan dan berita | | | ✔ | ✔ | ✔ |
| Verifikasi warga | | | ✘ | ✔ | ✔ |
| Program bantuan dan pengajuan | | | ✘ | ✔ | ✔ |
| Log aktivitas, antrean pengiriman | | | ✘ | ✔ | ✔ |
| Kelola pengguna, peran, kondisi sistem | | | ✘ | ✘ | ✔ |
