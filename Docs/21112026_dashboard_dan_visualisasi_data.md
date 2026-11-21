# Dashboard Admin dan Visualisasi Data

Dokumen ini menjelaskan **bagaimana tampilan panel admin dirancang ulang**: sistem desain yang meniru aplikasi
mobile, statistik di beranda, cara memilih jenis grafik, cara warna dibuktikan aman, dan cara semuanya diuji.
Kode: `Backend/desaku/src/public/css/admin.css`, `public/js/admin.js`, `app/Support/`, dan
`resources/views/admin/`.

## 1. Tujuan

| Permintaan | Wujudnya |
|---|---|
| Modern, bersih, mudah dipakai | Sidebar dengan ikon, judul halaman + aksi, tabel menyatu dengan kartu, pencarian berikon, detail dua kolom |
| Gaya modern, bersih, tidak berat | Terang dan datar: sidebar putih, kartu putih bergaris tipis, banyak ruang kosong, font Inter. Ungu merek hanya sebagai aksen kecil |
| Grafik statistik untuk membantu melihat data | 6 kartu statistik + 5 jenis visualisasi di beranda, dengan filter rentang 7/30/90 hari |

## 2. Sistem desain

> **Riwayat arah desain.** Versi pertama meniru aplikasi mobile secara harfiah: sidebar ungu tua berlatar batik, hero
> berlatar batik dengan gradasi, lingkaran ikon berbingkai emas. Hasilnya terkesan berat dan kuno untuk sebuah panel kerja
> (komentar pengguna: "kurang moderen"). Versi sekarang **hanya mempertahankan identitas inti** (ungu `#4A1D6B` dan
> warna status yang sama dengan aplikasi) dan membuang semua tekstur, gradasi, dan bingkai dekoratif. Prinsipnya: panel admin
> dipakai berjam-jam untuk bekerja, jadi ia harus tenang dan memberi ruang pada data, bukan menjadi poster merek.

### 2.1 Token warna (sama dengan aplikasi mobile)

| Token | Hex | Pemakaian |
|---|---|---|
| `--purple` | `#4A1D6B` | Warna utama: tombol, tautan, garis grafik warga |
| `--purple-hover` | `#3A1556` | Hover tombol |
| `--purple-soft` | `#F3EDF9` | Latar menu aktif, jalur meter |
| `--maroon` | `#6E1423` | Garis grafik pengajuan |
| `--gold` | `#D9A441` | Hampir tidak dipakai (cadangan aksen) |
| `--bg` / `--border` / `--text` | `#F8F5FB` / `#E3D9EC` / `#241A2E` | Latar halaman, garis tepi, teks |
| status | success `#1E8E5A`, danger `#C62B3B`, info `#2F6FB5`, warning `#B27A00`, orange `#D2691E` | Lencana dan warna status pada grafik |

Hanya **tema terang**. Menambah mode gelap berarti memilih ulang dan memvalidasi ulang seluruh langkah warna grafik, jadi tidak
dikerjakan sampai ada kebutuhan. Token tambahan: teks `#1D1829`, redup `#6A6376`, garis `#ECE8F1`, latar halaman `#FAF9FC`.

### 2.2 Struktur layar

```
┌──────────┬───────────────────────────────────────────┐
│ Sidebar  │ Topbar: judul halaman            tanggal  │
│ (putih,  ├───────────────────────────────────────────┤
│ menu     │ Konten: judul + aksi, filter, kartu       │
│ ber-ikon)│                                           │
│ pengguna │                                           │
└──────────┴───────────────────────────────────────────┘
```

- **Sidebar** putih dengan garis tipis, dikelompokkan (Ringkasan, Layanan, Konten, Sistem) dan menyesuaikan peran: admin konten hanya
  melihat Kegiatan dan Berita. Menu aktif ditandai latar ungu lembut. Lencana angka ungu menunjukkan pekerjaan yang menunggu (warga menunggu
  verifikasi, pengajuan perlu diproses). Angkanya disuplai `View::composer` di `AppServiceProvider`.
- **Tanpa scrollbar di menu.** Item menu dipadatkan agar muat di layar ±630px; bila layar lebih pendek, menu tetap bisa digulir
  tetapi scrollbar-nya disembunyikan (`scrollbar-width: none`) karena mengganggu.
- **Layar kecil (< 1000px):** sidebar menjadi laci yang dibuka tombol menu; kartu menumpuk jadi satu kolom.
- **Ikon** digambar sendiri sebagai SVG garis (`components/admin/icon.blade.php`), dipakai `<x-admin.icon name="..."/>`.
  Tanpa pustaka ikon eksternal, jadi tidak ada ketergantungan internet.
- **CSS** satu berkas (`admin.css`, ±26 KB) berisi token, komponen, dan responsif. Tidak ada Tailwind atau build Node.
- **Font Inter** (variabel, subset latin, 48 KB, lisensi OFL) disimpan di `public/fonts/`, bukan dimuat dari internet.
- **Ringan:** total aset statis ±79 KB (CSS + font + JS). Gambar batik (±580 KB) dihapus karena tidak dipakai lagi.
- Tautan CSS/JS diberi `?v=<waktu ubah berkas>` agar browser memuat versi terbaru setelah berkas berubah.

### 2.3 Komponen yang dipakai ulang

| Komponen | Kelas / berkas |
|---|---|
| Kartu | `.card`, `.card.flush` (untuk tabel penuh) |
| Judul halaman + aksi | `.page-head`, `.page-title`, `.page-actions` |
| Bilah cari | `.toolbar` + `.search` |
| Lencana status | `.badge.b-sent`, `.b-approved`, ... (satu titik + teks, bukan warna saja) |
| Kartu statistik | `partials/kpi.blade.php` |
| Detail dua kolom | `.split` + `.stack` |
| Linimasa | `.tl` |

## 3. Beranda: apa saja yang ditampilkan dan kenapa

| Bagian | Isi | Pertanyaan admin yang dijawab |
|---|---|---|
| **Kepala halaman** | Sapaan + dua tautan ringkas: akun menunggu verifikasi, pengajuan perlu diproses | "Apa yang harus saya kerjakan sekarang?" |
| **Filter rentang** | 7 / 30 / 90 hari, satu baris di atas semua kartu | "Bandingkan dengan periode apa?" |
| **6 kartu statistik** | Warga terverifikasi · Pendaftar baru · Pengajuan masuk · Menunggu verifikasi · Perlu diproses · Kegiatan mendatang | "Berapa angkanya sekarang?" |
| **Warga baru per hari** | Grafik garis-area | "Apakah pendaftaran naik atau turun?" |
| **Pengajuan masuk per hari** | Grafik garis-area | "Seramai apa permintaan bantuan?" |
| **Pengajuan per program** | Batang horizontal bertumpuk per status | "Program mana yang paling banyak diminati, dan di tahap apa?" |
| **Status pengajuan** | Batang tersegmen + daftar angka | "Berapa persen yang sudah selesai?" |
| **Status verifikasi warga** | Batang tersegmen + daftar angka | "Seberapa banyak warga yang sudah terverifikasi?" |
| **Isi kuota kegiatan** | Daftar meter | "Kegiatan mana yang hampir penuh?" |
| **Pengajuan menunggu terlama** | Daftar + usia dalam hari | "Mana yang sudah terlalu lama menunggu?" |
| **Menunggu verifikasi** | Daftar + tombol Periksa | "Siapa yang perlu saya periksa?" |

Admin konten melihat versi lebih ringkas: kartu kegiatan/berita, meter kuota, dan berita terbaru.

### Kartu statistik: angka dan deltanya harus menjelaskan hal yang sama

Setiap kartu terdiri dari **label · nilai · (delta bernama atau catatan) · (sparkline)**, tanpa ikon dekoratif. Kartu yang butuh tindakan
ditandai titik amber kecil di samping label (bukan latar atau bingkai berwarna). Aturan penting yang
sempat dilanggar saat pembuatan awal dan diperbaiki:

> Kartu "Warga terverifikasi 72" sempat menampilkan delta "+33". Angka itu ternyata selisih *pendaftar baru*,
> bukan selisih warga terverifikasi, jadi menyesatkan. Sekarang ada dua kartu terpisah: **Warga terverifikasi**
> (total, catatan "dari 87 warga terdaftar") dan **Pendaftar baru** (60 dalam 30 hari, **+33 vs 30 hari lalu**,
> dengan sparkline). Delta selalu dibandingkan dengan periode sebelumnya yang panjangnya sama dan disebut namanya.

Warna delta mengikuti arah × apakah naik itu baik: pendaftar baru naik = hijau; pengajuan masuk tidak diberi
penilaian (abu-abu), karena lebih banyak permintaan bukan otomatis baik atau buruk.

### Filter mencakup semua kartu

Semua kartu dan grafik bertanda "N hari" memakai rentang yang sama, jadi angkanya selalu cocok. Dua pengecualian
dinyatakan terang-terangan di kartunya: **Status verifikasi warga** ("seluruh warga · semua waktu", karena itu
stok, bukan arus) dan **Kegiatan mendatang** (selalu ke depan).

## 4. Memilih jenis grafik

Prosedur dari panduan visualisasi data: **pilih bentuk dulu, warna terakhir.** Pertanyaannya, apa tugas data itu?

| Data | Tugas | Bentuk dipilih | Bukan |
|---|---|---|---|
| Angka utama | Satu nilai sekarang | **Kartu statistik** (+ sparkline) | Grafik satu batang |
| Warga/pengajuan per hari | Tren sepanjang waktu | **Garis + area tipis**, satu seri | Banyak garis berwarna |
| Pengajuan per status | Satu keseluruhan terbagi bagian | **Batang tersegmen tipis + daftar angka** | Donut/pie |
| Pengajuan per program per status | Membandingkan banyak keseluruhan | **Batang horizontal bertumpuk** | Pie per program |
| Terisi dari kuota | Rasio terhadap batasnya masing-masing | **Daftar meter** | Gauge per baris |

Donut dan pie sengaja dihindari: sulit membandingkan nilai yang berdekatan, dan hasil batang tersegmen disertai daftar
angka jauh lebih mudah dibaca.

### Spesifikasi tanda (sama pada semua grafik)

| Tanda | Aturan |
|---|---|
| Garis | 2px, ujung membulat |
| Area | warna seri pada opasitas ±10% (ikut menyiratkan, bukan blok pekat) |
| Penanda titik | jari-jari 4px + cincin 2px warna permukaan |
| Batang | tebal ≤ 24px (di sini 22px), ujung data membulat 4px, **celah 2px warna permukaan** antar segmen (tanpa garis tepi) |
| Gridline | hairline 1px, solid (tidak putus-putus), pucat |
| Label | hanya titik akhir (nilai terakhir); sisanya lewat sumbu, tooltip, dan tabel |
| Teks | memakai warna teks, tidak pernah warna seri |

## 5. Warna grafik dan buktinya

Warna status pengajuan **sama dengan aplikasi mobile** (supaya konsisten), tetapi pada batang bertumpuk warna yang
bersebelahan harus bisa dibedakan, termasuk oleh penderita buta warna. Panduan visualisasi data menyediakan validator
(`validate_palette.py`) yang mengukur selisih warna di ruang OKLab.

### Temuan

Urutan alur kerja yang natural (Dikirim → Diverifikasi → Perlu Perbaikan → Disetujui → Ditolak) **gagal keras**:
jingga `#D2691E` bersebelahan dengan kuning-emas `#B27A00` hanya berbeda ΔE **7,1** (batas minimum untuk penglihatan
normal: **15**), dan untuk penderita deuteranopia hijau-merah ΔE-nya 1,7.

### Penyelesaian

Dari 120 urutan yang mungkin, **20 lolos semua gerbang keras**. Dipilih urutan tetap yang paling bermakna:

```
Disetujui → Perlu Perbaikan → Dikirim → Diverifikasi → Ditolak
 (hasil baik)         (dalam proses)              (hasil buruk)
```

| Pemeriksaan | Hasil |
|---|---|
| Pita kecerahan, chroma, kontras ≥ 3:1 terhadap kartu putih | Lolos |
| Lantai penglihatan normal (≥ 15) | Lolos: terburuk **17,6** |
| Pemisahan buta warna (target ≥ 8, lantai ≥ 6) | **Peringatan**: terburuk **6,4** |

Peringatan pada pita lantai hanya sah bila ada **penanda tambahan**, dan itu disediakan: celah 2px antar segmen,
legenda dengan angka, tooltip, dan padanan tabel. Urutan ini ditulis sebagai `ApplicationStatus::chartOrder()` (dengan
komentar bukti ukurnya) dan warnanya di `ApplicationStatus::color()`, satu sumber untuk lencana dan grafik.

Aturan lain yang dijaga:
- **Warna mengikuti entitas, bukan peringkat.** "Disetujui" selalu hijau walau jumlahnya nol atau tersaring.
- **Status tidak dipakai sebagai warna seri biasa**, dan sebaliknya.
- Garis warga = ungu merek, garis pengajuan = marun merek; masing-masing grafik hanya satu seri, jadi tidak perlu legenda.

## 6. Interaksi dan aksesibilitas

| Fitur | Cara kerja |
|---|---|
| **Tooltip + crosshair** | Pada grafik garis, garis vertikal mengikuti kolom terdekat dan titik tersorot; tooltip menampilkan tanggal dan nilai. Area sentuh adalah kolom penuh, jauh lebih besar dari titiknya |
| **Tooltip batang** | Satu tooltip per baris/bagian yang mendaftar *semua* status sekaligus |
| **Keyboard** | Grafik garis dapat difokus (Tab); panah kiri/kanan, Home, End menggeser titik, isinya sama dengan hover |
| **Tampilan tabel** | Setiap grafik punya "Lihat sebagai tabel" (`<details>`), jadi nilai tidak bergantung pada hover |
| **Pembaca layar** | Grafik punya `role="img"` dengan `aria-label` yang menyebut isinya; meter memakai `role="progressbar"` |
| **Keamanan teks** | Nama program/kegiatan masuk ke tooltip lewat `textContent`, tidak pernah `innerHTML`; di server di-*escape* |
| **Gerak** | `prefers-reduced-motion` mematikan transisi |

### Grafik dibuat di server

`app/Support/Charts.php` menghasilkan **SVG murni**: tidak ada pustaka JavaScript (Chart.js dkk.), jadi tetap jalan
saat internet desa lambat, bisa dicetak, dan tidak ada risiko paket pihak ketiga. JavaScript (`admin.js`, 100 baris)
hanya menambahkan interaksi.

## 7. Cara kerja kode

```mermaid
flowchart LR
    R["GET /admin?range=30"] --> C["DashboardController"]
    C --> S["DashboardStats<br/>query + hitung"]
    S --> D[("MySQL")]
    S --> V["dashboard.blade.php"]
    V --> CH["Charts::area / sparkline<br/>(SVG)"]
    V --> P["partials: kpi, segmented,<br/>stacked, meters, tableview"]
    V --> H["HTML lengkap"]
    H --> J["admin.js<br/>tooltip & keyboard"]
```

- **`DashboardStats`** menghitung semua angka untuk rentang `$days`: deret harian terisi nol, periode sebelumnya
  untuk delta, pembagian status, baris program, meter kuota, dan daftar tindakan. Dipisahkan dari controller agar
  mudah diuji.
- **Rentang yang tidak dikenal** (`?range=5`, `?range=abc`) dipaksa kembali ke 30; hanya 7, 30, 90 yang diterima.
- **Query pengelompokan memakai `DB::table`**, bukan model. Alasannya ada di bagian 8.

## 8. Pelajaran dari pembuatan (bug nyata)

| Masalah | Penyebab | Perbaikan |
|---|---|---|
| Beranda error 500: `Cannot access offset of type ApplicationStatus on array` | Kolom `status` di model di-*cast* ke enum, sehingga `pluck('c','status')` memakai **objek enum** sebagai kunci | Pengelompokan memakai `DB::table(...)` (teks mentah). Ada tes regresi |
| Seluruh halaman admin error `unexpected token "else"` | `@php($u = ...)` satu baris dianggap Blade sebagai **awal** blok `@php ... @endphp` di bawahnya, sehingga `@if($u)` ikut tertelan sebagai kode PHP | Semua `@php(...)` diganti `@php ... @endphp` |
| Kartu statistik menyesatkan | Delta pendaftar baru ditempel pada total warga terverifikasi | Dipecah jadi dua kartu |
| Kartu menggantung sendirian pada lebar tertentu | `auto-fit` membagi 4 + 2 | Kolom eksplisit: 6 (lebar), 3 (menengah), 2 (ponsel) |
| Label kartu terbungkus dua baris sehingga nilai tidak sejajar | Ikon kecil memakan tempat | Ikon dihapus, label `nowrap` |
| Scrollbar tebal di menu samping | `overflow-y: auto` pada layar pendek | Item dipadatkan + scrollbar disembunyikan |
| Teks sumbu grafik terlalu kecil | `viewBox` 640 diperkecil ke ±500 | `viewBox` 520 mendekati lebar tampil |
| Ruang kosong besar di bawah kartu | Tinggi baris grid disamakan | Dua kolom mandiri (`.cols`) |
| Urutan status gagal validator | Jingga dan kuning-emas bersebelahan | Urutan dipilih lewat validator (bagian 5) |

## 9. Cara memeriksa tampilan tanpa menebak

Tampilan diverifikasi dengan **tangkapan layar nyata**, bukan hanya membaca kode: HTML halaman terautentikasi diambil
dengan `curl` (login lewat cookie), diberi `<base href>`, lalu dibuka Chrome *headless* untuk difoto.
Dua jebakan yang sempat terjadi:

- **Hasil lama tidak tertimpa** sehingga gambar lama terbaca sebagai gambar baru. Skrip sekarang menghapus hasil lama
  dan memverifikasi gambar baru terbentuk.
- **Zsh tidak memecah variabel** seperti bash (`set -- $p`), sehingga argumen jadi satu string (jebakan yang sama seperti di
  skrip `curl`, lihat dokumen Catatan error).
- Chrome headless punya **lebar jendela minimum ±500px**; mengujinya di 390px menghasilkan gambar terpotong yang
  tampak seperti tata letak rusak. Uji layar sempit di 500px.
- Login admin dibatasi **10x/menit**; mengambil banyak tangkapan layar berturut-turut bisa terkena batas itu.

## 10. Data contoh agar grafik bermakna

Seeder dulu membuat semua warga "mendaftar hari ini", sehingga grafik tren datar. Sekarang `seedHistory()` menambah:

| Data | Jumlah |
|---|---|
| Warga pengisi dengan tanggal daftar tersebar 60 hari terakhir (lebih ramai belakangan) | 70 |
| Warga tambahan: 9 menunggu verifikasi, 5 ditolak | 14 |
| Pengajuan bantuan dengan semua status, tersebar 45 hari (riwayat lengkap) | 26 |

`mt_srand(2026)` membuat hasilnya **sama setiap kali di-seed**. Akun demo untuk Flutter tidak terpengaruh.
Total sesudah `migrate:fresh --seed`: 89 pengguna (87 warga), 27 pengajuan, 65 baris riwayat status.

## 11. Menambah grafik baru: resep

1. **Tentukan tugas datanya** (tabel bagian 4). Bila hanya satu angka, jadikan kartu statistik.
2. Tambahkan perhitungannya di `DashboardStats` (zero-fill untuk deret waktu; gunakan `DB::table` untuk `GROUP BY` kolom ber-cast).
3. Pilih warna: status → pakai `color()` dari enum; satu seri → warna merek. Seri kategorikal baru **wajib** divalidasi
   (`python3 validate_palette.py "#hex,#hex" --mode light --surface "#ffffff"`).
4. Render dengan komponen yang ada (`Charts::area`, partial `segmented`/`stacked`/`meters`); sertakan **padanan tabel**.
5. Tulis tes di `tests/Feature/DashboardTest.php` (angka benar, urutan/warna, escape).
6. Ambil tangkapan layar dan lihat; periksa juga lebar 500px.

## Latihan

1. Buka beranda dengan `?range=7`, `30`, `90`. Mana kartu yang berubah dan mana yang tidak? Kenapa?
2. Arahkan kursor ke grafik warga baru, lalu fokuskan dengan Tab dan geser dengan panah kiri/kanan. Samakah isi tooltipnya?
3. Klik "Lihat sebagai tabel" pada grafik pengajuan per program. Cocokkah angkanya dengan batang?
4. Setujui satu akun di Warga. Kartu apa yang berubah di beranda, dan lencana mana di sidebar?
5. Di `ApplicationStatus::chartOrder()`, tukar urutan dua status lalu jalankan validator pada urutan baru. Lolos atau gagal?
6. Ganti nama sebuah program menjadi `<b>Uji</b>` dan lihat berandanya. Apa yang tampil, dan kenapa aman?

## Cek pemahaman

1. Kenapa donut tidak dipakai untuk status pengajuan, dan apa gantinya?
2. Kenapa urutan status pada grafik tetap, bukan mengikuti jumlah terbesar?
3. Apa arti "peringatan pita lantai" pada validator, dan penanda tambahan apa yang membuatnya sah?
4. Kenapa kartu "Warga terverifikasi" tidak boleh menampilkan delta pendaftar baru?
5. Kenapa grafik dibuat sebagai SVG di server, bukan memakai Chart.js?
6. Kenapa `GROUP BY status` memakai `DB::table`, bukan model?
