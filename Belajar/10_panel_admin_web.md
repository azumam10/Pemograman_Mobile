# 10. Panel Admin Web (tanpa framework)

**Tujuan:** paham cara membuat panel admin dengan HTML/CSS/JS murni, menu berkelompok, peran, dan keamanan sisi browser.
**Prasyarat:** materi 8.

## 1. Pilihan desain: kenapa tanpa React/Vue/Node?

| Pilihan | Alasan |
|---|---|
| HTML + CSS + JS biasa | tidak perlu Node, tidak ada langkah *build*, tidak ada `node_modules` |
| Ditanam di biner Go | satu file program berisi API **dan** panel; deploy cukup satu container |
| Memanggil GraphQL yang sama | tidak ada API khusus panel |

Harga yang dibayar: kita menulis sendiri hal yang biasanya disediakan framework (membuat elemen, routing, state).
Untuk panel sekecil ini itu masih masuk akal dan **sangat baik untuk belajar** apa yang sebenarnya dilakukan framework.

## 2. Cara panel sampai ke browser

`web/web.go`:
```go
//go:embed admin
var files embed.FS          // seluruh folder web/admin DIMASUKKAN ke dalam biner saat kompilasi

func AdminHandler() http.Handler { ... fileServer.ServeHTTP(w, r) }   // dilayani di /admin/
```
Dan header keamanan yang ketat:
```
Content-Security-Policy: default-src 'none'; script-src 'self'; style-src 'self'; connect-src 'self'; ...
```
Artinya browser **hanya** menjalankan skrip dari server kita sendiri. Skrip yang disuntikkan lewat teks (XSS) tidak akan jalan.
Konsekuensinya kita **dilarang** menulis `<script>` atau `style="..."` inline di HTML. Itu sebabnya ada file `app.js` dan `app.css` terpisah.

File panel:
| File | Isi |
|---|---|
| `index.html` | kerangka kosong + memuat `charts.js` lalu `app.js` |
| `app.css` | tema terang/gelap (variabel CSS), tata letak |
| `charts.js` | pustaka grafik buatan sendiri (materi 11) |
| `app.js` | login, menu, halaman, pemanggilan GraphQL |

## 3. Membuat elemen tanpa `innerHTML`: fungsi `h()`

Aturan keras panel: **jangan pernah** `el.innerHTML = dataDariServer`. Kalau nama warga berisi `<img onerror=...>`, itu menjadi serangan.
Jadi semua teks masuk lewat `textContent` / node teks. Pembungkusnya (`app.js`):

```js
function h(tag, props, ...kids) {
  const el = document.createElement(tag);
  for (const [k, v] of Object.entries(props || {})) {
    if (k.startsWith('on')) el.addEventListener(k.slice(2), v);   // onclick → klik
    else if (k === 'class') el.className = v;
    else el.setAttribute(k, v);
  }
  for (const kid of kids.flat(Infinity)) {
    el.append(kid.nodeType ? kid : document.createTextNode(String(kid)));  // teks = AMAN
  }
  return el;
}
```
Pemakaian terasa seperti menulis HTML bersarang:
```js
h('div', { class: 'card' },
  h('h2', null, 'Pengguna'),
  h('button', { onclick: () => alert('hai') }, 'Klik'))
```
Inilah ide inti React dalam versi 15 baris: **UI = fungsi yang mengembalikan elemen.**

## 4. Memanggil GraphQL: fungsi `gql()`

```js
async function gql(query, variables, files) {
  const headers = {};
  if (store.token) headers.Authorization = 'Bearer ' + store.token;   // bawa token
  ...
  res = await fetch(API, { method: 'POST', headers, body });
  const json = await res.json();
  if (json.errors?.length) {
    const x = json.errors[0].extensions || {};
    if (x.code === 'UNAUTHENTICATED' && store.token) { store.token = null; ME = null; route(); } // sesi habis → login
    throw new GqlError(...)
  }
  return json.data;
}
```
Pemakaian:
```js
const { me } = await gql('{ me { id name email role } }');
```
Token disimpan di `sessionStorage` (hilang saat tab ditutup), tidak di `localStorage`.

## 5. Menu berkelompok dan hak akses: satu daftar data

Daripada menulis HTML menu satu per satu, menu **dihasilkan dari data**:

```js
const PAGES = [
  { id: 'dashboard', label: 'Beranda',           access: 'staff', group: null,                render: pDashboard },
  { id: 'warga',     label: 'Verifikasi Warga',  access: 'full',  group: 'Layanan Warga',     badge: 'pending', render: pResidents },
  { id: 'kegiatan',  label: 'Kegiatan',          access: 'staff', group: 'Konten & Kegiatan', render: pActivities },
  { id: 'pengguna',  label: 'Pengguna & Peran',  access: 'super', group: 'Administrasi',      render: pUsers },
  ...
];
const allowed = (p) => ACCESS[p.access]();   // staff / full / super
```
- **Mengelompokkan menu** = mengubah nilai `group`. Tidak ada HTML yang diedit.
- **Menyembunyikan menu untuk peran tertentu** = fungsi `allowed()` memfilter daftar.
- **Lencana angka** (mis. 10 di Verifikasi Warga) = field `badge` + hitungan dari server.
- **Menambah halaman baru** = tambahkan satu objek + satu fungsi `pXxx()`.

Ingat prinsip materi 6: ini hanya **kenyamanan tampilan**. Server tetap menolak lewat `@superAdmin`.

## 6. Routing dengan hash

URL `#/pengguna` menentukan halaman. Tanpa server khusus, tanpa muat ulang halaman:
```js
async function route() {
  if (!store.token) { app.replaceChildren(loginView()); return; }   // belum login → form login
  ...
  const { id, arg } = parseHash();                                   // "#/pengguna" → id="pengguna"
  const page = PAGES.find((p) => p.id === id && allowed(p)) || PAGES[0];   // tidak boleh? → Beranda
  ...
}
window.addEventListener('hashchange', route);
```

## 7. Tampilan modern: pakai variabel CSS (design token)

Warna tidak ditulis berulang, tapi sebagai **variabel**, lalu tema gelap tinggal menimpa nilainya:
```css
:root            { --bg:#f4f6f5; --surface:#fff;    --c1:#257de0; --c2:#f47230; ... }
:root[data-theme="dark"] { --bg:#0b110e; --surface:#131b17; --c1:#338ced; --c2:#e76624; ... }

.card { background: var(--surface); border: 1px solid var(--line); border-radius: 16px; }
```
Satu atribut `data-theme="dark"` pada `<html>` mengubah seluruh panel. Ini juga dipakai grafik (`stroke: var(--c1)`), sehingga **grafik ikut berganti tema otomatis**.

Resep tampilan "modern": jarak lega (padding besar), sudut membulat (12–16px), bayangan tipis, satu warna aksen, tipografi
bertingkat (judul tebal, keterangan abu), ikon konsisten (SVG inline), dan **status lewat lencana berwarna + teks** (jangan warna saja).

## Tebak dulu
Pegawai Admin Konten membuka `#/pengguna` secara manual di URL. Apa yang terjadi?
<details><summary>Jawaban</summary>
Dua lapis menolak: (1) <code>allowed()</code> gagal sehingga panel menampilkan Beranda; (2) kalau request GraphQL-nya tetap dikirim, server menjawab <code>FORBIDDEN</code> lewat directive <code>@superAdmin</code>.
</details>

## Coba sendiri
Tambahkan halaman "Tentang" di `PAGES` (access `staff`, group `Administrasi`) dengan fungsi `pAbout()` yang menampilkan `h('h1', null, 'DesaKu v1')`. Bangun ulang (`docker compose up -d --build`) dan lihat menunya muncul.

## Cek pemahaman
1. Kenapa tidak memakai `innerHTML`?
2. Apa yang dilakukan `//go:embed admin`?
3. Kenapa menyembunyikan menu belum cukup untuk keamanan?

<details><summary>Jawaban</summary>
1. Data dari server bisa berisi HTML jahat (XSS); node teks selalu diperlakukan sebagai teks.
2. Menyalin isi folder ke dalam biner saat kompilasi, jadi tak perlu file terpisah saat deploy.
3. Request bisa dikirim tanpa menu; server harus menolak.
</details>

**Lanjut ke:** [11_grafik_dan_dashboard.md](11_grafik_dan_dashboard.md)
