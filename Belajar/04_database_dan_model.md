# 04. Database dan Model

**Tujuan:** paham cara data disimpan, relasi antartabel, GORM, dan kenapa NIK dienkripsi.
**Prasyarat:** materi 3.

## 1. Database relasional dalam 3 menit

Data disimpan di **tabel** (seperti lembar Excel). Satu baris = satu data. Tabel dihubungkan lewat **kunci**.

```
users                         activity_registrations              activities
┌────┬──────┬──────┐          ┌────┬─────────┬─────────────┐       ┌────┬──────────────┬───────┐
│ id │ name │ role │ ◄─────── │ id │ user_id │ activity_id │ ────► │ id │ title        │ quota │
├────┼──────┼──────┤  1 : N   ├────┼─────────┼─────────────┤ N : 1 ├────┼──────────────┼───────┤
│ 1  │ Budi │ ...  │          │ 9  │ 1       │ 5           │       │ 5  │ Senam Lansia │ 50    │
└────┴──────┴──────┘          └────┴─────────┴─────────────┘       └────┴──────────────┴───────┘
```
Satu warga bisa ikut banyak kegiatan, satu kegiatan punya banyak peserta. Tabel tengah (`activity_registrations`) itulah **relasi banyak-ke-banyak**.

Tabel utama proyek: `users`, `activities`, `activity_registrations`, `aid_programs`, `aid_applications` (+ dokumennya),
`news`, `notifications`, `personal_access_tokens` (token login), `deliveries` (antrean email/WhatsApp), dan log aktivitas.

## 2. Model = bentuk tabel dalam kode

GORM (pustaka ORM Go) memetakan `struct` ke tabel. Ini potongan asli `User` (`app/models/models.go`):

```go
type User struct {
    ID                 int       `gorm:"primaryKey"`
    Name               string    `gorm:"size:100;not null"`
    Phone              *string   `gorm:"size:20;uniqueIndex"`
    NIK                string    `gorm:"column:nik;type:text;serializer:encrypted"`
    NIKHash            *string   `gorm:"column:nik_hash;size:64;uniqueIndex"`
    Password           string    `gorm:"size:100;not null"`
    Role               enums.UserRole `gorm:"size:20;not null;index"`
    DisabledAt         *time.Time          // nil = akun aktif
    CreatedAt          time.Time
}
```

Cara membacanya:
- `*string` (pointer) artinya **boleh kosong (NULL)**. `string` biasa artinya wajib.
- Teks di backtick `gorm:"..."` adalah **tag**: instruksi untuk GORM (panjang kolom, unik, indeks).
- `DisabledAt *time.Time`: trik yang rapi. Akun nonaktif ditandai **dengan waktu**, bukan boolean, jadi kita tahu *kapan*.
  Kolom ini dipakai agar akun tidak perlu dihapus (datanya masih dipakai pengajuan).

### Migrasi
`AUTO_MIGRATE=true` membuat/menambah tabel otomatis dari struct saat server mulai. Praktis untuk belajar. Di produksi
besar, migrasi biasanya dikendalikan manual agar perubahan skema terkontrol.

## 3. Menyimpan NIK dengan aman (dua kolom, dua tujuan)

NIK itu rahasia, tapi kita harus bisa **mengecek duplikat** ("NIK ini sudah terdaftar").

| Kolom | Isi | Tujuan |
|---|---|---|
| `nik` | NIK **dienkripsi** (AES-256-GCM) | bisa dibuka lagi bila perlu |
| `nik_hash` | **hash** satu arah dari NIK | dicari/dicek unik tanpa membuka NIK |

Enkripsinya (`app/support/support.go`):
```go
func Encrypt(plain string) (string, error) {
    g, err := gcm()                              // cipher dari APP_KEY
    ...
    nonce := make([]byte, g.NonceSize())
    rand.Read(nonce)                             // angka acak BARU tiap enkripsi
    return base64.StdEncoding.EncodeToString(g.Seal(nonce, nonce, []byte(plain), nil)), nil
}
```
Dua poin penting:
1. **Nonce acak** membuat NIK yang sama menghasilkan teks terenkripsi berbeda tiap kali. Maka kita butuh kolom hash terpisah untuk pencarian.
2. Kunci enkripsi berasal dari `APP_KEY`. **Jangan pernah mengganti `APP_KEY` setelah ada data**, atau NIK lama tak bisa dibuka.

Kata sandi? Tidak dienkripsi, tapi di-**hash dengan bcrypt** (satu arah, sengaja lambat agar sulit ditebak massal). Server tidak pernah bisa "melihat" sandi aslimu.

## 4. Seeder: data contoh

`database/seeders/seeder.go` mengisi akun dan data demo (`bin/artisan db:seed`). Seeder menolak berjalan di production, supaya
akun demo `admin1234` tidak pernah muncul di sistem sungguhan.

## Tebak dulu
Kenapa kolom `disabled_at` lebih baik dari `is_active` (boolean)?
<details><summary>Jawaban</summary>
Waktu memberi lebih banyak informasi (kapan dinonaktifkan) dan tetap bisa dipakai sebagai penanda: <code>NULL</code> = aktif, ada nilai = nonaktif.
</details>

## Coba sendiri
Jalankan `bin/artisan db:seed`, lalu buka phpMyAdmin (`docker compose --profile tools up -d`) dan lihat isi kolom `nik`.
Apakah kamu bisa membacanya? Sekarang lihat `nik_hash`.

## Cek pemahaman
1. Kenapa NIK perlu enkripsi dan hash sekaligus?
2. Apa arti tipe `*string` pada field model?
3. Apa akibatnya mengganti `APP_KEY` di sistem yang sudah berisi data?

<details><summary>Jawaban</summary>
1. Enkripsi agar bisa dibuka lagi; hash agar bisa dicek duplikat tanpa membuka isi.
2. Kolom boleh NULL.
3. NIK/KK yang tersimpan tak dapat didekripsi lagi.
</details>

**Lanjut ke:** [05_service_aturan_bisnis.md](05_service_aturan_bisnis.md)
