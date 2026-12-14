# 07. REST API

**Tujuan:** bisa merancang endpoint, membaca daftar endpoint DesaKu, dan mengujinya dengan `curl`.
**Prasyarat:** materi 6.

## 1. Prinsip REST yang dipakai

- **Sumber daya** = kata benda jamak di path: `/activities`, `/applications`, `/news`.
- **Method** = kata kerjanya: `GET` baca, `POST` buat, `PATCH` ubah, `DELETE` hapus.
- Respons selalu **JSON**, galat selalu `{"message": "...", "errors": {...}}`.

## 2. Daftar endpoint (dari `routes/routes.go`)

**Publik (tanpa token)**
| Method | Path | Fungsi |
|---|---|---|
| POST | `/api/v1/auth/register` | daftar akun warga |
| POST | `/api/v1/auth/login` | masuk, dapat token |
| POST | `/api/v1/auth/forgot-password` | minta kode OTP |
| POST | `/api/v1/auth/reset-password` | atur sandi baru dengan OTP |

**Wajib login**
| Method | Path | Fungsi |
|---|---|---|
| GET/PATCH | `/api/v1/me` | lihat / ubah profil |
| POST | `/api/v1/me/photo` | unggah foto |
| GET | `/api/v1/news`, `/news/{id}` | berita & pengumuman |
| GET | `/api/v1/activities`, `/activities/{id}` | kegiatan |
| GET | `/api/v1/me/activities` | kegiatan yang saya ikuti |
| GET | `/api/v1/aid-programs`, `/aid-programs/{id}` | program bantuan |
| GET | `/api/v1/me/applications`, `/applications/{id}` | pengajuan saya |
| GET | `/api/v1/notifications` (+ `unread-count`, `read-all`, `{id}/read`) | notifikasi |

**Wajib login + terverifikasi (BR-01)**
| Method | Path | Fungsi |
|---|---|---|
| POST / DELETE | `/api/v1/activities/{id}/register` | daftar / batal kegiatan |
| POST | `/api/v1/aid-programs/{id}/applications` | ajukan bantuan (multipart + dokumen) |
| POST | `/api/v1/applications/{id}/resubmit` | kirim ulang setelah "perlu perbaikan" |

Perhatikan pola: aksi **ubah** pada sumber daya anak memakai path bersarang (`/activities/{id}/register`).

## 3. Anatomi satu handler

```go
func (c *Controller) ActivityRegister(w http.ResponseWriter, r *http.Request) {
    id, ok := pid(w, r, "id")                       // 1. ambil {id} dari path, 400 bila bukan angka
    if !ok { return }
    a, err := c.S.Activities.Register(user(r), id)  // 2. serahkan ke SERVICE
    if err != nil { writeError(w, err); return }    // 3. galat → kode status yang sesuai
    writeJSON(w, http.StatusCreated, M{"message": "Pendaftaran berhasil.", "activity": resources.Activity(a)}) // 4. 201
}
```
Tiga langkah tetap: **baca request → panggil service → tulis response**. Itu semua yang boleh dilakukan controller.

### Kenapa ada `resources`?
`resources.Activity(a)` mengubah model Go menjadi JSON yang **persis** dikenal Flutter (`snake_case`: `published_at`, `nik_masked`).
Ini kontrak: kalau bentuknya berubah, aplikasi HP yang sudah terpasang bisa rusak. Itu sebabnya ada tes yang mengunci bentuk JSON.

## 4. Coba dengan `curl`

```bash
# login → ambil token (identifier = NIK atau nomor HP)
curl -s -X POST localhost:8000/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"identifier":"3603010101900001","password":"demo1234"}'

# pakai token (ganti TOKEN)
curl -s localhost:8000/api/v1/me -H 'Authorization: Bearer TOKEN'
curl -s -X POST localhost:8000/api/v1/activities/1/register -H 'Authorization: Bearer TOKEN'
```
Eksperimen: panggil `register` dua kali. Pesan apa yang muncul pada panggilan kedua? (Cari di kode: "sudah terdaftar".)

## 5. Kelebihan dan kekurangan REST

| + | − |
|---|---|
| sederhana, mudah dicoba dengan `curl`/browser | klien sering dapat data **terlalu banyak** atau **terlalu sedikit** (butuh beberapa panggilan) |
| mudah di-cache | tiap tampilan baru sering butuh endpoint baru |
| standar, semua orang paham | versi API dikelola lewat `/v1/` |

Kekurangan itulah yang dijawab GraphQL di materi berikutnya.

## Tebak dulu
Layar beranda butuh: 3 berita terbaru, kegiatan mendatang, dan jumlah notifikasi belum dibaca. Berapa panggilan REST?
<details><summary>Jawaban</summary>
Tiga: <code>/news</code>, <code>/activities</code>, <code>/notifications/unread-count</code>. Dengan GraphQL cukup satu.
</details>

## Cek pemahaman
1. Tiga langkah yang dilakukan sebuah handler?
2. Kenapa bentuk JSON REST tidak boleh sembarangan diubah?
3. Kode status untuk "kuota penuh"?

<details><summary>Jawaban</summary>
1. Baca request, panggil service, tulis response.
2. Aplikasi HP yang sudah terpasang bergantung pada kunci JSON itu.
3. Aturan bisnis → <b>422</b> (pesan "Kuota kegiatan sudah penuh."). Pengecualian: 403 dipakai bila status dipilih eksplisit, mis. akun dinonaktifkan atau warga belum terverifikasi.
</details>

**Lanjut ke:** [08_graphql.md](08_graphql.md)
