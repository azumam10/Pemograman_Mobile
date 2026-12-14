# 06. Implementasi per Modul

Setiap bagian: tujuan modul, berkas, cara kerja, dan potongan kode **asli** dari proyek (dipotong seperlunya). Cocok sebagai bahan BAB Implementasi.

## 1. Titik masuk dan perakitan
- **Berkas:** `cmd/server/main.go`, `config/config.go`, `routes/routes.go`, `app/services/common.go`.
- **Cara kerja:** `main` membaca konfigurasi dari `.env`, membuka koneksi database, menjalankan migrasi bila `AUTO_MIGRATE=true`, merakit semua service lewat `services.New(db, options)`, lalu mendaftarkan route. Pekerja antrean pengiriman berjalan sebagai goroutine di latar belakang.
- **Susunan middleware** (dari luar ke dalam): pencatat akses, penangkap panic, header keamanan, CORS, autentikasi token.
- **Rute:** `/graphql`, `/admin/`, `/api/v1/*`, `/storage/*`, `/healthz`.

## 2. Model dan enkripsi data pribadi
- **Berkas:** `app/models/models.go`, `app/support/` (`Encrypt`, `Decrypt`).
- **Cara kerja:** kolom `nik` dan `kk` memakai *serializer* GORM bernama `encrypted`. Saat menyimpan, nilai dienkripsi (AES-256-GCM, kunci diturunkan dari `APP_KEY`). Saat membaca, didekripsi otomatis. Kode lain memakai `user.NIK` seperti string biasa. Untuk cek NIK ganda, disimpan juga `nik_hash`.

```go
func (encryptedSerializer) Value(ctx context.Context, field *schema.Field, dst reflect.Value, fieldValue interface{}) (interface{}, error) {
	s, _ := fieldValue.(string)
	if s == "" {
		return nil, nil
	}
	return support.Encrypt(s)
}
```

Alasan: jika database bocor, NIK dan KK tidak terbaca tanpa `APP_KEY`. Konsekuensinya, **`APP_KEY` tidak boleh hilang atau diganti** setelah ada data.

## 3. Autentikasi dan token
- **Berkas:** `app/services/auth.go`, `app/http/middleware/middleware.go`.
- **Cara kerja:** login yang berhasil menerbitkan token acak. Server hanya menyimpan **hash SHA-256**-nya, jadi bocornya tabel tidak membocorkan token yang bisa dipakai. Setiap permintaan membawa `Authorization: Bearer <token>`. Middleware menghitung hash token itu, mencari barisnya, dan memuat pengguna. Akun yang dinonaktifkan ditolak di titik ini.

```go
func (s *AuthService) IssueToken(userID int, name string) (string, error) {
	plain := support.RandomToken(32)
	t := models.PersonalAccessToken{UserID: userID, Name: name, TokenHash: support.HashToken(plain), CreatedAt: support.Now()}
	if err := s.db.Create(&t).Error; err != nil {
		return "", err
	}
	return plain, nil
}
```

Pesan galat login dibuat sama untuk "NIK tidak ada" dan "sandi salah" agar tidak bisa dipakai menebak data warga.

## 4. Hak akses (RBAC)
- **Berkas:** `app/graphql/server.go` (directive), `app/http/controllers/apiv1/controller.go` (`Auth`, `Verified`), `app/models/models.go` (`IsStaff`, `HasFullAccess`, `IsSuperAdmin`).
- **Cara kerja:** setiap field GraphQL di `schema.graphqls` diberi directive, misalnya `users(...): UserPage! @superAdmin`. Directive berjalan sebelum resolver. Hak akses ditentukan oleh skema, jadi tidak mungkin lupa memeriksa di resolver.

```go
SuperAdmin: func(ctx context.Context, _ any, next gqlgraphql.Resolver) (any, error) {
	u := middleware.UserFrom(ctx)
	if u == nil {
		return nil, gqlError(CodeUnauthenticated, "Unauthenticated.", nil)
	}
	if !u.IsSuperAdmin() {
		return nil, gqlError(CodeForbidden, "Hanya Super Admin yang dapat membuka fitur ini.", nil)
	}
	return next(ctx)
},
```

## 5. Kegiatan: pendaftaran dengan kuota
- **Berkas:** `app/services/activity.go`.
- **Masalah:** dua warga menekan "Daftar" bersamaan pada kursi terakhir. Jika kuota dicek lalu ditulis tanpa pengaman, keduanya lolos.
- **Solusi:** semuanya di dalam satu **transaksi** dan baris kegiatan dikunci (`SELECT … FOR UPDATE`). Permintaan kedua menunggu sampai yang pertama selesai, lalu menghitung ulang dan melihat kuota sudah penuh.

```go
err := s.db.Transaction(func(tx *gorm.DB) error {
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&act, activityID).Error; err != nil {
		return ErrNotFound
	}
	if act.IsCancelled() { return support.Business("Kegiatan ini telah dibatalkan oleh penyelenggara.") }
	if act.IsPast()      { return support.Business("Kegiatan ini sudah lewat, pendaftaran ditutup.") }
	// ... cek sudah terdaftar ...
	var registered int64
	tx.Model(&models.ActivityRegistration{}).
		Where("activity_id = ? AND status = ?", act.ID, enums.RegistrationRegistered).Count(&registered)
	if int(registered) >= act.Quota {
		return support.Business("Kuota kegiatan sudah penuh.")
	}
	// ... simpan, atau hidupkan kembali pendaftaran yang pernah dibatalkan ...
})
```

**Batas klaim:** penguncian ini bekerja pada MySQL (InnoDB). Tes bersamaan memakai SQLite, sehingga belum membuktikan perilaku di MySQL.

Batas pembatalan 24 jam dihitung di model: `CancelDeadline() = StartsAt − 24 jam`, `CanCancel() = sekarang < CancelDeadline()`.

## 6. Bantuan sosial: formulir dinamis dan mesin status
- **Berkas:** `app/services/aid.go`, `app/models/models.go` (`AidProgram`, `FormField`), `app/enums/enums.go`.
- **Formulir dinamis:** definisi isian disimpan sebagai JSON di kolom `form_fields`. `validateAnswers` memeriksa jawaban warga terhadap definisi itu, dan `validateDocs` memeriksa dokumen wajib (jpg, jpeg, png, pdf). Menambah program baru tidak perlu mengubah kode.
- **Pengajuan:** pengajuan, berkas, dan riwayat disimpan dalam satu transaksi. Jika gagal, berkas yang sudah tertulis dihapus agar tidak ada berkas yatim. Batas unik `(user_id, aid_program_id)` menangkap dua permintaan yang berbalapan.
- **Mesin status:**

```go
if app.Status.IsFinal() {
	return nil, support.Business("Pengajuan yang sudah Disetujui atau Ditolak tidak dapat diubah lagi.")
}
// ... status harus salah satu AdminChoices ...
if status.RequiresReason() && clean == nil {
	return nil, support.Business("Alasan wajib diisi untuk status " + status.Label() + ".")
}
err = s.db.Transaction(func(tx *gorm.DB) error {
	if err := tx.Model(app).Updates(map[string]any{"status": status, "status_reason": clean}).Error; err != nil {
		return err
	}
	return addHistory(tx, app.ID, status, clean, &admin.ID)
})
// lalu: log admin + NotifyTargetExternal (WhatsApp, cadangan email)
```

Dokumen pengajuan disimpan di folder **privat** dan hanya bisa diunduh lewat REST dengan Bearer oleh pemohon dan admin.

## 7. GraphQL
- **Berkas:** `app/graphql/schema/schema.graphqls`, `gqlgen.yml`, `app/graphql/resolvers/schema.resolvers.go`, `app/graphql/server.go`.
- **Pendekatan schema-first:** skema ditulis dulu, lalu `bin/generate` (gqlgen) menghasilkan kerangka. Resolver hanya satu atau dua baris yang memanggil service:

```go
// pola resolver: ambil pengguna dari konteks, panggil service, kembalikan hasilnya
func (r *mutationResolver) ChangeApplicationStatus(ctx context.Context, applicationID string, status enums.ApplicationStatus, reason *string) (*models.AidApplication, error) {
	return r.S.Aid.ChangeStatus(actor(ctx), atoi(applicationID), status, reason)
}
```

- **Galat berkode:** galat service diterjemahkan menjadi `UNAUTHENTICATED`, `FORBIDDEN`, `NOT_FOUND`, `VALIDATION`, `BUSINESS_RULE`, `RATE_LIMITED`, atau `INTERNAL`. Galat tak dikenal tidak dibocorkan ke klien.
- **Unggah berkas:** scalar `Upload` (multipart) dipakai untuk foto, gambar berita, dan dokumen pengajuan.

## 8. REST kompatibel Flutter
- **Berkas:** `app/http/controllers/apiv1/`, `app/http/resources/resources.go`.
- Handler REST memanggil service yang sama dengan GraphQL. `resources.go` mengubah model menjadi JSON dengan nama kunci yang **dibaca oleh `models.dart` di Flutter**, sehingga aplikasi tidak perlu berubah. Galat validasi dikembalikan per kolom (422).

## 9. Pemberitahuan dan antrean pengiriman
- **Berkas:** `app/services/notification.go`, `delivery.go`, `senders.go`, `fcm.go`.
- **Tiga tingkat:** `Notify` (riwayat + FCM), `NotifyExternal` (+ WhatsApp, cadangan email), `Broadcast` (saluran siaran, default email).
- **Antrean:** pesan masuk tabel `deliveries`. Pekerja memprosesnya tiap 2 detik, memberi prioritas OTP, menunda email bila batas harian tercapai, dan memindahkan pesan ke saluran cadangan bila gagal. Pesan OTP yang sudah selesai diganti `[dihapus]`.
- **Pola Strategy:** `Sender` adalah interface dengan tiga implementasi: `LogSender` (pengembangan), `SMTPSender`, dan `GatewaySender`. `SMTPSender` membersihkan CR/LF dari header untuk mencegah *header injection*.
- **Batas gratis:** WhatsApp resmi tidak gratis. Konektor gateway generik tersedia tetapi belum diuji dengan penyedia nyata.

## 10. Panel admin web
- **Berkas:** `web/web.go`, `web/admin/index.html`, `app.js`, `app.css`, `charts.js`.
- **Tanpa framework dan tanpa build.** File statis dikemas ke dalam biner dengan `go:embed` dan dilayani di `/admin/`. Semua data diambil dari `/graphql`.
- **CSP ketat** dan elemen DOM dibuat lewat helper `h()` (tanpa `innerHTML`) untuk mencegah XSS.
- **Menu berbasis data.** Tabel `PAGES` memuat judul, grup, ikon, dan tingkat akses (`staff`, `full`, `super`). Menu dan routing hash dibangun dari tabel itu.
- **Tema** terang dan gelap lewat variabel CSS.

## 11. Grafik dashboard
- **Berkas:** `web/admin/charts.js`, `app/services/dashboard.go`, query `adminDashboard(range)`.
- **Alur data:** service menghitung KPI dan seri waktu dari database, panel memanggil `adminDashboard(range: 30)`, lalu `Charts.*` menggambar SVG. Tidak ada pustaka grafik.
- **Jenis grafik:** `line`, `donut`, `stacked`, `meters`, `spark`, `card`.
- **Donat** digambar dengan lingkaran SVG dan `stroke-dasharray`. Panjang tiap irisan = `nilai / total × keliling`, dan `stroke-dashoffset` bergeser sebesar jumlah irisan sebelumnya.

```js
const C = 2 * Math.PI * r;              // keliling lingkaran
const len = (p.value / total) * C;      // panjang irisan
const c = S('circle', { cx, cy, r, fill: 'none', stroke: p.color, 'stroke-width': th,
  'stroke-dasharray': `${Math.max(len - gap, 0.5)} ${C}`,
  'stroke-dashoffset': -acc,            // acc = panjang irisan-irisan sebelumnya
  transform: `rotate(-90 ${size/2} ${size/2})`, tabindex: 0 });
acc += len;
```

- **Aksesibilitas:** tiap irisan bisa difokus dengan keyboard dan menampilkan tooltip. Setiap grafik punya tombol **Tabel** untuk melihat angka mentahnya.

## 12. Kelola pengguna dan Kondisi Sistem (Super Admin)
- **Berkas:** `app/services/users.go`, `app/services/system.go`.
- **Pagar keselamatan di service:** tidak boleh mengubah peran, menonaktifkan, atau menghapus diri sendiri. Harus tersisa minimal satu Super Admin aktif. Ubah peran, nonaktif, dan reset sandi mencabut semua token pengguna itu.
- **Kondisi Sistem** menampilkan lingkungan, versi Go, driver database, waktu aktif, jumlah data, dan statistik pengiriman 30 hari **tanpa memuat kunci, sandi, atau token**.

## 13. Klien Flutter
- **Berkas:** `Frontend/desaku/lib/core/api_client.dart`, `app_state.dart`, `models.dart`.
- **`ApiClient`:** memakai paket `http`, menyimpan token di `flutter_secure_storage` (`TokenStore`), menyisipkan Bearer, dan memanggil `onUnauthorized` saat 401. Alamat server lewat `--dart-define=API_BASE_URL=...` (emulator Android memakai `10.0.2.2`).
- **State:** `AppState extends ChangeNotifier`, dipakai dengan `ListenableBuilder`. Model dibuat lewat `fromJson`.
- **Status integrasi:** login, daftar, profil dasar, dan berita sudah tersambung. Kegiatan, bantuan, lupa sandi, dan edit profil masih data contoh (`TODO(backend)`), dan OTP lupa sandi di sisi Flutter masih di-hardcode `123456`.

## 14. Docker dan penyebaran
- **Berkas:** `Dockerfile`, `docker-compose.yml`, `.env.example`, `bin/setup`.
- **Dockerfile** multi-stage: tahap build memakai Go dengan `CGO_ENABLED=0`, tahap akhir memakai image *distroless* berpengguna non-root dan healthcheck.
- **Compose:** `app` (read-only, `cap_drop: ALL`) dan `db` (MySQL 8.4, volume `db_data`). `phpmyadmin` hanya aktif dengan profil `tools`.
- **`bin/setup`** membuat `.env` dengan `APP_KEY` dan sandi database acak.
- **Belum teruji:** compose belum pernah dijalankan di mesin ini (daemon Docker macet), jadi koneksi MySQL belum terbukti.
