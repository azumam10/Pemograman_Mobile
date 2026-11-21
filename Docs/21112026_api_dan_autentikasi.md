# API dan Autentikasi

API adalah "bahasa" yang dipakai aplikasi Flutter untuk berbicara dengan backend. Dokumen ini
menjelaskan **aturan bahasa itu, cara login bekerja, dan cara mencobanya sendiri dengan `curl`.**
Daftar lengkap endpoint ada di `Backend/desaku/API.md`; di sini fokusnya pemahaman.

## 1. Dasar-dasar: HTTP dan REST

Setiap permintaan HTTP punya **metode** (apa yang ingin dilakukan), **alamat** (terhadap apa), dan
kadang **isi** (data). API kita bergaya **REST**: alamat berupa "benda" (`activities`), metode berupa "kata kerja".

| Metode | Arti | Contoh di DesaKu |
|---|---|---|
| `GET` | Mengambil data | `GET /api/v1/activities` |
| `POST` | Membuat / melakukan aksi | `POST /api/v1/activities/3/register` |
| `PATCH` | Mengubah sebagian | `PATCH /api/v1/me` (ubah nomor HP) |
| `DELETE` | Menghapus | `DELETE /api/v1/activities/3/register` (batal ikut) |

**Kode status** adalah jawaban singkat "berhasil atau tidak":

| Kode | Arti | Kapan muncul di DesaKu |
|---|---|---|
| `200` OK | Berhasil | Mengambil data, membatalkan |
| `201` Created | Berhasil membuat sesuatu | Registrasi, daftar kegiatan, kirim pengajuan |
| `401` Unauthorized | Belum/salah login | Token tidak ada atau sudah dicabut (logout); kata sandi salah |
| `403` Forbidden | Sudah login tetapi tidak boleh | Akun belum diverifikasi |
| `404` Not Found | Tidak ada / bukan milikmu | Membuka pengajuan warga lain |
| `422` Unprocessable | Data/aturan bisnis tidak terpenuhi | NIK dobel, kuota penuh, pengajuan ganda |
| `429` Too Many Requests | Terlalu sering mencoba | Salah kata sandi lebih dari 5x semenit |

Format data yang dipertukarkan adalah **JSON**. Klien wajib mengirim header `Accept: application/json`
agar Laravel menjawab dengan JSON (bukan halaman HTML) saat terjadi error.

## 2. Alamat dan versi

```
http://localhost:8000/api/v1/...        ← dari laptop
http://10.0.2.2:8000/api/v1/...         ← dari emulator Android
http://<IP-laptop>:8000/api/v1/...      ← dari HP asli (APP_BIND=0.0.0.0)
```

- `/api` otomatis ditambahkan Laravel untuk file `routes/api.php`.
- `/v1` ditambahkan oleh kita: **versi API**. Suatu hari bentuk jawaban mungkin harus berubah. Aplikasi
  Flutter yang sudah terpasang di HP warga tidak bisa dipaksa update seketika. Dengan `/v2` terpisah,
  aplikasi lama tetap jalan memakai `/v1`.
- `10.0.2.2` adalah alamat khusus emulator Android yang berarti "komputer tempat emulator berjalan".
  `localhost` di emulator berarti emulator itu sendiri, jadi tidak akan menemukan backend.

## 3. Autentikasi: bagaimana backend tahu "ini siapa"

### 3.1 Dua cara login di proyek ini

| | Aplikasi Flutter | Panel admin |
|---|---|---|
| Mekanisme | **Token** (Sanctum) | **Sesi + cookie** |
| Kenapa | Aplikasi mobile tidak punya cookie browser; token lebih natural | Browser memang menangani cookie otomatis |
| Disimpan di | Perangkat (Flutter) | Cookie browser; isi sesi di Redis |

### 3.2 Alur token

```mermaid
sequenceDiagram
    participant F as Flutter
    participant B as Backend
    participant DB as MySQL
    F->>B: POST /auth/login {identifier, password}
    B->>DB: cari warga (NIK→nik_hash, atau HP)
    B->>B: Hash::check(password, hash tersimpan)
    B->>DB: simpan token (DI-HASH) di personal_access_tokens
    B-->>F: 200 {"token": "7|AbCd...", "user": {...}}
    Note over F: simpan token di perangkat
    F->>B: GET /me  (Header: Authorization: Bearer 7|AbCd...)
    B->>DB: cari token berdasar hash → ketemu → user
    B-->>F: 200 {data: {...}}
    F->>B: POST /auth/logout (Bearer ...)
    B->>DB: hapus token itu
    B-->>F: 200
    F->>B: GET /me (token yang sama)
    B-->>F: 401 (token sudah tidak ada)
```

Detail penting:

- **Token = kunci pintu.** Siapa pun yang memegangnya dianggap pemilik akun. Karena itu token hanya
  boleh lewat HTTPS di produksi, dan disimpan aman di perangkat.
- Token berbentuk `id|teksAcak`. **Di database hanya hash-nya yang disimpan**, jadi kalau database bocor,
  token asli tidak ikut bocor. Teks polos hanya terlihat sekali, saat login.
- `Authorization: Bearer <token>` adalah cara standar membawa token di setiap permintaan.
- **Logout menghapus token** dari database, sehingga langsung tidak berlaku (berbeda dari JWT yang
  tetap sah sampai kedaluwarsa; ini salah satu alasan memilih Sanctum).
- ⚠️ **Keterbatasan yang diketahui: token belum punya masa berlaku.** Pengaturan `expiration` di
  `config/sanctum.php` bernilai `null`, jadi token baru berhenti berlaku saat logout atau saat kata sandi
  diganti. Untuk produksi sebaiknya diberi batas (misalnya 30 hari = `60 * 24 * 30` menit). Konsekuensinya
  warga harus login ulang setelah itu, jadi ini keputusan yang perlu dipertimbangkan bersama UX.
- **Ganti kata sandi (`reset-password`) mencabut semua token** milik akun itu: perangkat lain dipaksa login ulang.

### 3.3 Login dengan NIK atau nomor HP

```php
$id = preg_replace('/\D/', '', $data['identifier']);        // buang selain angka
$user = strlen($id) === 16
    ? User::findByNik($id)                                  // 16 digit → NIK
    : User::where('phone', User::normalizePhone($id))->first();
```

Aturannya: 16 digit dianggap NIK, selain itu dianggap nomor HP. `0812…`, `+62812…`, `62812…` semuanya
dinormalisasi menjadi `812…` sebelum dicari.

Pengaman login:
- Pesan error sengaja **sama** untuk "akun tidak ada" dan "kata sandi salah" (`NIK / nomor HP atau kata
  sandi salah.`), agar penyerang tidak bisa memeriksa NIK mana yang terdaftar.
- Hanya akun **warga** yang bisa login lewat API. Admin ditolak (401) walau kata sandinya benar.
- Pembatas laju: maksimal **5 percobaan per menit** untuk kombinasi IP + NIK/HP yang sama (`RateLimiter::for('login')`
  di `AppServiceProvider`). Percobaan ke-6 mendapat `429`.

### 3.4 Registrasi dan verifikasi

Registrasi menghasilkan akun berstatus `pending` **dan langsung memberi token**. Warga bisa masuk ke
aplikasi, tetapi semua fitur layanan ditolak `403` sampai admin menyetujui (middleware `verified.resident`).
Layar "menunggu verifikasi" di Flutter memeriksa `verification_status` dari `GET /me`.

### 3.5 Lupa kata sandi dengan OTP

```mermaid
sequenceDiagram
    participant W as Warga
    participant B as Backend
    W->>B: POST /auth/forgot-password {phone}
    B->>B: buat kode 6 digit, simpan HASH-nya (berlaku 5 menit)
    B-->>W: "Jika nomor terdaftar, kode OTP telah dikirim" (selalu sama)
    Note over B: kode ditulis di storage/logs/laravel.log<br/>(belum ada gateway SMS)
    W->>B: POST /auth/reset-password {phone, code, password}
    B->>B: cek kode (maks 5 salah, sekali pakai)
    B-->>W: "Kata sandi berhasil diubah" (semua token dicabut)
```

- Jawaban `forgot-password` **selalu sama** baik nomor terdaftar atau tidak, supaya orang tidak bisa
  menebak nomor siapa saja yang jadi warga.
- Karena SMS belum tersedia, kode dicatat di log. Selama `APP_DEBUG=true` kode juga muncul di bidang
  `debug_code` agar mudah diuji. **Di produksi `APP_DEBUG` harus `false`.**

## 4. Dua jenis error: validasi dan aturan bisnis

```json
// 422 validasi: ada banyak isian yang salah, dikelompokkan per kolom
{
  "message": "NIK sudah terdaftar pada akun lain. ...",
  "errors": { "nik": ["NIK sudah terdaftar pada akun lain. ..."] }
}

// 422/403/401 aturan bisnis: satu pesan siap tampil
{ "message": "Kuota kegiatan sudah penuh." }
```

Untuk Flutter: **selalu tampilkan `message`**. Bila ada `errors`, tampilkan juga di bawah kolom yang
bersangkutan. Pesannya sudah berbahasa Indonesia dan ramah warga, jadi tidak perlu diterjemahkan.

## 5. Bentuk jawaban: pembungkus `data`

Semua jawaban tunggal dan daftar dibungkus `data`:

```json
{ "data": { "id": 3, "name": "Azkiya Zahrul Umam", ... } }       // satu objek
{ "data": [ { "id": 1, ... }, { "id": 2, ... } ] }                // daftar
{ "data": [...], "links": {...}, "meta": {...} }                  // daftar berhalaman (berita)
```

> **Pelajaran dari bug nyata.** Laravel *tidak* membungkus respons jika di dalamnya sudah ada kunci
> bernama `data`. Awalnya pengajuan bantuan punya kunci `data` untuk jawaban formulir, sehingga detail
> pengajuan datang tanpa pembungkus sementara yang lain berbungkus. Diperbaiki dengan mengganti nama
> kunci itu menjadi `answers`. Konsistensi bentuk JSON penting karena Flutter menulis satu cara membacanya.

Dua pengecualian yang sengaja: respons aksi (`register`, `login`, `resubmit`) berbentuk
`{"message": "...", "activity"/"application"/"user": {...}}`, jadi UI bisa langsung menampilkan pesan
sekaligus memperbarui datanya tanpa permintaan kedua.

## 6. Mengunggah dokumen pengajuan (multipart)

Berkas tidak bisa dikirim sebagai JSON biasa. Dipakai `multipart/form-data`: seperti form HTML dengan file.

```
POST /api/v1/aid-programs/2/applications
data[pekerjaan]   = Buruh tani
data[penghasilan] = 1200000
data[tanggungan]  = 4
data[alasan]      = Penghasilan menurun
documents[0]      = (berkas ktp.png)
documents[1]      = (berkas kk.png)
documents[2]      = (berkas rumah.png)
```

Aturan yang dipakai:

- **`data[<key>]`**: `<key>` diambil dari `form_fields[].key` milik program. Server memvalidasi sesuai `kind`.
- **`documents[N]`**: nomor `N` mengikuti urutan `required_documents` milik program. `documents[0]`
  untuk dokumen pertama dalam daftar, dst. Memakai nomor (bukan nama dokumen) karena nama seperti
  `"Buku KIA / Surat Keterangan Bidan"` mengandung spasi dan garis miring yang merepotkan sebagai nama kolom.
- Tipe berkas: **jpg, jpeg, png, pdf**, maksimal **10 MB** per berkas (juga dibatasi Nginx 12 MB dan PHP).
- Berkas disimpan di `storage/app/private/documents/{id_pengajuan}/` dengan **nama acak** buatan
  Laravel, bukan nama asli (nama asli hanya dicatat di database untuk ditampilkan).
- **Tidak ada URL publik.** Mengunduh lewat `GET /applications/{id}/documents/{docId}` dengan header
  Bearer, dan hanya pemilik (atau admin lewat panel) yang diizinkan. Akibat untuk Flutter: menampilkan
  gambar dokumen tidak bisa lewat `Image.network(url)` polos; harus membawa header `Authorization`.

**Memperbaiki pengajuan** (`POST /applications/{id}/resubmit`): `data[...]` wajib lengkap, tetapi
`documents[N]` boleh sebagian. Dokumen yang tidak dikirim ulang tetap memakai berkas lama; yang
dikirim menggantikan berkas dengan label yang sama.

## 7. Cobalah sendiri dengan `curl`

> Tip shell: contoh ini ditulis agar jalan di **bash dan zsh**. Setiap perintah memuat header-nya
> sendiri (tidak memakai variabel header), karena zsh memperlakukan variabel yang berisi spasi
> berbeda dari bash (lihat dokumen Catatan error).

```bash
URL=http://localhost:8000/api/v1

# 1. Login → ambil token
TOKEN=$(curl -s -H "Accept: application/json" \
  -d identifier=3603010101900001 -d password=demo1234 \
  $URL/auth/login | python3 -c "import sys,json; print(json.load(sys.stdin)['token'])")
echo $TOKEN

# 2. Profil saya
curl -s -H "Accept: application/json" -H "Authorization: Bearer $TOKEN" $URL/me

# 3. Daftar kegiatan
curl -s -H "Accept: application/json" -H "Authorization: Bearer $TOKEN" $URL/activities

# 4. Daftar ke kegiatan 1, lalu coba sekali lagi (harus ditolak)
curl -s -H "Accept: application/json" -H "Authorization: Bearer $TOKEN" -X POST $URL/activities/1/register
curl -s -H "Accept: application/json" -H "Authorization: Bearer $TOKEN" -X POST $URL/activities/1/register

# 5. Kegiatan penuh (id 3)
curl -s -H "Accept: application/json" -H "Authorization: Bearer $TOKEN" -X POST $URL/activities/3/register

# 6. Ajukan bantuan ibu hamil (program 1) beserta 3 dokumen
curl -s -H "Accept: application/json" -H "Authorization: Bearer $TOKEN" \
  -F "data[kondisi]=Hamil" -F "data[usia]=20 minggu" -F "data[anak]=2" -F "data[faskes]=Posyandu Melati II" \
  -F "documents[0]=@/path/ke/ktp.png" -F "documents[1]=@/path/ke/kk.png" -F "documents[2]=@/path/ke/kia.png" \
  $URL/aid-programs/1/applications

# 7. Lihat pengajuan saya
curl -s -H "Accept: application/json" -H "Authorization: Bearer $TOKEN" $URL/me/applications

# 8. Tanpa token → 401
curl -s -i -H "Accept: application/json" $URL/me | head -1
```

Alat lain yang lebih nyaman untuk mencoba: **Postman**, **Insomnia**, atau ekstensi **REST Client** di VS Code.
Intinya sama: pilih metode, isi alamat, tambah header `Authorization`, lalu lihat jawaban.

## 8. Sisi Flutter

Klien sungguhan sudah ada di `Frontend/desaku/lib/core/api_client.dart` (dijelaskan di dokumen Frontend bagian 7). Cuplikan di bawah
adalah versi yang disederhanakan untuk dipelajari; versi proyek menambahkan token, batas waktu, dan penanganan galat.

```dart
import 'dart:convert';
import 'package:http/http.dart' as http;

const baseUrl = 'http://10.0.2.2:8000/api/v1';       // emulator Android

Future<String> login(String identifier, String password) async {
  final res = await http.post(
    Uri.parse('$baseUrl/auth/login'),
    headers: {'Accept': 'application/json'},
    body: {'identifier': identifier, 'password': password},
  );
  final json = jsonDecode(res.body);
  if (res.statusCode != 200) throw Exception(json['message']);   // tampilkan ke pengguna
  return json['token'];                                          // simpan aman di perangkat
}

Future<List<dynamic>> fetchActivities(String token) async {
  final res = await http.get(
    Uri.parse('$baseUrl/activities'),
    headers: {'Accept': 'application/json', 'Authorization': 'Bearer $token'},
  );
  return jsonDecode(res.body)['data'];
}

// Kirim pengajuan + dokumen (file_picker sudah ada di pubspec)
Future<void> submitApplication(String token, int programId,
    Map<String, String> answers, List<String> filePaths) async {
  final req = http.MultipartRequest('POST', Uri.parse('$baseUrl/aid-programs/$programId/applications'))
    ..headers.addAll({'Accept': 'application/json', 'Authorization': 'Bearer $token'});
  answers.forEach((key, value) => req.fields['data[$key]'] = value);
  for (var i = 0; i < filePaths.length; i++) {
    req.files.add(await http.MultipartFile.fromPath('documents[$i]', filePaths[i]));
  }
  final res = await http.Response.fromStream(await req.send());
  if (res.statusCode != 201) throw Exception(jsonDecode(res.body)['message']);
}
```

Catatan: gambar berita (`image_url`) disajikan Nginx dari `/storage/` dengan header CORS, jadi bisa dimuat Flutter web. Android memblokir HTTP polos secara default pada versi baru.
Untuk pengembangan, tambahkan `android:usesCleartextTraffic="true"` pada `<application>` di
`android/app/src/main/AndroidManifest.xml`. **Untuk produksi, wajib HTTPS** dan hapus pengaturan itu.

## Latihan

1. Login sebagai warga demo, lalu panggil `GET /me`. Perhatikan `nik_masked`. Kenapa NIK tidak dikirim utuh?
2. Login dengan NIK, lalu login lagi dengan `081234567890` dan `+6281234567890`. Samakah hasilnya? Kenapa?
3. Login dengan kata sandi salah 6 kali berturut-turut. Pada percobaan keberapa kamu mendapat `429`?
4. Login sebagai `3603010303920003` (Budi). Coba `POST /activities/2/register`. Apa pesan dan kodenya? Lalu di panel
   admin setujui Budi, dan ulangi. Apa yang berubah?
5. Lakukan `POST /auth/logout`, lalu gunakan token yang sama pada `GET /me`.
6. Ajukan program 1 dengan hanya 2 dari 3 dokumen. Pada kunci mana error muncul?

## Cek pemahaman

1. Apa beda `401`, `403`, dan `404` di API ini? Beri satu contoh nyata untuk masing-masing.
2. Kenapa API diberi versi `/v1`?
3. Kenapa token disimpan dalam bentuk hash di database? Apa keuntungan logout yang menghapus token dibanding JWT?
4. Kenapa jawaban `forgot-password` selalu sama untuk nomor terdaftar maupun tidak?
5. Kenapa dokumen diunggah sebagai `documents[N]` dan bukan memakai nama dokumen?
6. Kenapa dokumen pengajuan tidak bisa dibuka lewat URL biasa?
7. Apa yang terjadi pada bentuk JSON jika kunci `data` ikut dipakai sebagai isi respons? (Lihat bagian 5.)
