# 01. Pondasi: Klien, Server, HTTP, JSON, API

**Tujuan:** setelah materi ini kamu bisa menjelaskan apa yang terjadi saat tombol di aplikasi ditekan.
**Prasyarat:** tidak ada.

## 1. Analogi restoran

| Restoran | Aplikasi |
|---|---|
| Pelanggan | **Klien** (aplikasi Flutter di HP, atau panel admin di browser) |
| Pelayan | **API** (aturan cara memesan) |
| Dapur | **Server/backend** (Go) |
| Gudang bahan | **Database** (MySQL) |
| Menu | **Dokumentasi API** (apa yang boleh dipesan) |

Pelanggan tidak masuk dapur. Aplikasi HP **tidak boleh** mengakses database langsung: semua lewat server yang memeriksa aturan.
Kenapa? Kalau database dibuka ke HP, siapa pun bisa membongkar aplikasi, menemukan sandinya, dan membaca NIK semua warga.

## 2. HTTP: bahasa percakapan klien dan server

Satu percakapan = **request** (permintaan) lalu **response** (jawaban).

```
REQUEST                                          RESPONSE
POST /api/v1/auth/login                          200 OK
Content-Type: application/json                   Content-Type: application/json
                                                 
{"phone":"+62812...","password":"rahasia"}       {"token":"abc...","user":{"name":"Budi"}}
```

Empat hal yang perlu kamu hafal:

1. **Method**: apa tujuannya.
   - `GET` ambil data, `POST` buat baru, `PATCH` ubah sebagian, `DELETE` hapus.
2. **Path**: alamat sumber daya, misalnya `/api/v1/activities/5`.
3. **Header**: info tambahan, misalnya `Authorization: Bearer <token>` (bukti sudah login).
4. **Status code**: hasilnya.

| Kode | Arti | Contoh di DesaKu |
|---|---|---|
| 200 | berhasil | ambil daftar berita |
| 201 | berhasil dibuat | daftar kegiatan sukses |
| 401 | belum login / token salah | token kedaluwarsa |
| 403 | login, tapi tidak boleh | warga belum terverifikasi mendaftar kegiatan |
| 404 | tidak ada | kegiatan id 999 |
| 422 | data tidak valid | NIK kurang 16 digit |
| 429 | terlalu sering | coba login 20 kali dalam semenit |
| 500 | server rusak | bug di server |

## 3. JSON: format data

```json
{ "id": 5, "title": "Senam Lansia Sehat", "quota": 50, "registered": 18 }
```
Teks berpasangan `kunci: nilai`. Bisa berisi angka, teks, `true/false`, `null`, daftar `[...]`, dan objek `{...}`.
Di Dart, JSON menjadi `Map<String, dynamic>`; di Go menjadi `struct` atau `map`.

## 4. Apa itu API?

**API** (Application Programming Interface) = daftar "pintu" resmi di server beserta aturannya.
Di DesaKu ada **dua jenis pintu** untuk sistem yang sama:

- **REST** (`/api/v1/...`): satu alamat per sumber daya. Dipakai Flutter.
- **GraphQL** (`/graphql`): satu alamat, klien menulis sendiri data apa yang dia mau. Dipakai panel admin.

Kenapa dua? Flutter sudah ditulis untuk bentuk JSON REST, jadi **tidak boleh diubah**. GraphQL ditambahkan untuk panel
dan masa depan. Keduanya memanggil **kode bisnis yang sama** (materi 5), jadi aturannya tidak bisa berbeda.

## 5. Stateless: server tidak mengingat kamu

Setiap request berdiri sendiri. Server tahu siapa kamu karena **tiap request membawa token**. Token dibuat saat login
(materi 6). Ini seperti gelang tiket konser: petugas tidak ingat wajahmu, hanya mengecek gelangnya.

## Tebak dulu
Aplikasi mengirim `GET /api/v1/applications/7` dengan token milik Budi, tapi pengajuan 7 milik Citra. Kode apa yang pantas dikembalikan?
<details><summary>Jawaban</summary>
<b>404</b>, bukan 403. Dengan 404 server tidak membocorkan bahwa pengajuan 7 itu ada. Ini keputusan keamanan yang dipakai di DesaKu.
</details>

## Coba sendiri
Jalankan backend lalu ketik di terminal:
```bash
curl -i http://localhost:8000/healthz
curl -i http://localhost:8000/api/v1/news          # tanpa token, lihat kodenya
```
Apa kode statusnya untuk yang kedua, dan kenapa?

## Cek pemahaman
1. Kenapa HP tidak boleh terhubung langsung ke database?
2. Beda `PATCH` dan `POST`?
3. Apa arti "stateless"?

<details><summary>Jawaban</summary>
1. Kunci database akan ikut di aplikasi dan bisa dibongkar; aturan bisnis juga bisa dilewati.
2. POST membuat sumber daya baru; PATCH mengubah sebagian sumber daya yang sudah ada.
3. Server tidak menyimpan ingatan tentang klien antar-request; identitas dibawa tiap request lewat token.
</details>

**Lanjut ke:** [02_gambaran_dan_arsitektur.md](02_gambaran_dan_arsitektur.md)
