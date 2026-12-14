# Dokumentasi Teknis DesaKu (Backend Go + GraphQL)

Folder ini berisi bahan teknis untuk laporan dan presentasi. Diagram memakai **Mermaid**, jadi tampil otomatis di GitHub, VS Code (dengan ekstensi Markdown Preview Mermaid), dan Claude. Semua isi diambil dari kode di folder induk. Jika ada beda, **kode yang benar**.

| Berkas | Isi | Cocok untuk bagian laporan |
|---|---|---|
| [01-erd-dan-kamus-data.md](01-erd-dan-kamus-data.md) | ERD, relasi, batas unik, kamus data tiap tabel | Perancangan basis data |
| [02-use-case.md](02-use-case.md) | Diagram use case, spesifikasi use case, matriks hak akses | Analisis kebutuhan |
| [03-activity-diagram.md](03-activity-diagram.md) | Activity, state, dan sequence diagram alur utama | Perancangan proses |
| [04-class-diagram.md](04-class-diagram.md) | Class diagram model, enum, dan service | Perancangan sistem |
| [05-black-box-testing.md](05-black-box-testing.md) | 65 skenario uji, 57 dicakup tes otomatis | Pengujian |
| [06-implementasi-per-modul.md](06-implementasi-per-modul.md) | Penjelasan 14 modul dengan kode asli | Implementasi |

Dokumen yang melengkapi, di luar folder ini:
- `../../../PROJECT_CONTEXT_DESAKU.md`: ringkasan seluruh proyek untuk AI (fitur, alur bisnis, status jujur, kerangka laporan dan PPT).
- `../README.md`: cara menjalankan backend.
- `../../../Belajar/`: 16 materi belajar dari nol.

## Batasan yang harus ikut disebut di laporan
1. Docker dan MySQL **belum pernah dijalankan**. Semua tes memakai SQLite, jadi penguncian baris kuota belum terbukti di MySQL.
2. Pengiriman email dan WhatsApp **belum diuji dengan penyedia sungguhan**. Push FCM belum diuji.
3. Aplikasi Flutter **belum sepenuhnya tersambung**: kegiatan, bantuan, lupa sandi, dan edit profil masih data contoh.
4. Tampilan panel admin belum diuji manusia, dan tampilan mobile belum diverifikasi.
5. 8 dari 65 skenario di `05-black-box-testing.md` belum diuji.

## Menampilkan diagram sebagai gambar (untuk Word atau PPT)
Tempel kode di blok ` ```mermaid ` ke https://mermaid.live lalu ekspor PNG atau SVG. Perhatikan: itu layanan luar, jadi tempel hanya diagram, bukan data pribadi. Alternatif lokal: `npx @mermaid-js/mermaid-cli -i berkas.md -o hasil.png`.
