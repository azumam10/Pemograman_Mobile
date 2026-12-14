# 05. Skenario Pengujian (Black Box)

Skenario disusun dari aturan bisnis di kode. Kolom **Tes otomatis** menunjuk fungsi tes di `tests/` yang memeriksa skenario itu. Tes otomatis memanggil API sungguhan lewat `httptest` pada **SQLite**, jadi ini hasil nyata, bukan tebakan. Skenario tanpa tes otomatis ditandai **belum diuji** dan perlu dijalankan manual.

**Cara menjalankan semua tes otomatis:** `cd Backend/desaku-go && bin/test`. Hasil terakhir yang tercatat: 54 fungsi tes lulus.

Legenda hasil: ✔ lulus (tes otomatis) · ◻ belum diuji · ⚠ diuji hanya di SQLite.

## A. Akun dan autentikasi

| ID | Skenario | Masukan | Hasil yang diharapkan | Tes otomatis | Hasil |
|---|---|---|---|---|---|
| A-01 | Daftar akun valid | nama, NIK 16 digit, KK, HP, sandi ≥ 8 | Akun dibuat berstatus `PENDING`, NIK tersimpan terenkripsi, token terbit | `TestRegisterCreatesPendingResidentWithEncryptedNIK` | ✔ |
| A-02 | Daftar dengan NIK atau HP yang sudah ada | NIK atau HP ganda | Ditolak dengan pesan per kolom | `TestDuplicateNikAndPhoneAreRejected` | ✔ |
| A-03 | Login dengan NIK atau HP | Identitas + sandi benar | Berhasil, token terbit | `TestLoginByNikOrPhoneAndRejectWrongPasswordAndAdmin` | ✔ |
| A-04 | Login sandi salah | Sandi salah | 401, pesan sama untuk NIK salah atau sandi salah | `TestLoginByNikOrPhoneAndRejectWrongPasswordAndAdmin` | ✔ |
| A-05 | Pegawai login lewat pintu warga | Email admin di `login` | Ditolak. Pegawai memakai `adminLogin` | `TestLoginByNikOrPhoneAndRejectWrongPasswordAndAdmin`, `TestGraphQLAdminLoginOnlyForStaff` | ✔ |
| A-06 | Login berulang cepat | 6 percobaan dalam semenit | Percobaan ke-6 ditolak (429) | `TestLoginIsRateLimited`, `TestGraphQLRegisterLoginAndSharedRateLimit` | ✔ |
| A-07 | Pembatas laju dipakai bersama REST dan GraphQL | Campuran dua jalur | Batas tetap satu, tidak bisa dilewati lewat GraphQL | `TestGraphQLRegisterLoginAndSharedRateLimit` | ✔ |
| A-08 | Akses tanpa token | Endpoint terlindung tanpa Bearer | 401 | `TestEndpointsRequireTokenAndLogoutRevokes` | ✔ |
| A-09 | Logout mencabut token | Logout lalu pakai token lama | 401 | `TestEndpointsRequireTokenAndLogoutRevokes` | ✔ |
| A-10 | Lupa sandi lalu reset | HP terdaftar, kode benar | Sandi berubah, semua sesi lama dicabut | `TestForgotAndResetPassword` | ✔ |
| A-11 | Kode OTP salah atau habis | Kode salah, kedaluwarsa (5 menit), atau ≥ 5 percobaan | "Kode OTP tidak valid atau sudah kedaluwarsa" / "Kode OTP salah" | `TestForgotAndResetPassword` (sebagian) | ✔ sebagian |
| A-12 | Lupa sandi untuk nomor tak terdaftar | HP tidak ada | Respons sama, tidak ada pesan terkirim | `TestOTPNomorTidakTerdaftarTidakMengirimApaPun` | ✔ |
| A-13 | Akun nonaktif tidak bisa masuk | Login akun yang dinonaktifkan | Ditolak (403), sesi lama dicabut | `TestNonaktifkanAkunMencabutSesiDanBlokirLogin` | ✔ |

## B. Hak akses per peran

| ID | Skenario | Hasil yang diharapkan | Tes otomatis | Hasil |
|---|---|---|---|---|
| B-01 | Query GraphQL tanpa login | Kode galat `UNAUTHENTICATED` | `TestGraphQLRequiresAuthAndReturnsErrorCodes` | ✔ |
| B-02 | Warga membuka fitur admin | `FORBIDDEN` | `TestGraphQLRoleGuards` | ✔ |
| B-03 | Admin Konten membuka fitur Admin Penuh | Ditolak | `TestAdminKontenTidakBisaMembukaFiturAdminPenuh` | ✔ |
| B-04 | Admin Penuh membuka menu Pengguna | Ditolak (khusus Super Admin) | `TestAdminPenuhBukanSuperAdminTidakBisaKelolaPengguna` | ✔ |
| B-05 | Super Admin mewarisi hak Admin Penuh | Boleh | `TestSuperAdminMewarisiHakAdminPenuh` | ✔ |
| B-06 | Warga belum terverifikasi daftar kegiatan | 403 "belum diverifikasi" | `TestUnverifiedResidentCannotRegisterForActivity` | ✔ |
| B-07 | Admin membuka dokumen pemohon | Boleh. Admin Konten tidak boleh | `TestAdminBisaMembukaDokumenPemohonTapiAdminKontenTidak` | ✔ |
| B-08 | Panel admin disajikan dengan CSP ketat | Header CSP ada | `TestPanelAdminDilayaniDenganCSPKetat` | ✔ |
| B-09 | Semua query yang dipakai panel valid terhadap skema | Tidak ada query rusak | `TestSemuaQueryPanelValidTerhadapSkema` | ✔ |

## C. Verifikasi warga

| ID | Skenario | Hasil yang diharapkan | Tes otomatis | Hasil |
|---|---|---|---|---|
| C-01 | Admin menyetujui warga | Status `VERIFIED`, warga dinotifikasi, tercatat di log | `TestGraphQLApproveRejectResidentNotifiesAndLogs` | ✔ |
| C-02 | Admin menolak warga dengan alasan | Status `REJECTED`, alasan tersimpan | `TestGraphQLApproveRejectResidentNotifiesAndLogs` | ✔ |
| C-03 | Menolak tanpa alasan | Ditolak | | ◻ |

## D. Kegiatan

| ID | Skenario | Hasil yang diharapkan | Tes otomatis | Hasil |
|---|---|---|---|---|
| D-01 | Daftar kegiatan (aturan umum: dibatalkan, lewat, ganda, penuh) | Pesan galat sesuai aturan | `TestActivityRegistrationRules` | ✔ |
| D-02 | Batal sampai 24 jam sebelum mulai, lalu daftar lagi | Batal berhasil, daftar ulang berhasil. Lewat batas: "Batas waktu pembatalan telah lewat." | `TestCancelOnlyUntil24HoursBeforeStartAndCanReRegister` | ✔ |
| D-03 | Pendaftaran serentak pada kuota terakhir | Jumlah terdaftar tidak pernah melebihi kuota | `TestConcurrentRegistrationNeverExceedsQuota` | ⚠ |
| D-04 | Kegiatan baru memberi tahu warga terverifikasi saja | Hanya warga `VERIFIED` yang menerima | `TestGraphQLNewActivityNotifiesVerifiedResidentsOnly` | ✔ |
| D-05 | Mengubah kuota di bawah jumlah pendaftar | Ditolak | | ◻ |
| D-06 | Menghapus kegiatan yang sudah punya pendaftar | Ditolak, gunakan pembatalan | | ◻ |

> **D-03 belum membuktikan penguncian di MySQL.** SQLite menulis berurutan, sehingga tes lulus walau tanpa kunci baris. Jalankan ulang di MySQL sebelum mengklaimnya aman.

## E. Bantuan sosial

| ID | Skenario | Hasil yang diharapkan | Tes otomatis | Hasil |
|---|---|---|---|---|
| E-01 | Ajukan bantuan lengkap | Pengajuan `SENT`, dokumen dan riwayat tersimpan | `TestSubmitStoresApplicationDocumentsAndHistory` | ✔ |
| E-02 | Unggah multipart lewat GraphQL | Berhasil | `TestGraphQLMultipartUploadSubmitApplication` | ✔ |
| E-03 | Validasi formulir, pengajuan ganda, periode ditutup | Galat per kolom / pesan aturan | `TestSubmitValidationDoubleAndClosedPeriod` | ✔ |
| E-04 | Kirim ulang hanya saat `NEEDS_FIX` | Berhasil. Dokumen lama tetap bila tidak diganti | `TestResubmitAllowedOnlyWhenNeedsFixAndKeepsOldDocuments` | ✔ |
| E-05 | Alur status oleh admin | Alasan wajib untuk Perlu Perbaikan dan Ditolak. Status final tidak bisa diubah | `TestGraphQLApplicationStatusWorkflow` | ✔ |
| E-06 | Validasi masukan program, hapus program | Galat sesuai. Program berpengajuan tidak bisa dihapus | `TestGraphQLProgramInputValidationAndDelete` | ✔ |
| E-07 | Unggah berkas berformat salah (misalnya `.exe`) | "harus berformat: jpg, jpeg, png, pdf" | | ◻ |
| E-08 | Status bantuan dikirim ke WhatsApp, lalu email bila WhatsApp dimatikan | Saluran sesuai preferensi | `TestStatusBantuanDikirimKeWhatsAppLaluEmailBilaOptOut` | ✔ |

## F. Notifikasi dan pengiriman

| ID | Skenario | Hasil yang diharapkan | Tes otomatis | Hasil |
|---|---|---|---|---|
| F-01 | Alur notifikasi: daftar, jumlah belum dibaca, tandai dibaca | Sesuai | `TestNotificationsFlow` | ✔ |
| F-02 | OTP dikirim lewat WhatsApp dan isinya tidak menetap di DB | Terkirim, isi diganti `[dihapus]` | `TestOTPDikirimLewatWhatsAppDanKodeTidakMenetapDiDatabase` | ✔ |
| F-03 | WhatsApp gagal, cadangan email | Email terkirim | `TestOTPCadanganEmailBilaWhatsAppGagal` | ✔ |
| F-04 | Email belum dikonfirmasi tidak dipakai | Tidak dikirim ke email itu | `TestEmailBelumTerverifikasiTidakDipakai` | ✔ |
| F-05 | Konfirmasi email dengan kode | Aktif setelah kode benar | `TestVerifikasiEmailKontak` | ✔ |
| F-06 | Batas permintaan kode per jam | Permintaan berlebih ditolak | `TestBatasKodePerJamMelindungiNomorWarga` | ✔ |
| F-07 | Batas email harian | Sisanya ditunda, tidak dibuang | `TestBatasEmailHarianMenundaSisanyaBukanMembuang` | ✔ |
| F-08 | Siaran kegiatan lewat saluran siaran, bukan WhatsApp | Sesuai konfigurasi | `TestSiaranKegiatanHanyaLewatSalurannSiaranDanBukanWhatsApp` | ✔ |
| F-09 | Pengumuman disiarkan, berita biasa tidak | Sesuai | `TestGraphQLAnnouncementBroadcastsButNewsDoesNot` | ✔ |
| F-10 | Penyisipan header lewat SMTP | Ditolak | `TestSMTPMenolakInjeksiHeader` | ✔ |
| F-11 | Gateway WhatsApp | Permintaan HTTP dibentuk benar | `TestGatewayWhatsApp` | ✔ (pengirim palsu) |
| F-12 | Tujuan disamarkan di panel | Tampil tersamar | `TestMaskRecipient`, `TestGraphQLEmailKontakDanAntreanAdmin` | ✔ |
| F-13 | Pengiriman ke penyedia email atau WhatsApp sungguhan | Pesan sampai | | ◻ |
| F-14 | Push FCM ke perangkat | Notifikasi tampil | | ◻ |

## G. Pengelolaan pengguna (Super Admin)

| ID | Skenario | Hasil yang diharapkan | Tes otomatis | Hasil |
|---|---|---|---|---|
| G-01 | Ubah peran mencabut sesi. Tidak bisa ubah diri sendiri | Sesuai | `TestUbahPeranMencabutSesiDanTidakBisaUbahDiriSendiri` | ✔ |
| G-02 | Nonaktifkan akun | Sesi dicabut, login diblokir | `TestNonaktifkanAkunMencabutSesiDanBlokirLogin` | ✔ |
| G-03 | Warga bisa dinonaktifkan tetapi tidak dihapus atau diubah perannya | Sesuai | `TestWargaDapatDinonaktifkanTetapTidakDihapusAtauDiubahPeran` | ✔ |
| G-04 | Reset sandi mencabut sesi | Sesuai | `TestResetSandiMencabutSesi` | ✔ |
| G-05 | Selalu tersisa satu Super Admin aktif | Penghapusan, nonaktif, atau turun peran yang terakhir ditolak | `TestSelaluSisaSatuSuperAdminAktif` | ✔ |
| G-06 | Super Admin tidak bisa menghapus diri sendiri | Ditolak | `TestGraphQLAdminUsersCannotDeleteSelf` | ✔ |
| G-07 | Daftar pengguna: filter dan urutan pegawai di atas warga | Sesuai | `TestDaftarPenggunaFilterDanSystemInfo`, `TestDaftarPenggunaMenaruhPegawaiDiAtasWarga` | ✔ |

## H. Dashboard dan profil

| ID | Skenario | Hasil yang diharapkan | Tes otomatis | Hasil |
|---|---|---|---|---|
| H-01 | Dashboard penuh untuk Admin Penuh, terbatas untuk Admin Konten | `full` benar / salah | `TestGraphQLDashboardForFullAndContentAdmin` | ✔ |
| H-02 | Berita terbaru terisi untuk semua peran | Terisi | `TestDashboardBeritaTerbaruTerisiUntukSemuaPeran` | ✔ |
| H-03 | Ubah foto profil dan nomor HP | Tersimpan | `TestProfilePhotoAndPhoneUpdate` | ✔ |
| H-04 | Tampilan grafik di browser (garis, donat, tooltip, tombol Tabel) | Tampil benar, bisa diklik | | ◻ (hanya tangkapan layar headless) |
| H-05 | Tampilan panel di layar ponsel | Tata letak responsif | | ◻ |

## Ringkasan

| Kelompok | Skenario | Dicakup tes otomatis | Belum diuji |
|---|---|---|---|
| A. Akun dan autentikasi | 13 | 13 | 0 |
| B. Hak akses | 9 | 9 | 0 |
| C. Verifikasi warga | 3 | 2 | 1 |
| D. Kegiatan | 6 | 4 | 2 |
| E. Bantuan sosial | 8 | 7 | 1 |
| F. Notifikasi dan pengiriman | 14 | 12 | 2 |
| G. Pengguna | 7 | 7 | 0 |
| H. Dashboard dan profil | 5 | 3 | 2 |
| **Total** | **65** | **57** | **8** |

Skenario yang belum diuji sebaiknya dijalankan manual dan dicatat hasilnya sebelum dilaporkan sebagai lulus. Yang paling penting: **D-03 di MySQL**, **F-13 dan F-14** (penyedia sungguhan), dan **H-04, H-05** (tampilan).
