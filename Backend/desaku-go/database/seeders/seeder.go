// Package seeders mengisi data contoh. Hanya untuk development: kata sandi admin sengaja sederhana.
// Data sama dengan backend Laravel lama dan data dummy aplikasi Flutter.
package seeders

import (
	"encoding/base64"
	"errors"
	"fmt"
	"log"
	"math"
	"math/rand"
	"time"

	"desaku/app/enums"
	"desaku/app/models"
	"desaku/app/services"
	"desaku/app/support"

	"gorm.io/gorm"
)

func at(days, hour, minute int) time.Time {
	d := support.Now().AddDate(0, 0, days)
	return time.Date(d.Year(), d.Month(), d.Day(), hour, minute, 0, 0, support.Location)
}

func dateOnly(days int) time.Time {
	d := support.Now().AddDate(0, 0, days)
	return time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, support.Location)
}

// Run menjalankan seeder. production=true → ditolak.
func Run(db *gorm.DB, svc *services.Services, production bool) error {
	if production {
		return errors.New("seeder demo tidak boleh dijalankan di production")
	}
	var existing int64
	db.Model(&models.User{}).Count(&existing)
	if existing > 0 {
		return errors.New("database sudah berisi data; jalankan `artisan migrate:fresh --seed` untuk mengulang dari nol")
	}

	residentPass, err := services.HashPassword("demo1234")
	if err != nil {
		return err
	}
	hash := func(p string) string { h, _ := services.HashPassword(p); return h }
	must := func(err error) {
		if err != nil {
			panic(err)
		}
	}

	// ------------------------------------------------------------ admin
	mkStaff := func(name, email, pass string, role enums.UserRole) *models.User {
		u := &models.User{Name: name, Email: support.Ptr(email), Password: hash(pass), Role: role,
			VerificationStatus: enums.VerificationVerified}
		must(db.Create(u).Error)
		return u
	}
	mkStaff("Super Admin Sistem", "super@desaku.test", "super1234", enums.RoleSuperAdmin)
	admin := mkStaff("Admin Desa Sukamaju", "admin@desaku.test", "admin1234", enums.RoleAdmin)
	mkStaff("Admin Konten Sukamaju", "konten@desaku.test", "konten1234", enums.RoleContentAdmin)

	// ------------------------------------------------------------ warga
	now := support.Now()
	mkResident := func(name, nik, kk, phone string, status enums.VerificationStatus) *models.User {
		h := support.HashNIK(nik)
		u := &models.User{Name: name, NIK: nik, NIKHash: &h, KK: kk, Phone: support.Ptr(phone), Password: residentPass,
			Role: enums.RoleResident, VerificationStatus: status}
		if status == enums.VerificationVerified {
			u.VerifiedAt, u.VerifiedBy = &now, &admin.ID
		}
		must(db.Create(u).Error)
		return u
	}
	V, P := enums.VerificationVerified, enums.VerificationPending
	demo := mkResident("Azkiya Zahrul Umam", "3603010101900001", "3603010101900099", "81234567890", V)
	mkResident("Siti Aminah", "3603010202910002", "3603010202910088", "81211112222", V)
	mkResident("Budi Santoso", "3603010303920003", "3603010303920077", "81298765432", P) // untuk mencoba alur admin

	// warga pengisi agar jumlah peserta kegiatan sama dengan data contoh Flutter
	names := []string{"Ahmad", "Budi", "Citra", "Dewi", "Eka", "Fajar", "Gita", "Hadi", "Indah", "Joko", "Kartika", "Lukman", "Mira", "Nanda", "Oki", "Putri", "Rudi", "Sari", "Tono", "Umi", "Vina", "Wawan", "Yanti", "Zaki"}
	lasts := []string{"Santoso", "Wijaya", "Pratama", "Lestari", "Hidayat", "Saputra", "Rahayu", "Kurniawan", "Susanti", "Nugroho"}
	rng := rand.New(rand.NewSource(2026))
	fillers := make([]*models.User, 0, 70)
	for i := 1; i <= 70; i++ {
		fillers = append(fillers, mkResident(
			names[rng.Intn(len(names))]+" "+lasts[rng.Intn(len(lasts))],
			fmt.Sprintf("36030199%08d", i), fmt.Sprintf("3603019900%06d", i), fmt.Sprintf("8139%07d", i), V))
	}

	// ------------------------------------------------------------ kegiatan
	type actDef struct {
		title, desc, loc, org, cat string
		start                      time.Time
		quota, count               int
	}
	defs := []actDef{
		{"Posyandu Balita Melati II", "Penimbangan balita, pemberian vitamin A, imunisasi dasar, dan konsultasi gizi bersama bidan desa. Bawa buku KIA dan kartu menuju sehat (KMS).", "Balai Dusun 2", "Kader Posyandu & Puskesmas", "Kesehatan", at(4, 8, 0), 60, 32},
		{"Kerja Bakti Saluran Irigasi", "Pembersihan saluran irigasi menjelang musim tanam bersama Dinas Pertanian. Warga diminta membawa cangkul, sabit, dan sarung tangan.", "Saluran Irigasi Blok Barat", "Pemerintah Desa Sukamaju", "Gotong Royong", at(9, 7, 0), 100, 41},
		{"Penyuluhan Pertanian Organik", "Pelatihan pembuatan pupuk organik dari limbah rumah tangga untuk petani dan kelompok tani.", "Aula Kantor Desa", "Dinas Pertanian Kab. Tangerang", "Pertanian", at(14, 9, 0), 40, 40},
		{"Senam Lansia Sehat", "Senam ringan dan cek tekanan darah gratis bagi warga lanjut usia.", "Lapangan Desa", "Karang Werda", "Kesehatan", now.Add(10 * time.Hour), 50, 18},
		{"Musyawarah Desa Perencanaan Pembangunan", "Pembahasan usulan pembangunan desa tahun anggaran mendatang. Kehadiran warga sangat diharapkan.", "Aula Kantor Desa", "BPD Sukamaju", "Musyawarah", at(-6, 19, 0), 80, 66},
	}
	activities := make([]*models.Activity, 0, len(defs))
	for _, d := range defs {
		a := &models.Activity{Title: d.title, Description: d.desc, StartsAt: d.start, Location: d.loc, Organizer: d.org,
			Quota: d.quota, Category: d.cat, Status: enums.ActivityPublished, CreatedBy: &admin.ID}
		must(db.Create(a).Error)
		regs := make([]models.ActivityRegistration, 0, d.count)
		for _, u := range fillers[:d.count] {
			regs = append(regs, models.ActivityRegistration{UserID: u.ID, ActivityID: a.ID,
				Status: enums.RegistrationRegistered, RegisteredAt: now.AddDate(0, 0, -2)})
		}
		must(db.CreateInBatches(regs, 50).Error)
		activities = append(activities, a)
	}

	// ------------------------------------------------------------ program bantuan
	str := func(s string) *string { return &s }
	p1 := &models.AidProgram{
		Name:        "Bantuan Ibu Hamil & Menyusui",
		Description: "Bantuan gizi dan pendampingan kesehatan bagi ibu hamil dan ibu menyusui dari keluarga kurang mampu.",
		Icon:        "pregnant_woman",
		Requirements: []string{"Warga Desa Sukamaju yang telah terverifikasi", "Sedang hamil atau menyusui bayi usia di bawah 2 tahun",
			"Terdaftar di Posyandu atau Puskesmas setempat", "Berasal dari keluarga kurang mampu"},
		FormFields: []models.FormField{
			{Key: "kondisi", Label: "Kondisi Saat Ini", Kind: enums.KindChoice, Options: []string{"Hamil", "Menyusui"}},
			{Key: "usia", Label: "Usia Kehamilan / Usia Bayi", Kind: enums.KindText, Hint: str("Contoh: 20 minggu atau 8 bulan")},
			{Key: "anak", Label: "Jumlah Anak", Kind: enums.KindNumber, Hint: str("Contoh: 2")},
			{Key: "faskes", Label: "Posyandu / Puskesmas Tempat Terdaftar", Kind: enums.KindText, Hint: str("Contoh: Posyandu Melati II")},
		},
		RequiredDocuments: []string{"Foto KTP", "Foto Kartu Keluarga", "Buku KIA / Surat Keterangan Bidan"},
		PeriodStart:       dateOnly(-20), PeriodEnd: dateOnly(25), IsActive: true,
	}
	p2 := &models.AidProgram{
		Name:        "BLT Dana Desa",
		Description: "Bantuan Langsung Tunai bagi keluarga miskin yang kehilangan mata pencaharian atau berpenghasilan rendah.",
		Icon:        "payments",
		Requirements: []string{"Warga Desa Sukamaju yang telah terverifikasi", "Keluarga miskin atau kehilangan mata pencaharian",
			"Belum menerima bantuan sosial lain (PKH/BPNT)", "Tidak berstatus ASN, TNI, atau Polri"},
		FormFields: []models.FormField{
			{Key: "pekerjaan", Label: "Pekerjaan Kepala Keluarga", Kind: enums.KindText, Hint: str("Contoh: Buruh tani")},
			{Key: "penghasilan", Label: "Penghasilan per Bulan (Rp)", Kind: enums.KindNumber, Hint: str("Contoh: 1200000")},
			{Key: "tanggungan", Label: "Jumlah Tanggungan Keluarga", Kind: enums.KindNumber, Hint: str("Contoh: 4")},
			{Key: "alasan", Label: "Alasan Mengajukan", Kind: enums.KindMultiline, Hint: str("Jelaskan kondisi keluarga Anda")},
		},
		RequiredDocuments: []string{"Foto KTP", "Foto Kartu Keluarga", "Foto Rumah Tampak Depan"},
		PeriodStart:       dateOnly(-15), PeriodEnd: dateOnly(5), IsActive: true,
	}
	p3 := &models.AidProgram{
		Name: "Bantuan Rehabilitasi Rumah", Description: "Bantuan perbaikan rumah tidak layak huni bagi warga kurang mampu.",
		Icon: "home_repair_service",
		Requirements: []string{"Warga Desa Sukamaju yang telah terverifikasi", "Memiliki rumah sendiri dengan kondisi tidak layak huni",
			"Memiliki bukti kepemilikan tanah atau surat keterangan desa"},
		FormFields:        []models.FormField{{Key: "kerusakan", Label: "Bagian Rumah yang Rusak", Kind: enums.KindMultiline, Hint: str("Atap, dinding, lantai, dll.")}},
		RequiredDocuments: []string{"Foto KTP", "Foto Kondisi Rumah"},
		PeriodStart:       dateOnly(40), PeriodEnd: dateOnly(70), IsActive: true,
	}
	for _, p := range []*models.AidProgram{p1, p2, p3} {
		must(db.Create(p).Error)
	}

	// pengajuan contoh akun demo: BLT, status Perlu Perbaikan
	reason := "Foto Kartu Keluarga buram dan sebagian data tidak terbaca. Mohon unggah ulang foto yang lebih jelas."
	app := &models.AidApplication{UserID: demo.ID, AidProgramID: p2.ID,
		Data:   map[string]string{"pekerjaan": "Buruh tani", "penghasilan": "1200000", "tanggungan": "4", "alasan": "Penghasilan menurun sejak musim kemarau."},
		Status: enums.AppNeedsFix, StatusReason: &reason, SubmittedAt: at(-6, 9, 0)}
	must(db.Create(app).Error)
	png, _ := base64.StdEncoding.DecodeString("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==")
	for _, d := range []struct{ label, file string }{{"Foto KTP", "ktp.png"}, {"Foto Kartu Keluarga", "kk.png"}, {"Foto Rumah Tampak Depan", "rumah.png"}} {
		rel := fmt.Sprintf("documents/%d/%s", app.ID, d.file)
		must(svc.Storage.PutRaw("private", rel, png))
		must(db.Create(&models.ApplicationDocument{AidApplicationID: app.ID, Label: d.label, OriginalName: d.file,
			Path: rel, Mime: "image/png", Size: len(png)}).Error)
	}
	for _, h := range []struct {
		st     enums.ApplicationStatus
		t      time.Time
		reason *string
		by     *int
	}{
		{enums.AppSent, at(-6, 9, 0), nil, nil},
		{enums.AppVerifying, at(-5, 10, 0), nil, &admin.ID},
		{enums.AppNeedsFix, at(-3, 14, 0), &reason, &admin.ID},
	} {
		must(db.Create(&models.ApplicationStatusHistory{AidApplicationID: app.ID, Status: h.st, Reason: h.reason,
			ChangedBy: h.by, CreatedAt: h.t}).Error)
	}

	// ------------------------------------------------------------ berita
	newsDefs := []struct {
		title string
		cat   enums.NewsCategory
		date  time.Time
		body  string
	}{
		{"Pendaftaran BLT Dana Desa Dibuka Hingga Akhir Pekan", enums.NewsPengumuman, at(-2, 8, 0),
			"Pemerintah Desa Sukamaju membuka pendaftaran penerima BLT Dana Desa melalui aplikasi DesaKu.\n\nWarga yang telah terverifikasi dapat mengajukan permohonan dengan melampirkan foto KTP, Kartu Keluarga, dan foto rumah.\n\nPerlu diingat: pengajuan bersifat permohonan. Penetapan penerima bantuan ditentukan oleh pemerintah desa sesuai ketentuan yang berlaku."},
		{"Warga Kerja Bakti Bersihkan Saluran Irigasi bersama Dinas Pertanian", enums.NewsBerita, at(-4, 10, 0),
			"Ratusan warga Desa Sukamaju bergotong royong membersihkan saluran irigasi untuk menyambut musim tanam.\n\nKegiatan ini didampingi Dinas Pertanian Kabupaten Tangerang dan akan dilanjutkan pada blok barat pekan depan."},
		{"Jadwal Imunisasi Balita Bulan Ini", enums.NewsBerita, at(-7, 9, 0),
			"Imunisasi dasar lengkap untuk balita dilaksanakan di seluruh Posyandu desa.\n\nOrang tua diminta membawa buku KIA. Pendaftaran dapat dilakukan melalui menu Kegiatan."},
		{"Pembayaran PBB Dapat Dilakukan di Kantor Desa", enums.NewsPengumuman, at(-10, 8, 0),
			"Warga dapat membayar PBB di Kantor Desa pada jam layanan Senin–Jumat pukul 08.00–15.00 WIB."},
	}
	news := make([]*models.News, 0, len(newsDefs))
	for _, n := range newsDefs {
		m := &models.News{Title: n.title, Category: n.cat, PublishedAt: n.date, Body: n.body, AuthorID: &admin.ID}
		must(db.Create(m).Error)
		news = append(news, m)
	}

	// ------------------------------------------------------------ notifikasi akun demo
	for _, n := range []struct {
		t           enums.NotifType
		title, body string
		target      int
		time        time.Time
	}{
		{enums.NotifAid, "Perbaikan diperlukan pada pengajuan BLT", "Foto Kartu Keluarga buram. Mohon unggah ulang dokumen Anda.", app.ID, at(-3, 14, 0)},
		{enums.NotifActivity, "Kegiatan baru: Posyandu Balita Melati II", "Pendaftaran dibuka. Segera daftar sebelum kuota penuh.", activities[0].ID, at(-1, 8, 0)},
		{enums.NotifNews, "Pengumuman: Pendaftaran BLT Dana Desa", "Pendaftaran dibuka hingga akhir pekan.", news[0].ID, at(-2, 8, 0)},
	} {
		id := fmt.Sprint(n.target)
		must(db.Create(&models.Notification{ID: support.UUID(), UserID: demo.ID, Type: n.t, Title: n.title,
			Body: n.body, TargetID: &id, CreatedAt: n.time}).Error)
	}

	seedHistory(db, admin, fillers, p1, p2, residentPass)

	log.Println("Akun demo: warga NIK 3603010101900001 / demo1234 | super admin super@desaku.test / super1234 | admin admin@desaku.test / admin1234 | admin konten konten@desaku.test / konten1234")
	return nil
}

// seedHistory = riwayat contoh agar grafik dashboard bermakna: pendaftaran warga tersebar 60 hari,
// antrean verifikasi, dan pengajuan bantuan berbagai status. Memakai seed tetap agar hasilnya sama.
func seedHistory(db *gorm.DB, admin *models.User, fillers []*models.User, p1, p2 *models.AidProgram, residentPass string) {
	rng := rand.New(rand.NewSource(2026))
	pick := func(a []string) string { return a[rng.Intn(len(a))] }
	between := func(a, b int) int { return a + rng.Intn(b-a+1) }
	when := func(daysAgo int) time.Time {
		d := support.Now().AddDate(0, 0, -daysAgo)
		return time.Date(d.Year(), d.Month(), d.Day(), between(7, 20), between(0, 59), 0, 0, support.Location)
	}
	must := func(err error) {
		if err != nil {
			panic(err)
		}
	}

	// 1) warga pengisi mendaftar tersebar 60 hari terakhir, lebih ramai belakangan
	for _, u := range fillers {
		t := when(int(math.Round(60 * math.Pow(rng.Float64(), 1.6))))
		must(db.Model(&models.User{}).Where("id = ?", u.ID).UpdateColumns(map[string]any{"created_at": t, "updated_at": t}).Error)
	}

	// 2) antrean verifikasi dan penolakan
	names := []string{"Rina Marlina", "Dedi Kurniawan", "Sri Wahyuni", "Agus Setiawan", "Lilis Suryani", "Tono Hartono", "Yuni Astuti",
		"Hendra Gunawan", "Maya Puspita", "Joko Prasetyo", "Nurhayati", "Bambang Susilo", "Fitri Handayani", "Eko Saputra"}
	for i, name := range names {
		pending := i < 9
		status, rej := enums.VerificationPending, (*string)(nil)
		var by *int
		daysAgo := between(0, 9)
		if !pending {
			status = enums.VerificationRejected
			rej = support.Ptr(pick([]string{"Nomor KK tidak sesuai data desa.", "NIK tidak ditemukan pada data kependudukan desa."}))
			by = &admin.ID
			daysAgo = between(8, 40)
		}
		nik := fmt.Sprintf("36030188%08d", i+1)
		h := support.HashNIK(nik)
		t := when(daysAgo)
		must(db.Create(&models.User{Name: name, NIK: nik, NIKHash: &h, KK: fmt.Sprintf("3603018800%06d", i+1),
			Phone: support.Ptr(fmt.Sprintf("8157%07d", i+1)), Password: residentPass, Role: enums.RoleResident,
			VerificationStatus: status, RejectReason: rej, VerifiedBy: by, CreatedAt: t, UpdatedAt: t}).Error)
	}

	// 3) pengajuan bantuan berbagai status, tersebar 45 hari
	plan := []string{}
	for _, x := range []struct {
		s string
		n int
	}{{"approved", 9}, {"rejected", 3}, {"needs_fix", 4}, {"sent", 6}, {"verifying", 4}} {
		for i := 0; i < x.n; i++ {
			plan = append(plan, x.s)
		}
	}
	rng.Shuffle(len(plan), func(i, j int) { plan[i], plan[j] = plan[j], plan[i] })
	ids := make([]int, len(fillers))
	for i, u := range fillers {
		ids[i] = u.ID
	}
	rng.Shuffle(len(ids), func(i, j int) { ids[i], ids[j] = ids[j], ids[i] })
	reasons := map[string][]string{
		"needs_fix": {"Foto Kartu Keluarga buram, mohon unggah ulang.", "Dokumen KTP terpotong, mohon difoto ulang utuh.", "Surat keterangan belum ditandatangani."},
		"rejected":  {"Sudah menerima bantuan sosial lain (PKH).", "Penghasilan melebihi batas yang ditetapkan program.", "Tidak memenuhi syarat domisili."},
	}

	for i, st := range plan {
		prog := p2
		if i%2 == 0 {
			prog = p1
		}
		var ago int
		switch st {
		case "approved", "rejected":
			ago = between(10, 45)
		case "needs_fix":
			ago = between(4, 14)
		case "verifying":
			ago = between(3, 12)
		default:
			ago = between(0, 8)
		}
		submitted := when(ago)
		var data map[string]string
		if prog.ID == p1.ID {
			data = map[string]string{"kondisi": pick([]string{"Hamil", "Menyusui"}),
				"usia": pick([]string{"12 minggu", "20 minggu", "28 minggu", "4 bulan", "8 bulan"}),
				"anak": fmt.Sprint(between(0, 3)), "faskes": pick([]string{"Posyandu Melati II", "Puskesmas Sukamaju", "Posyandu Mawar I"})}
		} else {
			data = map[string]string{"pekerjaan": pick([]string{"Buruh tani", "Pedagang kecil", "Buruh bangunan", "Pengemudi ojek"}),
				"penghasilan": fmt.Sprint(between(6, 18) * 100000), "tanggungan": fmt.Sprint(between(2, 6)),
				"alasan": pick([]string{"Penghasilan menurun sejak musim kemarau.", "Kehilangan pekerjaan tetap.", "Banyak tanggungan keluarga."})}
		}
		var rsn *string
		if r, ok := reasons[st]; ok {
			rsn = &r[0]
		}
		app := &models.AidApplication{UserID: ids[i], AidProgramID: prog.ID, Data: data,
			Status: enums.ApplicationStatus(st), StatusReason: rsn, SubmittedAt: submitted, CreatedAt: submitted, UpdatedAt: submitted}
		must(db.Create(app).Error)

		type step struct {
			st enums.ApplicationStatus
			t  time.Time
			r  *string
			by *int
		}
		steps := []step{{enums.AppSent, submitted, nil, nil}}
		if st != "sent" {
			steps = append(steps, step{enums.AppVerifying, submitted.AddDate(0, 0, 1), nil, &admin.ID})
		}
		if st == "approved" || st == "rejected" || st == "needs_fix" {
			final := submitted.AddDate(0, 0, between(2, 4))
			if final.After(support.Now()) {
				final = support.Now()
			}
			steps = append(steps, step{enums.ApplicationStatus(st), final, rsn, &admin.ID})
		}
		for _, s := range steps {
			must(db.Create(&models.ApplicationStatusHistory{AidApplicationID: app.ID, Status: s.st, Reason: s.r,
				ChangedBy: s.by, CreatedAt: s.t}).Error)
		}
		must(db.Model(&models.AidApplication{}).Where("id = ?", app.ID).UpdateColumn("updated_at", steps[len(steps)-1].t).Error)
	}
}
