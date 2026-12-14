# 02. Gambaran Sistem dan Arsitektur: Kenapa Dibuat Begini?

**Tujuan:** paham masalah yang diselesaikan, siapa pemakainya, dan alasan tiap keputusan teknis.
**Prasyarat:** materi 1.

## 1. Masalahnya

Di desa, layanan masih manual: warga datang ke kantor desa untuk mendaftar kegiatan, mengajukan bantuan (BLT dan sejenisnya),
dan membaca pengumuman. Akibatnya antrean panjang, berkas hilang, dan warga tidak tahu status pengajuannya.

**DesaKu** memindahkan itu ke HP.

## 2. Siapa pemakainya (peran)

| Peran | Siapa | Boleh apa |
|---|---|---|
| **Warga** (`RESIDENT`) | penduduk | daftar akun, ikut kegiatan, ajukan bantuan |
| **Admin Konten** (`CONTENT_ADMIN`) | staf humas | kelola kegiatan dan berita |
| **Admin** (`ADMIN`) | pegawai desa | semua di atas + verifikasi warga, putuskan pengajuan |
| **Super Admin** (`SUPER_ADMIN`) | pengelola sistem | semua + kelola pengguna/peran + kondisi sistem |

Hierarkinya **bertingkat**: Super ⊃ Admin ⊃ Admin Konten. Di kode: `HasFullAccess()` benar untuk Admin dan Super.

## 3. Alur bisnis inti (versi singkat)

```
Warga daftar ──► status PENDING ──► Admin verifikasi KTP/NIK ──► VERIFIED
                                                                    │
              ┌─────────────────────────────────────────────────────┤
              ▼                                                     ▼
     Daftar kegiatan (ada kuota)                     Ajukan bantuan + unggah dokumen
                                                    SENT → VERIFYING → APPROVED / REJECTED / NEEDS_FIX
```

Aturan emas (BR-01): **hanya warga terverifikasi** yang boleh mendaftar kegiatan atau mengajukan bantuan.
Status akhir **APPROVED/REJECTED tidak bisa diubah lagi** (supaya keputusan tidak bisa diutak-atik diam-diam).

## 4. Tiga komponen

1. **Aplikasi Flutter** (`Frontend/desaku`), untuk warga.
2. **Backend Go** (`Backend/desaku-go`), otak dan penjaga aturan.
3. **Panel admin web** (`Backend/desaku-go/web/admin`), untuk pegawai desa. Ikut ditanam di program Go yang sama.

## 5. Keputusan teknis dan alasannya

| Keputusan | Alasan | Harga yang dibayar |
|---|---|---|
| **Go** untuk backend | satu file program hasil kompilasi, cepat, hemat memori, mudah di-Docker | tidak ada "framework serba ada" seperti Laravel; banyak hal ditulis sendiri |
| **Arsitektur berlapis ala Laravel** | rute, pengendali, service, model dipisah sehingga mudah dicari dan dites | folder lebih banyak |
| **MySQL** | data desa bersifat relasional (warga, pengajuan, dokumen) | butuh server database |
| **REST dipertahankan** | Flutter yang sudah jadi tidak perlu diubah | dua pintu masuk untuk dirawat |
| **GraphQL ditambah** | panel admin butuh satu permintaan yang mengambil banyak data berbeda | schema perlu dirawat |
| **Panel tanpa framework** (HTML/JS biasa) | tidak perlu Node, tidak ada langkah build, ikut dibungkus di biner Go | lebih banyak kode manual |
| **Antrean pesan di database** | pesan tidak hilang kalau server restart | ada tabel tambahan |
| **Docker** | jalan sama di semua komputer | perlu belajar Docker |

## 6. Arsitektur berlapis: aturan paling penting di proyek ini

```
   REQUEST
      │
      ▼
 ┌─────────────┐  routes/routes.go           "alamat ini diurus siapa?"
 │   Route     │
 └──────┬──────┘
        ▼
 ┌─────────────┐  app/http/controllers/      baca request, panggil service, tulis response.
 │ Controller  │  app/graphql/resolvers/     TIDAK berisi aturan bisnis.
 └──────┬──────┘
        ▼
 ┌─────────────┐  app/services/              SEMUA aturan bisnis ada di sini
 │  Service    │                             (kuota, status final, siapa boleh apa)
 └──────┬──────┘
        ▼
 ┌─────────────┐  app/models/                bentuk data = bentuk tabel
 │   Model     │
 └──────┬──────┘
        ▼
     MySQL
```

**Kenapa penting?** REST dan GraphQL sama-sama memanggil service yang **sama**. Contohnya, pendaftaran kegiatan:

```go
// REST   (app/http/controllers/apiv1/handlers.go)
a, err := c.S.Activities.Register(user(r), id)

// GraphQL (app/graphql/resolvers/schema.resolvers.go)
return r.S.Activities.Register(me(ctx), activityID)
```
Satu aturan, dua pintu. Kalau besok aturan kuota berubah, kamu mengubah **satu tempat**.

## Tebak dulu
Aturan baru: "kegiatan tidak boleh didaftar H-1 sebelum jam 5 sore". Di folder mana kamu menaruhnya?
<details><summary>Jawaban</summary>
<code>app/services/activity.go</code>, di fungsi <code>Register</code>. Bukan di controller, karena nanti GraphQL ikut melewati aturan yang sama.
</details>

## Cek pemahaman
1. Sebutkan empat lapisan dari luar ke dalam.
2. Kenapa controller sebaiknya "tipis"?
3. Kenapa dua pintu (REST+GraphQL) tidak membuat aturan bisnis ganda?

<details><summary>Jawaban</summary>
1. Route → Controller/Resolver → Service → Model.
2. Supaya aturan tidak terkunci di satu pintu dan mudah dites tanpa HTTP.
3. Keduanya memanggil service yang sama.
</details>

**Lanjut ke:** [03_go_dan_struktur_proyek.md](03_go_dan_struktur_proyek.md)
