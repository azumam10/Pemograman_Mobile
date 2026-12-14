# 03. Go dan Struktur Proyek

**Tujuan:** bisa membaca kode Go di proyek ini dan tahu file mana untuk apa.
**Prasyarat:** materi 2.

## 1. Go dalam 8 konsep (cukup untuk membaca proyek ini)

```go
package services                 // 1. setiap file milik sebuah package (= folder)

import "fmt"                     // 2. import package lain

type User struct {               // 3. struct = kumpulan field (seperti class tanpa method di dalamnya)
    ID   int
    Name string
}

func (u *User) IsAdmin() bool {  // 4. method: fungsi yang "menempel" pada tipe. *User = pointer (bisa ubah aslinya)
    return u.Role == "admin"
}

func Bagi(a, b int) (int, error) {   // 5. fungsi bisa mengembalikan banyak nilai
    if b == 0 {
        return 0, fmt.Errorf("bagi nol") // 6. GALAT adalah nilai biasa, bukan exception
    }
    return a / b, nil               // nil = tidak ada galat
}

hasil, err := Bagi(4, 2)
if err != nil { /* tangani */ }     // pola yang akan kamu lihat di SETIAP fungsi

go jalankanDiLatarBelakang()         // 7. goroutine: kerja paralel ringan
type Pengirim interface { Kirim(string) error } // 8. interface: "apa pun yang punya method ini"
```

Dua hal yang beda dari bahasa lain:
- **Tidak ada try/catch.** Galat dikembalikan dan diperiksa dengan `if err != nil`.
- **Huruf besar = publik.** `Register` bisa dipakai package lain, `register` tidak.

### Interface di proyek ini
Pengiriman email dan WhatsApp memakai interface supaya bisa diganti (palsu saat tes, asli di produksi):
`LogSender` (hanya mencatat), `SMTPSender` (email asli), `GatewaySender` (WhatsApp). Lihat `app/services/senders.go`.

## 2. Peta folder `Backend/desaku-go`

```
cmd/server/main.go        ← pintu masuk program: baca config, sambung DB, rakit, jalankan
cmd/artisan/main.go       ← alat baris perintah (migrate, seed, buat admin)
config/config.go          ← baca pengaturan dari .env
routes/routes.go          ← daftar alamat REST + GraphQL + panel
app/
  enums/enums.go          ← nilai tetap (peran, status pengajuan)
  models/                 ← bentuk tabel
  services/               ← ATURAN BISNIS (auth, activity, aid, users, delivery, dashboard...)
  http/
    controllers/apiv1/    ← pengendali REST
    middleware/           ← pengaman: autentikasi, CORS, pembatas laju
    resources/            ← bentuk JSON keluaran (supaya identik dengan Laravel)
  graphql/
    schema/schema.graphqls ← kontrak GraphQL (ditulis manual)
    generated/            ← kode HASIL mesin gqlgen (jangan diedit)
    resolvers/            ← penghubung schema ke service
    server.go             ← directive @auth @admin @superAdmin
  support/                ← alat bantu: enkripsi, validasi, token
database/
  database.go             ← sambungan DB
  seeders/seeder.go       ← data contoh
web/admin/                ← panel admin (HTML, CSS, JS)
tests/                    ← tes otomatis
Dockerfile, docker-compose.yml
```

## 3. Cara program hidup: baca `cmd/server/main.go` urut

Urutan "perakitan" (ini disebut **dependency injection** sederhana: bagian-bagian dibuat lalu dititipkan ke yang butuh):

1. baca konfigurasi `.env`
2. sambung database (+ migrasi otomatis bila `AUTO_MIGRATE=true`)
3. buat semua **service** (`services.New(...)`)
4. nyalakan pekerja pengiriman di latar belakang: `go svc.Delivery.Run(ctx)`
5. pasang rute, jalankan server HTTP di port 8000

Kenapa dirakit di satu tempat? Supaya di tes kita bisa merakit versi yang sama dengan database SQLite sementara.

## Tebak dulu
Kamu ingin menambah endpoint `GET /api/v1/ping`. File mana saja yang kamu sentuh?
<details><summary>Jawaban</summary>
<code>routes/routes.go</code> (daftarkan alamat) dan <code>app/http/controllers/apiv1/handlers.go</code> (tulis handler). Kalau butuh aturan bisnis, tambahkan di service.
</details>

## Coba sendiri
Buka `routes/routes.go` dan hitung ada berapa endpoint `POST`. Lalu cari tahu mana yang boleh diakses tanpa login.

## Cek pemahaman
1. Kenapa Go mengembalikan galat sebagai nilai?
2. Apa guna `interface` pada pengirim pesan?
3. Folder mana yang tidak boleh diedit manual?

<details><summary>Jawaban</summary>
1. Galat menjadi bagian alur yang eksplisit; tidak ada lompatan tersembunyi.
2. Menukar implementasi (palsu di tes, asli di produksi) tanpa mengubah pemanggil.
3. <code>app/graphql/generated/</code>, karena dibuat ulang oleh <code>bin/generate</code>.
</details>

**Lanjut ke:** [04_database_dan_model.md](04_database_dan_model.md)
