# 13. Testing: Membuktikan Kode Benar

**Tujuan:** paham kenapa dan cara menulis tes otomatis yang **benar-benar menangkap bug**, bukan sekadar hijau.
**Prasyarat:** materi 5.

## 1. Kenapa tes?

Tanpa tes, setiap perubahan = berdoa. Dengan tes, kamu berani mengubah. Di proyek ini tes sudah menyelamatkan kita berkali-kali:

| Bug nyata yang tertangkap | Oleh tes apa |
|---|---|
| Login warga yang dinonaktifkan masih lolos (penggantian kode saya mengenai fungsi yang salah) | tes akun nonaktif |
| Query panel memakai nama field yang salah | tes validasi query panel |
| Admin tidak bisa membuka dokumen pemohon | tes dokumen admin |
| Daftar pengguna menaruh Super Admin di halaman ke-6 | tes urutan daftar |

## 2. Anatomi tes Go

Tes ada di folder `tests/`, nama file `*_test.go`, fungsi diawali `Test`:

```go
func TestDaftarPenggunaMenaruhPegawaiDiAtasWarga(t *testing.T) {
    e := newEnv(t)                                        // 1. ARRANGE: rakit server + database SEMENTARA
    sup := e.token(e.staff("s@x.id", enums.RoleSuperAdmin))
    for i := 0; i < 20; i++ {                             //    isi 20 warga berawalan "Aaa" (pemicu bug)
        e.resident("Aaa Warga "+strconv.Itoa(i), "36030101019001"+strconv.Itoa(10+i), ...)
    }
    e.staff("k@x.id", enums.RoleContentAdmin)

    d, _, _ := e.gql(sup, `{ users(perPage: 2) { items { role } } }`, nil)   // 2. ACT: panggil API sungguhan

    raw := toJSON(d)                                      // 3. ASSERT: periksa hasil
    if !has(raw, "SUPER_ADMIN") || !has(raw, "CONTENT_ADMIN") || has(raw, "RESIDENT") {
        t.Fatalf("2 pertama harus pegawai: %s", raw)
    }
}
```
Pola **Arrange – Act – Assert** (siapkan, jalankan, periksa). Perhatikan: tes dibuat dengan data yang **memancing** bug
(warga berawalan "Aaa" akan muncul duluan bila urutannya hanya alfabet).

Menjalankan: `bin/test` (atau `go test ./tests/`). Hasil terakhir: **54 tes lulus**.

## 3. Lingkungan tes: tidak menyentuh data sungguhan

`newEnv(t)` membuat database **SQLite di memori/folder sementara**, merakit semua service dan server HTTP palsu (`httptest`),
dan membuang semuanya setelah tes. Karena itu tes cepat (~2 detik untuk semuanya) dan aman dijalankan kapan saja.
Pengirim email/WhatsApp diganti **pengirim palsu** sehingga kita bisa memeriksa "pesan ini dikirim lewat saluran X" tanpa mengirim apa pun.
Biaya hash bcrypt juga diturunkan khusus tes supaya tidak lambat.

## 4. Apa yang diuji (peta)

| File | Fokus |
|---|---|
| `rest_test.go` | bentuk JSON REST, aturan bisnis lewat REST, unggah berkas |
| `graphql_test.go` | hak akses per peran, kode galat, pembatas laju lintas-pintu |
| `users_test.go` | Super Admin: pagar pengaman, cabut token, nonaktif |
| `delivery_test.go` | antrean, fallback WhatsApp→email, batas harian, OTP |
| `admin_panel_test.go` | seluruh query di `app.js` cocok dengan schema |

## 5. Tes yang menguji tes: mutation testing manual

Tes hijau belum tentu bagus. Tes yang **tidak pernah bisa gagal** tidak melindungi apa pun. Cara memeriksanya:

1. **Rusak sengaja** satu aturan di kode (mis. hapus pemeriksaan "status final tidak bisa diubah").
2. Jalankan tes. **Harus ada yang merah.**
3. Kembalikan kodenya.

Di proyek ini cara ini membongkar tes validasi query panel yang awalnya **vakum** (selalu lulus karena regex-nya tidak menangkap
query yang ditulis lewat `const q = ...`). Setelah diperbaiki, tes itu menemukan bug nyata: field `ActivityMeter` yang salah.

> Prinsip: **jangan percaya tes yang belum pernah kamu lihat gagal.**

## 6. Tes yang tidak bisa menjawab (jujur)

Tes kita pakai SQLite, jadi **penguncian baris MySQL** untuk kuota bersamaan belum terbukti. Tes tidak menggantikan uji di lingkungan yang menyerupai produksi.
Tampilan panel (klik tombol, hover) juga diperiksa hanya lewat Chrome headless dan API, belum oleh manusia.
Mengenali batas tes itu bagian dari kedewasaan.

## Tebak dulu
Kamu memperbaiki bug "kuota boleh melebihi batas". Tes apa yang kamu tulis **sebelum** memperbaikinya?
<details><summary>Jawaban</summary>
Tes yang membuat kegiatan berkuota 1, mendaftarkan dua warga, dan memastikan yang kedua mendapat "Kuota kegiatan sudah penuh". Lihat tes itu <b>merah</b> dulu, baru perbaiki sampai hijau (TDD).
</details>

## Coba sendiri
1. Jalankan `bin/test`.
2. Di `app/services/aid.go`, hapus sementara blok `if app.Status.IsFinal() {...}`. Jalankan tes lagi: tes mana yang merah?
3. Kembalikan kodenya.

## Cek pemahaman
1. Apa itu Arrange–Act–Assert?
2. Kenapa tes memakai database sementara?
3. Bagaimana memastikan sebuah tes tidak vakum?

<details><summary>Jawaban</summary>
1. Siapkan data, jalankan aksi, periksa hasil.
2. Aman, cepat, dan tidak mengotori data sungguhan.
3. Rusak sengaja kode yang dilindunginya dan pastikan tes menjadi merah.
</details>

**Lanjut ke:** [14_docker_dan_deploy.md](14_docker_dan_deploy.md)
