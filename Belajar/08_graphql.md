# 08. GraphQL

**Tujuan:** paham apa itu GraphQL, cara schema → resolver → service tersambung, dan cara kerja directive hak akses.
**Prasyarat:** materi 7.

## 1. Ide intinya

REST: server menentukan bentuk jawaban. **GraphQL: klien menulis sendiri bentuk jawaban yang dia mau**, dalam **satu** request.

```graphql
# satu request ke POST /graphql, mengambil dua hal berbeda sekaligus
{
  me { name role }
  adminDashboard { kpi { waiting } latestNews { title } }
}
```
Jawaban berbentuk **persis** seperti pertanyaan:
```json
{ "data": { "me": { "name": "Super Admin Sistem", "role": "SUPER_ADMIN" },
            "adminDashboard": { "kpi": { "waiting": 10 }, "latestNews": [ { "title": "..." } ] } } }
```
Tidak ada data berlebih (over-fetching) dan tidak perlu beberapa panggilan (under-fetching).

Dua jenis operasi:
- **query** = membaca (seperti GET)
- **mutation** = mengubah (seperti POST/PATCH/DELETE)

## 2. Schema-first: kontrak ditulis lebih dulu

`app/graphql/schema/schema.graphqls` adalah **kontrak**. Potongannya:

```graphql
directive @auth on FIELD_DEFINITION
directive @superAdmin on FIELD_DEFINITION

enum UserRole { RESIDENT SUPER_ADMIN ADMIN CONTENT_ADMIN }

type Query {
  users(role: UserRole, status: String, query: String, page: Int, perPage: Int): UserPage! @superAdmin
  ...
}
type Mutation {
  setUserDisabled(id: ID!, disabled: Boolean!): User! @superAdmin
  ...
}
```
Cara membaca: `ID!` = wajib (tanda `!` = tidak boleh null). `: User!` = hasilnya `User`. `@superAdmin` = hanya Super Admin.

## 3. Dari schema ke kode: mesin gqlgen

Kita **tidak menulis kode parsing GraphQL sendiri**. Alurnya:

```
schema.graphqls ──(bin/generate = gqlgen)──► generated.go (kode otomatis: parsing, validasi tipe)
                                          └► kerangka resolver (fungsi kosong yang HARUS kamu isi)
```
Kamu hanya mengisi **resolver**: fungsi tipis yang menghubungkan field ke service.

```go
// app/graphql/resolvers/schema.resolvers.go
func (r *mutationResolver) RegisterForActivity(ctx context.Context, activityID int) (*models.Activity, error) {
    return r.S.Activities.Register(me(ctx), activityID)   // SATU baris: panggil service yang sama dengan REST
}
```
Setiap kali schema berubah: jalankan `bin/generate`, lalu isi resolver baru. (Catatan teknis proyek: setelah generate, hapus stub
`type Resolver struct{}` yang dibuat gqlgen karena sudah kita definisikan sendiri di `helpers.go`.)

**Typed/strict:** karena schema berupa kontrak, salah mengetik nama field langsung ditolak server. Kita memanfaatkannya di tes
(materi 13): semua query di panel admin dicocokkan otomatis dengan schema, jadi salah nama field ketahuan sebelum dipakai.

## 4. Directive = hak akses sebagai anotasi

Alih-alih menulis `if user.IsSuperAdmin()` di tiap resolver, kita **menempelkan** `@superAdmin` di schema.
Satu fungsi (`app/graphql/server.go`) menjalankan pemeriksaan untuk semua field bertanda itu:

| Directive | Artinya |
|---|---|
| `@auth` | wajib login |
| `@verified` | wajib warga terverifikasi |
| `@staff` | Admin atau Admin Konten (atau Super) |
| `@admin` | Admin penuh (atau Super) |
| `@superAdmin` | hanya Super Admin |

Keuntungan: **lupa memeriksa hak akses jadi sulit**. Kamu melihat aturannya langsung di kontrak.

## 5. Galat berkode

GraphQL selalu membalas HTTP 200 meski gagal; galat ada di `errors[].extensions.code`:

`UNAUTHENTICATED`, `FORBIDDEN`, `NOT_FOUND`, `VALIDATION`, `BUSINESS_RULE`, `RATE_LIMITED`, `INTERNAL`

Panel admin membaca kode ini, mis. `UNAUTHENTICATED` → hapus token lalu tampilkan login (lihat fungsi `gql()` di `web/admin/app.js`).

## 6. REST vs GraphQL di proyek ini

| | REST `/api/v1` | GraphQL `/graphql` |
|---|---|---|
| Pemakai | Flutter | Panel admin |
| Bentuk data | tetap, ditentukan server | ditentukan klien |
| Mengambil banyak data berbeda | beberapa panggilan | satu panggilan |
| Unggah berkas | multipart biasa | spesifikasi graphql-multipart |
| Aturan bisnis | service yang sama | service yang sama |

## 7. Mencoba

Playground (hanya bila `GRAPHQL_PLAYGROUND=true`): buka `http://localhost:8000/graphql`. Atau dengan `curl`:
```bash
curl -s localhost:8000/graphql -H 'Content-Type: application/json' \
  -d '{"query":"mutation { adminLogin(email:\"super@desaku.test\", password:\"super1234\") { token } }"}'
```
`login(identifier, password)` dipakai warga, `adminLogin(email, password)` dipakai pegawai. Lalu pakai token itu di header `Authorization: Bearer ...` untuk `{ me { name role } }`.

> Di produksi, playground sebaiknya **dimatikan** (`GRAPHQL_PLAYGROUND=false`) karena memudahkan orang menjelajahi seluruh skema.

## Tebak dulu
Kamu menambah mutation `deleteNews(id: ID!)` yang hanya boleh dipakai Admin. Apa yang kamu tulis di schema?
<details><summary>Jawaban</summary>
<code>deleteNews(id: ID!): MessageResult! @admin</code>. Lalu jalankan <code>bin/generate</code>, isi resolver satu baris yang memanggil service berita.
</details>

## Cek pemahaman
1. Kenapa GraphQL mengurangi jumlah panggilan?
2. Apa tugas resolver, dan apa yang tidak boleh ada di dalamnya?
3. Apa untungnya directive dibanding `if` di tiap resolver?

<details><summary>Jawaban</summary>
1. Klien meminta banyak field/sumber dalam satu request.
2. Menghubungkan field ke service; tidak ada aturan bisnis.
3. Aturan hak akses terlihat di kontrak dan tidak mudah terlupa.
</details>

**Lanjut ke:** [09_otp_dan_notifikasi.md](09_otp_dan_notifikasi.md)
