# 06. Autentikasi, Peran, dan Keamanan

**Tujuan:** paham cara login bekerja, kenapa token disimpan sebagai hash, dan lapisan pengaman yang dipakai.
**Prasyarat:** materi 5.

## 1. Dua kata yang sering tertukar

- **Autentikasi** = "siapa kamu?" (login, token)
- **Otorisasi** = "kamu boleh apa?" (peran, hak akses)

## 2. Alur login dengan token

```
 HP                                   Server                               DB
 │  POST /auth/login {phone, sandi}    │                                    │
 ├────────────────────────────────────►│  cari user, bandingkan bcrypt      │
 │                                     │  buat token acak 32 byte           │
 │                                     │  simpan HASH token ───────────────►│ personal_access_tokens
 │  200 {token:"abc...", user:{...}}   │                                    │
 │◄────────────────────────────────────┤                                    │
 │  simpan token di Keychain/Keystore  │                                    │
 │                                     │                                    │
 │  GET /me   Authorization: Bearer abc│  hash token kiriman, cocokkan ────►│
 ├────────────────────────────────────►│  ketemu → tahu siapa pemintanya    │
```

Kode penerbitan token (`app/services/auth.go`):
```go
func (s *AuthService) IssueToken(userID int, name string) (string, error) {
    plain := support.RandomToken(32)           // token asli, hanya dilihat SEKALI
    t := models.PersonalAccessToken{UserID: userID, Name: name,
        TokenHash: support.HashToken(plain), CreatedAt: support.Now()}   // yang disimpan: HASH-nya
    ...
    return plain, nil
}
```

**Kenapa simpan hash, bukan tokennya?** Kalau database bocor, penyerang hanya mendapat hash yang tidak bisa dipakai untuk login.
Prinsip yang sama dengan sandi.

**Keuntungan token yang disimpan di database (opaque token):** bisa **dicabut kapan saja**. Nonaktifkan akun, ubah peran,
atau reset sandi → hapus baris tokennya → seketika pemilik token terlempar keluar. (JWT murni sulit dicabut sebelum kedaluwarsa.)

## 3. Middleware: penjaga di pintu masuk

`Authenticate` (`app/http/middleware/middleware.go`) dijalankan untuk **setiap** request:
```go
if tok := bearer(r); tok != "" {
    if u, t, err := svc.Auth.Authenticate(tok); err == nil {
        ctx = WithUser(ctx, u, t.ID)     // taruh user di "konteks" request
    }
}
next.ServeHTTP(w, r.WithContext(ctx))   // lanjut ke handler berikutnya
```
Middleware hanya **mengenali**; yang **menolak** adalah pembungkus per rute:

```go
rest("GET  /api/v1/me", c.Auth(c.Me))                                  // wajib login
rest("POST /api/v1/activities/{id}/register", c.Verified(c.ActivityRegister))  // wajib terverifikasi
```
Bayangkan bawang: request melewati lapisan satu per satu, tiap lapisan boleh menolak.

## 4. Otorisasi: peran

Hierarki: `SUPER_ADMIN ⊃ ADMIN ⊃ CONTENT_ADMIN`; `RESIDENT` terpisah. Di model:
`IsStaff()`, `HasFullAccess()` (Admin atau Super), `IsSuperAdmin()`.
Di GraphQL dipasang sebagai **directive** pada schema (materi 8):

```go
SuperAdmin: func(ctx context.Context, _ any, next gqlgraphql.Resolver) (any, error) {
    u := middleware.UserFrom(ctx)
    if u == nil { return nil, gqlError(CodeUnauthenticated, "Unauthenticated.", nil) }
    if !u.IsSuperAdmin() { return nil, gqlError(CodeForbidden, "Hanya Super Admin yang dapat membuka fitur ini.", nil) }
    return next(ctx)
},
```

> **Prinsip emas:** menyembunyikan tombol di layar **bukan keamanan**. Penyerang tidak memakai layarmu, dia mengirim request sendiri.
> Hak akses harus dicek **di server** pada setiap operasi. Di panel, menu Super Admin disembunyikan *dan* server menolak jika dipanggil paksa.

## 5. Pembatas laju (rate limiter)

Mencegah tebak-sandi massal. Intinya (`middleware.go`): peta `kunci → {jumlah, waktu reset}` dengan kunci seperti IP+nomor HP.
```go
func (l *Limiter) Allow(key string) bool {
    l.mu.Lock(); defer l.mu.Unlock()          // kunci agar aman diakses banyak goroutine
    ...
    b.count++
    return b.count <= l.max                   // lewat batas → false → HTTP 429
}
```
Penting: limiter **dipakai bersama** oleh REST dan GraphQL. Dulu risikonya, percobaan login lewat GraphQL (dengan banyak alias dalam satu
request) bisa melewati batas REST. Sekarang satu penghitung untuk keduanya.
Keterbatasan: limiter ada di memori satu proses, jadi aman untuk **satu instance** saja.

## 6. Daftar pertahanan yang ada di proyek

| Ancaman | Pertahanan |
|---|---|
| tebak sandi | bcrypt + pembatas laju |
| bocor database | NIK dienkripsi, token disimpan sebagai hash |
| akses data warga lain | pemeriksaan kepemilikan, jawab 404 |
| XSS di panel | teks dirender dengan `textContent`, CSP melarang skrip inline |
| CRLF injection di email | header email dibersihkan |
| akun diambil alih | token dicabut saat ubah peran/reset sandi/nonaktif |
| upload berbahaya | tipe berkas dicek dari **isi**, bukan ekstensi |
| akun demo di produksi | seeder menolak jalan di production |

## Tebak dulu
Super Admin menonaktifkan akun Citra. Citra sedang membuka aplikasi dengan token aktif. Apa yang terjadi di request berikutnya?
<details><summary>Jawaban</summary>
Semua token Citra dihapus, jadi request berikutnya mendapat <b>401</b>. Klien Flutter menangkap itu lewat <code>api.onUnauthorized</code> lalu menampilkan "Sesi Anda berakhir".
</details>

## Cek pemahaman
1. Beda autentikasi dan otorisasi?
2. Kenapa token disimpan sebagai hash?
3. Kenapa menyembunyikan menu tidak cukup?

<details><summary>Jawaban</summary>
1. Siapa kamu vs. kamu boleh apa.
2. Agar kebocoran database tidak langsung memberi akses login.
3. Request bisa dibuat tanpa layar; server yang harus menolak.
</details>

**Lanjut ke:** [07_rest_api.md](07_rest_api.md)
