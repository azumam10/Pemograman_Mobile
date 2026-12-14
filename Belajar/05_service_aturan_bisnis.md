# 05. Service: Tempat Aturan Bisnis

**Tujuan:** paham cara menulis aturan bisnis yang benar, termasuk transaksi dan kuota yang aman saat ramai.
**Prasyarat:** materi 4.

## 1. Apa itu aturan bisnis?

Aturan yang datang dari dunia nyata, bukan dari teknologi. Contoh di DesaKu:

| Kode | Aturan |
|---|---|
| BR-01 | hanya warga terverifikasi yang boleh daftar kegiatan / ajukan bantuan |
| (kuota) | peserta tidak boleh melebihi kuota |
| (pembatalan) | batal hanya sampai 24 jam sebelum mulai |
| (status final) | pengajuan Disetujui/Ditolak tidak bisa diubah lagi |
| (alasan) | status Ditolak/Perlu Perbaikan wajib disertai alasan |

Semua ada di `app/services/`. Satu file per area: `activity.go`, `aid.go`, `auth.go`, `users.go`, `delivery.go`, ...

## 2. Studi kasus: daftar kegiatan (kode asli)

`app/services/activity.go`, fungsi `Register`:

```go
err := s.db.Transaction(func(tx *gorm.DB) error {
    // 1. KUNCI baris kegiatan (lihat bagian 3)
    if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&act, activityID).Error; err != nil {
        return ErrNotFound
    }
    // 2. Pemeriksaan aturan, berurutan dari yang paling mendasar
    if act.IsCancelled() { return support.Business("Kegiatan ini telah dibatalkan oleh penyelenggara.") }
    if act.IsPast()      { return support.Business("Kegiatan ini sudah lewat, pendaftaran ditutup.") }
    ...
    if found && existing.Status == enums.RegistrationRegistered {
        return support.Business("Anda sudah terdaftar pada kegiatan ini.")
    }
    // 3. Hitung peserta, bandingkan dengan kuota
    tx.Model(&models.ActivityRegistration{}).
        Where("activity_id = ? AND status = ?", act.ID, enums.RegistrationRegistered).Count(&registered)
    if int(registered) >= act.Quota { return support.Business("Kuota kegiatan sudah penuh.") }
    // 4. Simpan (atau aktifkan lagi pendaftaran yang pernah dibatalkan)
    return tx.Create(&models.ActivityRegistration{UserID: user.ID, ActivityID: act.ID, ...}).Error
})
```
Lalu **setelah** transaksi sukses, baru kirim notifikasi:
```go
s.notify.NotifyTarget(user.ID, enums.NotifActivity, "Pendaftaran kegiatan berhasil", ...)
```

## 3. Kenapa harus transaksi + kunci? (konsep paling berharga di materi ini)

Bayangkan kuota 50 dan sudah 49 terdaftar. **Dua warga menekan "Daftar" di detik yang sama.**

Tanpa kunci:
```
Warga A: hitung peserta → 49 (masih muat)
Warga B: hitung peserta → 49 (masih muat)     ← keduanya membaca sebelum yang lain menyimpan
Warga A: simpan → 50
Warga B: simpan → 51   ✗ kuota bocor!
```
Dengan `SELECT ... FOR UPDATE` (`Locking{Strength:"UPDATE"}`), baris kegiatan **dikunci**: Warga B menunggu sampai
transaksi A selesai, lalu menghitung ulang dan mendapat 50 → "Kuota penuh". Inilah yang disebut **mencegah race condition**.

**Transaksi** = sekumpulan langkah yang **semua berhasil atau semua dibatalkan** (all or nothing). Kalau langkah 4 gagal, tidak ada setengah data.

> Jujur: penguncian baris ini baru berfungsi nyata di MySQL. Tes kita memakai SQLite yang menulis satu per satu, jadi
> belum membuktikan penguncian. Itu salah satu pekerjaan yang tersisa.

## 4. Galat berkode: pesan yang tahu "jenisnya"

`support.Business("...")` membuat galat **aturan bisnis** (HTTP **422** secara default di REST; bisa diberi status lain, mis. `Business(pesan, 403)`; kode `BUSINESS_RULE` di GraphQL).
Ada juga validasi (422, `VALIDATION`), `ErrNotFound` (404). Controller cukup memanggil `writeError(w, err)` dan
jenis galat menentukan kode statusnya. Jadi service tidak perlu tahu apa-apa soal HTTP.

## 5. Contoh lain: mesin status pengajuan

`ChangeStatus` di `app/services/aid.go` (disingkat):
```go
if app.Status.IsFinal() {
    return nil, support.Business("Pengajuan yang sudah Disetujui atau Ditolak tidak dapat diubah lagi.")
}
...
if status.RequiresReason() && clean == nil {
    return nil, support.Business("Alasan wajib diisi untuk status " + status.Label() + ".")
}
```
Pola yang sama: **tolak dulu semua yang salah** (guard clause), baru kerjakan hal utama. Kode jadi datar dan mudah dibaca.

Diagram status:
```
SENT ──► VERIFYING ──► NEEDS_FIX ──(warga kirim ulang)──► VERIFYING
                  ├──► APPROVED  (final)
                  └──► REJECTED  (final)
```

## 6. Pagar pengaman Super Admin (`app/services/users.go`)
- tidak boleh mengubah/menonaktifkan/menghapus **diri sendiri**
- harus **tersisa ≥ 1 Super Admin aktif**
- ubah peran/nonaktifkan/reset sandi → **semua token dicabut**
- semua tindakan dicatat ke log aktivitas

Perhatikan: semuanya aturan bisnis, jadi tinggalnya di service, dan diuji.

## Tebak dulu
Kamu menambah aturan "satu warga maksimal 3 pendaftaran kegiatan per bulan". Di mana, dan di dalam atau di luar transaksi?
<details><summary>Jawaban</summary>
Di <code>ActivityService.Register</code>, <b>di dalam</b> transaksi, karena angka yang dihitung bisa berubah oleh permintaan bersamaan.
</details>

## Cek pemahaman
1. Apa itu race condition dan bagaimana kuota dilindungi?
2. Kenapa notifikasi dikirim setelah transaksi, bukan di dalamnya?
3. Apa itu guard clause?

<details><summary>Jawaban</summary>
1. Dua proses membaca-lalu-menulis bersamaan sehingga hasilnya salah; dilindungi dengan transaksi + kunci baris.
2. Supaya pesan tidak terkirim untuk pendaftaran yang akhirnya dibatalkan (rollback), dan kunci tidak ditahan lama.
3. Pemeriksaan di awal yang langsung menolak kasus salah, sehingga alur utama tidak bersarang dalam.
</details>

**Lanjut ke:** [06_autentikasi_dan_keamanan.md](06_autentikasi_dan_keamanan.md)
