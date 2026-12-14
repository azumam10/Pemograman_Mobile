# 12. Flutter: Klien yang Memanggil API

**Tujuan:** paham cara aplikasi Flutter DesaKu berbicara dengan backend: klien HTTP, token aman, galat, state, dan cara menyambungkan fitur yang belum tersambung.
**Prasyarat:** materi 7.

> Catatan: backend baru **tidak mengubah** Flutter. REST `/api/v1` dibuat identik dengan backend lama, jadi cukup mengganti alamat server.

## 1. Struktur `Frontend/desaku/lib`

```
main.dart                 ← titik masuk, tema, penangan sesi habis
core/
  api_client.dart         ← klien HTTP + penyimpanan token + ApiException
  app_state.dart          ← state aplikasi (ChangeNotifier) + panggilan API
  models.dart             ← class data + fromJson
  app_theme.dart, formatters.dart
features/                 ← satu folder per fitur (auth, activities, aid, news, profile, ...)
widgets/                  ← komponen UI yang dipakai ulang
```
Pola: **fitur dipisah per folder**, hal umum ada di `core/`, komponen ulang di `widgets/`.

## 2. `ApiClient`: satu pintu untuk semua panggilan

Paket `http` + satu kelas pembungkus. Keputusan penting di dalamnya (`core/api_client.dart`):

**a. Alamat server bisa diganti tanpa mengubah kode**
```dart
const fromEnv = String.fromEnvironment('API_BASE_URL');
if (fromEnv.isNotEmpty) return fromEnv;
if (!kIsWeb && defaultTargetPlatform == TargetPlatform.android) return 'http://10.0.2.2:8000/api/v1';
return 'http://localhost:8000/api/v1';
```
`10.0.2.2` = alamat "komputer tempat emulator berjalan" (di emulator, `localhost` berarti emulator itu sendiri!). HP asli:
`flutter run --dart-define=API_BASE_URL=http://192.168.1.5:8000/api/v1`.

**b. Token disimpan aman, bukan di SharedPreferences biasa**
```dart
abstract class TokenStore { Future<String?> read(); Future<void> write(String t); Future<void> clear(); }
class SecureTokenStore implements TokenStore { ... FlutterSecureStorage ... }   // Keychain/Keystore
class MemoryTokenStore implements TokenStore { ... }                              // untuk tes
```
`abstract class` + dua implementasi = pola interface yang sama dengan materi 3. Di tes dipakai versi memori.

**c. Satu tempat menambah header dan menangani galat**
```dart
final request = http.Request(method, Uri.parse('$baseUrl$path'))..headers['Accept'] = 'application/json';
if (sentToken != null) request.headers['Authorization'] = 'Bearer $sentToken';
...
final streamed = await _http.send(request).timeout(const Duration(seconds: 20));   // jangan menunggu selamanya
```
Semua kegagalan diubah menjadi **satu jenis galat** `ApiException` yang pesannya sudah berbahasa Indonesia:
```dart
final message = switch (status) {
  429 => 'Terlalu banyak percobaan. Tunggu sebentar lalu coba lagi.',
  >= 500 => 'Terjadi gangguan pada server. Coba lagi nanti.',
  _ => (json['message'] as String?) ?? 'Terjadi kesalahan (kode $status).',
};
```
Dengan ini tampilan cukup menampilkan `e.displayMessage`; tidak perlu tahu soal kode status.

**d. Sesi habis ditangani sekali, global**
```dart
if (res.statusCode == 401 && sentToken != null && handleUnauthorized) {
  await clearToken();
  onUnauthorized?.call();      // main.dart: kembali ke login + snackbar "Sesi Anda berakhir"
}
```
Parameter `handleUnauthorized: false` dipakai untuk **login**, karena kata sandi salah juga 401 tetapi itu bukan "sesi habis".

**e. `utf8.decode` eksplisit.** Server tidak mengirim charset sehingga `res.body` akan salah membaca huruf Indonesia/emoji. Bug kecil, mudah terlewat.

## 3. Model: dari JSON ke objek Dart

```dart
factory NewsItem.fromJson(Map<String, dynamic> j) => NewsItem(
  id: '${j['id']}',
  title: j['title'] as String,
  category: j['category'] == 'pengumuman' ? NewsCategory.pengumuman : NewsCategory.berita,
  date: DateTime.parse(j['published_at'] as String).toLocal(),
  author: (j['author'] as String?) ?? 'Admin Desa',      // nilai cadangan bila null
);
```
Kunci seperti `published_at` adalah **kontrak** dengan `resources.go` di backend. Salah ketik satu huruf = field kosong/crash.
`as String?` + `??` melindungi dari `null`.

## 4. State: `ChangeNotifier` + `ListenableBuilder`

`AppState` menyimpan data (`user`, `news`, `activities`, ...). Saat data berubah ia memanggil `notifyListeners()`;
widget yang membungkus dirinya dengan `ListenableBuilder` otomatis **digambar ulang**:

```dart
// app_state.dart
Future<String?> loadNews() async {
  try {
    final res = await api.get('/news');
    news = [for (final e in res['data'] as List) NewsItem.fromJson(e as Map<String, dynamic>)];
    notifyListeners();            // ← "data berubah, gambar ulang"
    return null;                  // null = sukses
  } on ApiException catch (e) {
    return e.displayMessage;      // pesan galat siap tampil
  }
}
```
```dart
// layar mana pun
ListenableBuilder(
  listenable: appState,
  builder: (context, _) => ListView(children: [for (final n in appState.news) Text(n.title)]),
)
```
Aliran: **UI → memanggil AppState → API → AppState menyimpan → notifyListeners → UI menggambar ulang.** Satu arah, mudah dilacak.
Pola kembalian `Future<String?>` (null = sukses, teks = pesan galat) menjaga layar tetap sederhana.

## 5. Apa yang sudah tersambung, apa yang belum

| Fitur | Status |
|---|---|
| login, daftar, logout, pulihkan sesi, `/me`, berita | **tersambung ke API** |
| kegiatan (daftar/batal), pengajuan bantuan + unggah dokumen | masih **data contoh** (`TODO(backend)`) |
| lupa sandi (OTP), edit profil, notifikasi, push FCM | masih **data contoh / belum ada** |

Aturan bisnis (AB-01...) juga masih ditiru di sisi klien. Server yang berwenang, jadi setelah tersambung, aturan di klien boleh dihapus.

## 6. Latihan utama: menyambungkan kegiatan ke API (resep)

1. **Model**: tambahkan `Activity.fromJson` (cocokkan kunci dengan `resources.Activity` di backend).
2. **AppState**: tulis `loadActivities()` seperti `loadNews()`: `api.get('/activities')`.
3. **Daftar**: `registerActivity(id)` → `api.post('/activities/$id/register')`, tangkap `ApiException`, tampilkan `displayMessage`.
   Pesan "Kuota penuh" datang dari **server**, jangan dibuat ulang di klien.
4. **Setelah sukses** panggil `loadActivities()` lagi supaya sisa kuota terbarui.
5. Panggil `loadActivities()` setelah login dan saat layar dibuka.
6. Hapus `_seed()` untuk kegiatan dan aturan duplikat di klien.
7. Uji: akun **belum terverifikasi** harus mendapat 403 "Akun Anda belum diverifikasi admin desa."

## 7. Tes di Flutter
`test/fake_api.dart` menyediakan klien palsu sehingga tes tidak butuh server. Pola yang sama dengan `MemoryTokenStore`:
**bagian yang berhubungan dengan dunia luar dibuat bisa digantikan.**

## Tebak dulu
Pengguna login dengan sandi salah. Server membalas 401. Kenapa aplikasi **tidak** menampilkan "Sesi Anda berakhir"?
<details><summary>Jawaban</summary>
Karena <code>login</code> memanggil API dengan <code>handleUnauthorized: false</code>; 401 di sana berarti kredensial salah, dan pesan serverlah yang ditampilkan.
</details>

## Cek pemahaman
1. Kenapa emulator Android memakai `10.0.2.2`?
2. Apa guna `ApiException`?
3. Apa yang memicu layar menggambar ulang setelah data berubah?

<details><summary>Jawaban</summary>
1. `localhost` di emulator menunjuk ke emulator, bukan ke komputer pengembang.
2. Menyeragamkan semua kegagalan (jaringan, timeout, validasi, server) dengan pesan siap tampil.
3. `notifyListeners()` yang didengarkan `ListenableBuilder`.
</details>

**Lanjut ke:** [13_testing.md](13_testing.md)
