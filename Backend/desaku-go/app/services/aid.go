package services

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"desaku/app/enums"
	"desaku/app/models"
	"desaku/app/support"

	"gorm.io/gorm"
)

type AidService struct {
	db      *gorm.DB
	storage *Storage
	logs    *LogService
	notify  *NotificationService
}

// ================================================================ Program bantuan

// mineMap = program_id → id pengajuan milik pengguna (agar layar tahu harus ke form atau ke detail).
func (s *AidService) mineMap(userID int) map[int]int {
	out := map[int]int{}
	if userID == 0 {
		return out
	}
	var apps []models.AidApplication
	s.db.Select("id", "aid_program_id").Where("user_id = ?", userID).Find(&apps)
	for _, a := range apps {
		out[a.AidProgramID] = a.ID
	}
	return out
}

func (s *AidService) ListPrograms(userID int) ([]models.AidProgram, error) {
	var items []models.AidProgram
	if err := s.db.Where("is_active = ?", true).Order("period_start ASC").Find(&items).Error; err != nil {
		return nil, err
	}
	mine := s.mineMap(userID)
	for i := range items {
		if id, ok := mine[items[i].ID]; ok {
			items[i].MyApplicationID = support.Ptr(id)
		}
	}
	return items, nil
}

// GetProgram: hanya program aktif yang terlihat warga.
func (s *AidService) GetProgram(userID, id int) (*models.AidProgram, error) {
	var p models.AidProgram
	if err := s.db.First(&p, id).Error; err != nil || !p.IsActive {
		return nil, ErrNotFound
	}
	if appID, ok := s.mineMap(userID)[p.ID]; ok {
		p.MyApplicationID = support.Ptr(appID)
	}
	return &p, nil
}

// ---- admin

type ProgramInput struct {
	Name, Description, Icon    string
	Requirements, RequiredDocs []string
	FormFields                 []models.FormField
	PeriodStart, PeriodEnd     time.Time
	IsActive                   bool
}

var fieldKeyRe = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

func cleanLines(in []string) []string {
	out := []string{}
	for _, l := range in {
		if l = strings.TrimSpace(l); l != "" {
			out = append(out, l)
		}
	}
	return out
}

func (s *AidService) validateProgram(in *ProgramInput) error {
	v := support.NewValidator()
	if v.Required("name", "Nama program", in.Name) {
		v.MaxLen("name", "Nama program", in.Name, 150)
	}
	if v.Required("description", "Deskripsi", in.Description) {
		v.MaxLen("description", "Deskripsi", in.Description, 3000)
	}
	if v.Required("icon", "Ikon", in.Icon) {
		v.MaxLen("icon", "Ikon", in.Icon, 60)
	}
	in.Requirements = cleanLines(in.Requirements)
	in.RequiredDocs = cleanLines(in.RequiredDocs)
	if len(in.Requirements) == 0 {
		v.Add("requirements", "Persyaratan wajib diisi.")
	}
	if len(in.RequiredDocs) == 0 {
		v.Add("required_documents", "Dokumen wajib harus diisi.")
	}
	if in.PeriodStart.IsZero() || in.PeriodEnd.IsZero() {
		v.Add("period_start", "Periode pendaftaran wajib diisi.")
	} else if in.PeriodEnd.Before(in.PeriodStart) {
		v.Add("period_end", "Tanggal akhir harus pada atau setelah tanggal mulai.")
	}
	if len(in.FormFields) == 0 {
		v.Add("form_fields", "Isian formulir wajib memiliki minimal 1 item.")
	}
	seen := map[string]bool{}
	for _, f := range in.FormFields {
		switch {
		case !fieldKeyRe.MatchString(f.Key):
			v.Add("form_fields", fmt.Sprintf("Key \"%s\" tidak valid (huruf kecil, angka, garis bawah; diawali huruf).", f.Key))
		case seen[f.Key]:
			v.Add("form_fields", "Nilai \"key\" pada isian formulir harus unik.")
		}
		seen[f.Key] = true
		if strings.TrimSpace(f.Label) == "" || len(f.Label) > 150 {
			v.Add("form_fields", fmt.Sprintf("Label isian \"%s\" wajib diisi (maksimal 150 karakter).", f.Key))
		}
		if !f.Kind.Valid() {
			v.Add("form_fields", fmt.Sprintf("Jenis isian \"%s\" tidak valid.", f.Key))
		}
		if f.Kind == enums.KindChoice && len(f.Options) == 0 {
			v.Add("form_fields", fmt.Sprintf("Isian \"%s\" bertipe choice wajib memiliki options.", f.Key))
		}
	}
	return v.Err()
}

func (s *AidService) AdminListPrograms(page, perPage int) ([]models.AidProgram, support.Page, error) {
	page, perPage = support.NormPage(page, perPage, 15, 100)
	p := support.Page{Page: page, PerPage: perPage}
	if err := s.db.Model(&models.AidProgram{}).Count(&p.Total).Error; err != nil {
		return nil, p, err
	}
	var items []models.AidProgram
	if err := s.db.Order("period_start DESC").Limit(perPage).Offset(p.Offset()).Find(&items).Error; err != nil {
		return nil, p, err
	}
	for i := range items {
		var n int64
		s.db.Model(&models.AidApplication{}).Where("aid_program_id = ?", items[i].ID).Count(&n)
		items[i].ApplicationsCount = int(n)
	}
	return items, p, nil
}

func (s *AidService) AdminGetProgram(id int) (*models.AidProgram, error) {
	var p models.AidProgram
	if err := s.db.First(&p, id).Error; err != nil {
		return nil, ErrNotFound
	}
	return &p, nil
}

func (s *AidService) CreateProgram(admin *models.User, in ProgramInput) (*models.AidProgram, error) {
	if err := s.validateProgram(&in); err != nil {
		return nil, err
	}
	p := models.AidProgram{Name: strings.TrimSpace(in.Name), Description: in.Description, Icon: in.Icon,
		Requirements: in.Requirements, FormFields: in.FormFields, RequiredDocuments: in.RequiredDocs,
		PeriodStart: in.PeriodStart, PeriodEnd: in.PeriodEnd, IsActive: in.IsActive}
	if err := s.db.Create(&p).Error; err != nil {
		return nil, err
	}
	s.logs.Record(admin, "program_created", "Membuat program bantuan "+p.Name, "AidProgram", p.ID)
	return &p, nil
}

func (s *AidService) UpdateProgram(admin *models.User, id int, in ProgramInput) (*models.AidProgram, error) {
	p, err := s.AdminGetProgram(id)
	if err != nil {
		return nil, err
	}
	if err := s.validateProgram(&in); err != nil {
		return nil, err
	}
	p.Name, p.Description, p.Icon = strings.TrimSpace(in.Name), in.Description, in.Icon
	p.Requirements, p.FormFields, p.RequiredDocuments = in.Requirements, in.FormFields, in.RequiredDocs
	p.PeriodStart, p.PeriodEnd, p.IsActive = in.PeriodStart, in.PeriodEnd, in.IsActive
	if err := s.db.Save(p).Error; err != nil {
		return nil, err
	}
	s.logs.Record(admin, "program_updated", "Mengubah program bantuan "+p.Name, "AidProgram", p.ID)
	return p, nil
}

func (s *AidService) DeleteProgram(admin *models.User, id int) error {
	p, err := s.AdminGetProgram(id)
	if err != nil {
		return err
	}
	var n int64
	s.db.Model(&models.AidApplication{}).Where("aid_program_id = ?", id).Count(&n)
	if n > 0 {
		return support.Business("Program sudah memiliki pengajuan. Nonaktifkan saja, jangan dihapus.")
	}
	s.logs.Record(admin, "program_deleted", "Menghapus program bantuan "+p.Name, "", 0)
	return s.db.Delete(p).Error
}

// ================================================================ Pengajuan

func (s *AidService) loadApp(q *gorm.DB) *gorm.DB {
	return q.Preload("Program").Preload("Documents").
		Preload("History", func(db *gorm.DB) *gorm.DB { return db.Order("id ASC") })
}

func (s *AidService) MyApplications(userID int) ([]models.AidApplication, error) {
	var items []models.AidApplication
	err := s.loadApp(s.db).Where("user_id = ?", userID).Order("submitted_at DESC, id DESC").Find(&items).Error
	return items, err
}

// GetApplication: hanya pemilik yang boleh melihat (selain itu 404, bukan 403, agar id tidak bisa ditebak).
func (s *AidService) GetApplication(userID, id int) (*models.AidApplication, error) {
	var a models.AidApplication
	if err := s.loadApp(s.db).Where("user_id = ?", userID).First(&a, id).Error; err != nil {
		return nil, ErrNotFound
	}
	return &a, nil
}

// DocumentFile mengembalikan path berkas di disk untuk pemilik pengajuan (NFR-03).
func (s *AidService) DocumentFile(userID, appID, docID int) (*models.ApplicationDocument, string, error) {
	var app models.AidApplication
	if err := s.db.Select("id", "user_id").Where("user_id = ?", userID).First(&app, appID).Error; err != nil {
		return nil, "", ErrNotFound
	}
	return s.documentPath(docID, appID)
}

// AdminDocumentFileFor: admin boleh membuka dokumen mana pun, asalkan memang milik pengajuan yang disebut.
func (s *AidService) AdminDocumentFileFor(appID, docID int) (*models.ApplicationDocument, string, error) {
	return s.documentPath(docID, appID)
}

// AdminDocumentFile: admin boleh membuka berkas pengajuan mana pun.
func (s *AidService) AdminDocumentFile(docID int) (*models.ApplicationDocument, string, error) {
	return s.documentPath(docID, 0)
}

func (s *AidService) documentPath(docID, appID int) (*models.ApplicationDocument, string, error) {
	var d models.ApplicationDocument
	q := s.db
	if appID > 0 {
		q = q.Where("aid_application_id = ?", appID)
	}
	if err := q.First(&d, docID).Error; err != nil {
		return nil, "", ErrNotFound
	}
	p := s.storage.Path("private", d.Path)
	if p == "" {
		return nil, "", ErrNotFound
	}
	return &d, p, nil
}

// validateAnswers = aturan isian dinamis sesuai definisi form program. Mengembalikan data bersih.
func validateAnswers(v *support.Validator, p *models.AidProgram, data map[string]string) map[string]string {
	clean := map[string]string{}
	for _, f := range p.FormFields {
		key := "data." + f.Key
		val := strings.TrimSpace(data[f.Key])
		if !v.Required(key, f.Label, val) {
			continue
		}
		switch f.Kind {
		case enums.KindNumber:
			if _, err := strconv.ParseFloat(val, 64); err != nil {
				v.Add(key, f.Label+" harus berupa angka.")
				continue
			}
		case enums.KindChoice:
			ok := false
			for _, o := range f.Options {
				if o == val {
					ok = true
				}
			}
			if !ok {
				v.Add(key, f.Label+" tidak valid.")
				continue
			}
		case enums.KindMultiline:
			v.MaxLen(key, f.Label, val, 2000)
		default:
			v.MaxLen(key, f.Label, val, 255)
		}
		clean[f.Key] = val
	}
	return clean
}

type preparedDoc struct {
	index int
	label string
	file  *UploadedFile
	ext   string
	mime  string
}

// validateDocs: dokumen dikirim berurutan sesuai required_documents (documents[0], documents[1], …).
func validateDocs(v *support.Validator, p *models.AidProgram, files map[int]*UploadedFile, required bool) []preparedDoc {
	var out []preparedDoc
	for i, label := range p.RequiredDocuments {
		f := files[i]
		ext, mime, ok := ValidateUpload(v, "documents."+strconv.Itoa(i), label, f, true, 10240, !required)
		if ok {
			out = append(out, preparedDoc{index: i, label: label, file: f, ext: ext, mime: mime})
		}
	}
	return out
}

// Submit FR-18..FR-20.
func (s *AidService) Submit(user *models.User, programID int, data map[string]string, files map[int]*UploadedFile) (*models.AidApplication, error) {
	var p models.AidProgram
	if err := s.db.First(&p, programID).Error; err != nil || !p.IsActive {
		return nil, ErrNotFound
	}
	v := support.NewValidator()
	clean := validateAnswers(v, &p, data)
	docs := validateDocs(v, &p, files, true)
	if err := v.Err(); err != nil {
		return nil, err
	}

	if !p.IsOpen() {
		return nil, support.Business("Periode pendaftaran program ini sudah ditutup.")
	}
	var dup int64
	s.db.Model(&models.AidApplication{}).Where("user_id = ? AND aid_program_id = ?", user.ID, p.ID).Count(&dup)
	if dup > 0 {
		return nil, support.Business("Anda sudah mengajukan program ini pada periode yang sama. Pengajuan ganda tidak diperbolehkan.")
	}

	var written []string
	app := models.AidApplication{UserID: user.ID, AidProgramID: p.ID, Data: clean,
		Status: enums.AppSent, SubmittedAt: support.Now()}
	err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&app).Error; err != nil {
			if isDuplicate(err) { // balapan dua permintaan: ditangkap unique(user_id, aid_program_id)
				return support.Business("Anda sudah mengajukan program ini pada periode yang sama. Pengajuan ganda tidak diperbolehkan.")
			}
			return err
		}
		w, err := s.storeDocuments(tx, app.ID, docs)
		written = append(written, w...)
		if err != nil {
			return err
		}
		return addHistory(tx, app.ID, enums.AppSent, nil, nil)
	})
	if err != nil {
		for _, w := range written { // transaksi gagal: jangan tinggalkan berkas yatim
			s.storage.Delete("private", w)
		}
		return nil, err
	}

	s.notify.NotifyTarget(user.ID, enums.NotifAid, "Pengajuan terkirim",
		fmt.Sprintf("Pengajuan \"%s\" berstatus Dikirim.", p.Name), app.ID)
	return s.GetApplication(user.ID, app.ID)
}

// Resubmit FR-22: perbaikan hanya untuk status Perlu Perbaikan; dokumen boleh sebagian saja,
// yang tidak dikirim tetap memakai berkas lama.
func (s *AidService) Resubmit(user *models.User, appID int, data map[string]string, files map[int]*UploadedFile) (*models.AidApplication, error) {
	app, err := s.GetApplication(user.ID, appID)
	if err != nil {
		return nil, err
	}
	p := app.Program
	v := support.NewValidator()
	clean := validateAnswers(v, p, data)
	docs := validateDocs(v, p, files, false)
	if err := v.Err(); err != nil {
		return nil, err
	}
	if app.Status != enums.AppNeedsFix {
		return nil, support.Business("Pengajuan ini tidak dapat diperbaiki.")
	}

	var written, replaced []string
	err = s.db.Transaction(func(tx *gorm.DB) error {
		// struct + Select (bukan map) agar serializer JSON kolom data ikut berlaku
		app.Data, app.Status, app.StatusReason = clean, enums.AppSent, nil
		if err := tx.Model(app).Select("data", "status", "status_reason").Updates(app).Error; err != nil {
			return err
		}
		// dokumen lama dengan label sama diganti
		for _, d := range docs {
			var old []models.ApplicationDocument
			tx.Where("aid_application_id = ? AND label = ?", app.ID, d.label).Find(&old)
			for _, o := range old {
				replaced = append(replaced, o.Path)
				tx.Delete(&o)
			}
		}
		w, err := s.storeDocuments(tx, app.ID, docs)
		written = append(written, w...)
		if err != nil {
			return err
		}
		return addHistory(tx, app.ID, enums.AppSent, support.Ptr("Warga mengirim ulang perbaikan."), nil)
	})
	if err != nil {
		for _, w := range written {
			s.storage.Delete("private", w)
		}
		return nil, err
	}
	for _, r := range replaced { // hapus berkas lama hanya setelah transaksi berhasil
		s.storage.Delete("private", r)
	}
	s.notify.NotifyTarget(user.ID, enums.NotifAid, "Perbaikan terkirim",
		fmt.Sprintf("Pengajuan \"%s\" dikirim ulang.", p.Name), app.ID)
	return s.GetApplication(user.ID, app.ID)
}

// storeDocuments menulis berkas ke disk privat (NFR-03: tidak bisa dibuka lewat URL publik).
func (s *AidService) storeDocuments(tx *gorm.DB, appID int, docs []preparedDoc) ([]string, error) {
	var written []string
	for _, d := range docs {
		rel, err := s.storage.Put("private", "documents/"+strconv.Itoa(appID), d.file, d.ext)
		if err != nil {
			return written, err
		}
		written = append(written, rel)
		rec := models.ApplicationDocument{AidApplicationID: appID, Label: d.label,
			OriginalName: safeName(d.file.Name, d.ext), Path: rel, Mime: d.mime, Size: d.file.Size()}
		if err := tx.Create(&rec).Error; err != nil {
			return written, err
		}
	}
	return written, nil
}

func safeName(name, ext string) string {
	name = strings.Map(func(r rune) rune {
		if r < 32 || r == '"' || r == '\\' || r == '/' {
			return -1
		}
		return r
	}, name)
	name = strings.TrimSpace(name)
	if name == "" {
		return "dokumen" + ext
	}
	if len(name) > 200 {
		name = name[len(name)-200:]
	}
	return name
}

func addHistory(tx *gorm.DB, appID int, st enums.ApplicationStatus, reason *string, by *int) error {
	return tx.Create(&models.ApplicationStatusHistory{AidApplicationID: appID, Status: st,
		Reason: reason, ChangedBy: by, CreatedAt: support.Now()}).Error
}

// ================================================================ Admin: pemeriksaan pengajuan

type ApplicationFilter struct {
	Status    string
	ProgramID int
	Query     string
}

func (s *AidService) AdminListApplications(f ApplicationFilter, page, perPage int) ([]models.AidApplication, support.Page, error) {
	page, perPage = support.NormPage(page, perPage, 15, 100)
	p := support.Page{Page: page, PerPage: perPage}
	q := s.db.Model(&models.AidApplication{})
	if f.Status != "" {
		q = q.Where("status = ?", strings.ToLower(f.Status))
	}
	if f.ProgramID > 0 {
		q = q.Where("aid_program_id = ?", f.ProgramID)
	}
	if f.Query != "" {
		q = q.Where("user_id IN (?)", s.db.Model(&models.User{}).Select("id").Where("name LIKE ?", "%"+f.Query+"%"))
	}
	if err := q.Count(&p.Total).Error; err != nil {
		return nil, p, err
	}
	var items []models.AidApplication
	err := q.Preload("User").Preload("Program").
		Order("submitted_at DESC, id DESC").Limit(perPage).Offset(p.Offset()).Find(&items).Error
	return items, p, err
}

func (s *AidService) AdminGetApplication(id int) (*models.AidApplication, error) {
	var a models.AidApplication
	err := s.loadApp(s.db).Preload("User").First(&a, id).Error
	if err != nil {
		return nil, ErrNotFound
	}
	return &a, nil
}

// ChangeStatus FR-24, FR-25, FR-30: status Disetujui/Ditolak final; alasan wajib untuk
// Perlu Perbaikan dan Ditolak; warga diberi notifikasi; aksi dicatat di log admin.
func (s *AidService) ChangeStatus(admin *models.User, appID int, status enums.ApplicationStatus, reason *string) (*models.AidApplication, error) {
	app, err := s.AdminGetApplication(appID)
	if err != nil {
		return nil, err
	}
	if app.Status.IsFinal() {
		return nil, support.Business("Pengajuan yang sudah Disetujui atau Ditolak tidak dapat diubah lagi.")
	}
	allowed := false
	for _, c := range enums.AdminChoices() {
		if c == status {
			allowed = true
		}
	}
	if !allowed {
		return nil, support.Business("Status tidak valid.")
	}
	var clean *string
	if reason != nil {
		if t := strings.TrimSpace(*reason); t != "" {
			clean = &t
		}
	}
	if status.RequiresReason() && clean == nil {
		return nil, support.Business("Alasan wajib diisi untuk status " + status.Label() + ".")
	}
	if clean != nil && len(*clean) > 1000 {
		v := support.NewValidator()
		v.Add("reason", "Alasan maksimal 1000 karakter.")
		return nil, v.Err()
	}

	err = s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(app).Updates(map[string]any{"status": status, "status_reason": clean}).Error; err != nil {
			return err
		}
		return addHistory(tx, app.ID, status, clean, &admin.ID)
	})
	if err != nil {
		return nil, err
	}
	s.logs.Record(admin, "application_status",
		fmt.Sprintf("Mengubah status pengajuan #%d menjadi %s", app.ID, status.Label()), "AidApplication", app.ID)
	s.notify.NotifyTargetExternal(app.UserID, enums.NotifAid, "Status pengajuan berubah",
		fmt.Sprintf("\"%s\" kini berstatus %s.", app.Program.Name, status.Label()), app.ID)
	return s.AdminGetApplication(app.ID)
}
