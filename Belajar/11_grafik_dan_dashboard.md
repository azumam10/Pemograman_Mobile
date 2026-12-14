# 11. Grafik dan Dashboard: Membuat dari Nol

**Tujuan:** paham cara membuat grafik garis dan donat dengan SVG murni, memilih jenis grafik yang tepat, dan membuatnya mudah diakses.
**Prasyarat:** materi 10.

Semua kode ada di `web/admin/charts.js` (objek `Charts`) dan dipakai di `pDashboard` pada `web/admin/app.js`.

## 1. Kenapa buat sendiri, bukan pakai Chart.js?

- Tanpa dependensi, tanpa Node, ukuran kecil, mengikuti CSP ketat.
- Warna ikut variabel tema, jadi mode gelap gratis.
- **Belajar:** grafik itu hanya geometri sederhana. Setelah paham, pustaka mana pun tidak lagi misterius.

(Untuk proyek besar dengan banyak jenis grafik, memakai pustaka matang tetap pilihan yang wajar.)

## 2. Pilih bentuk berdasarkan **pertanyaan**, bukan selera

| Pertanyaan | Bentuk | Contoh di Beranda |
|---|---|---|
| Bagaimana **tren** dari waktu ke waktu? | garis/area | warga baru per hari, pengajuan masuk |
| Berapa **porsi** dari keseluruhan? | donat | status pengajuan, verifikasi warga |
| **Perbandingan** antarkategori + komposisinya? | batang bertumpuk | pengajuan per program, dipecah per status |
| Seberapa **terisi** terhadap target? | meter | keterisian kuota kegiatan |
| Satu **angka utama** + arah perubahan? | kartu KPI + sparkline | Warga terverifikasi **72** ▲ +63 |

Aturan yang dipegang: **satu garis per grafik** (dua ukuran berbeda = dua grafik, bukan sumbu ganda), **satu entitas = satu warna**
di semua grafik (warga selalu biru, pengajuan selalu oranye), status memakai warna status (hijau=disetujui, merah=ditolak).

## 3. Konsep dasar: SVG dan skala

SVG = gambar dari kode. Titik (0,0) ada di **kiri atas**, sumbu Y **menurun**.

```html
<svg width="300" height="100">
  <line x1="0" y1="90" x2="300" y2="90" stroke="#ccc"/>           <!-- garis grid -->
  <path d="M0,90 L100,30 L200,60 L300,10" stroke="blue" fill="none"/>   <!-- garis data -->
  <circle cx="300" cy="10" r="5" fill="blue"/>                    <!-- titik terakhir -->
</svg>
```
Inti pembuatan grafik adalah **fungsi skala**: mengubah nilai data menjadi posisi piksel.

```js
const x = (i) => m.l + (i * iw) / (pts.length - 1);      // titik ke-i → posisi horizontal
const y = (v) => m.t + ih - (v / top) * ih;              // nilai → posisi vertikal (dibalik, karena Y menurun)
```
`m` = margin (ruang untuk angka sumbu), `iw`/`ih` = lebar/tinggi area gambar, `top` = nilai tertinggi sumbu.

## 4. Grafik garis, langkah demi langkah (`Charts.line`)

**Langkah 1, tentukan skala sumbu Y yang "enak dibaca".** Nilai maksimum 7 sebaiknya sumbu sampai 8, bukan 7,3:
```js
const max = Math.max(...pts.map((p) => p.value), 1);
const step = Math.max(1, niceStep(max / 4));      // loncatan sumbu: 1, 2, 5, 10, 20, 50...
const top = Math.ceil(max / step) * step;
```
**Langkah 2, gambar garis grid dan angka sumbu:**
```js
for (let v = 0; v <= top; v += step) {
  svg.append(S('line', { class: 'gl', x1: m.l, x2: W - m.r, y1: y(v), y2: y(v) }),
             S('text', { class: 'ax', x: m.l - 8, y: y(v) + 4, 'text-anchor': 'end' }, num(v)));
}
```
**Langkah 3, buat jalur garis dari titik-titik.** `M` = pindah ke, `L` = garis ke:
```js
const d = pts.map((p, i) => `${i ? 'L' : 'M'}${x(i)},${y(p.value)}`).join('');
// area di bawah garis: tutup jalur ke dasar (Z), diisi warna sangat pucat
svg.append(S('path', { d: `${d}L${x(last)},${y(0)}L${x(0)},${y(0)}Z`, fill: color, opacity: .1 }),
           S('path', { d, fill: 'none', stroke: color, 'stroke-width': 2 }));
```
**Langkah 4, label titik terakhir** (angka utama, bukan angka di setiap titik; terlalu ramai).

**Langkah 5, interaksi.** Saat mouse bergerak, cari titik terdekat lalu tampilkan garis bantu + tooltip:
```js
hit.addEventListener('pointermove', (e) => {
  const r = svg.getBoundingClientRect();
  const i = Math.round(((e.clientX - r.left - m.l) / iw) * (pts.length - 1));   // posisi mouse → indeks data
  at(Math.min(pts.length - 1, Math.max(0, i)), e.clientX, e.clientY);
});
```
`hit` adalah persegi transparan yang menutupi area grafik; area sentuhnya lebih besar dari titik, jadi mudah dikenai.
Pada keyboard, panah kiri/kanan memindahkan titik (aksesibilitas).

**Langkah 6, responsif.** Grafik digambar ulang saat lebar kontainer berubah:
```js
function responsive(box, draw) {
  new ResizeObserver(() => requestAnimationFrame(() => draw(Math.floor(box.clientWidth)))).observe(box);
}
```

## 5. Donat: trik `stroke-dasharray`

Donat adalah **lingkaran** dengan garis tebal, dipotong-potong. Keliling lingkaran `C = 2πr`. Tiap bagian = porsi × keliling:

```js
const len = (p.value / total) * C;                       // panjang busur bagian ini
S('circle', { r, fill: 'none', stroke: p.color, 'stroke-width': th,
  'stroke-dasharray': `${len - gap} ${C}`,               // gambar sepanjang len (dikurangi celah 2,5px), sisanya kosong
  'stroke-dashoffset': -acc,                             // geser mulai dari akhir bagian sebelumnya
  transform: `rotate(-90 ${size/2} ${size/2})` })        // mulai dari jam 12, bukan jam 3
acc += len;
```
Angka total ditulis di tengah lewat `<text>`. Legenda di sebelahnya menampilkan **angka dan persen**, jadi identitas tidak bergantung pada warna saja.

## 6. Kartu grafik + tombol "Tabel"

Setiap grafik dibungkus `Charts.card(judul, subjudul, grafik, tabel)`. Tombol **Tabel** menukar grafik dengan tabel angka yang sama:
```js
Charts.card('Warga baru mendaftar', 'Per hari, 30 hari terakhir',
  Charts.line({ points: d.newResidentsSeries, color: 'var(--c1)', unit: 'warga', label: 'Warga baru' }),
  { cols: ['Tanggal', 'Warga baru'], rows: rows(d.newResidentsSeries) })
```
Kenapa? **Aksesibilitas**: pembaca layar dan orang yang ingin angka pasti tidak bergantung pada visual. Grafik juga diberi `role="img"` dan `aria-label` ringkasan.

## 7. Data dari mana? (alur penuh)

```
 pDashboard()  ──gql──►  adminDashboard(range: 30)  ──resolver──►  DashboardService  ──SQL──►  MySQL
                                                                       │
 { kpi{...}, newResidentsSeries:[{label,value}], appsSeries, statusParts, activities{...} }
                                                                       ▼
 Charts.line(...)  Charts.donut(...)  Charts.stacked(...)  Charts.meters(...)
```
Server yang **menghitung** (`app/services/dashboard.go`); panel hanya **menggambar**. Deret harian dibuat lengkap (hari tanpa data diisi 0),
supaya grafik tidak melompat. Pilihan 7/30/90 hari hanya mengirim argumen `range` yang berbeda.

## 8. Daftar periksa grafik yang baik
- [ ] bentuk sesuai pertanyaan (tren → garis, porsi → donat)
- [ ] satu sumbu, tidak ada sumbu ganda
- [ ] warna konsisten per entitas, tema gelap tetap terbaca
- [ ] ada legenda bila ≥ 2 seri, label langsung seperlunya (bukan angka di tiap titik)
- [ ] tooltip saat hover **dan** fokus keyboard
- [ ] ada tampilan tabel
- [ ] ada keadaan kosong ("Belum ada data"), bukan grafik rusak

## Tebak dulu
Data: Selasa 3, Rabu 0, Kamis 5. Kenapa Rabu **tidak boleh dilewatkan** pada deret?
<details><summary>Jawaban</summary>
Kalau dilewati, garis menghubungkan Selasa langsung ke Kamis dan menyembunyikan hari kosong, jarak antar-tanggal pun menyesatkan. Server mengisi 0 untuk hari kosong.
</details>

## Coba sendiri
1. Ubah ketebalan garis dari `2` menjadi `4` di `Charts.line`, bangun ulang, lihat bedanya. Lalu kembalikan.
2. Pada donat, ubah `th` (ketebalan) dari `22` menjadi `10`. Apa yang berubah pada tampilan?
3. **Tantangan:** buat `Charts.bar` sederhana: satu `<rect>` per data, `height = (value/top)*ih`, `y = ih - height`.

## Cek pemahaman
1. Kenapa fungsi `y()` mengurangkan dari `ih`?
2. Apa guna `stroke-dashoffset` pada donat?
3. Kenapa grafik punya tombol Tabel?

<details><summary>Jawaban</summary>
1. Sumbu Y SVG menurun; nilai besar harus berada di atas.
2. Menggeser awal tiap busur ke akhir busur sebelumnya.
3. Aksesibilitas dan akses angka pasti.
</details>

**Lanjut ke:** [12_flutter_klien.md](12_flutter_klien.md)
