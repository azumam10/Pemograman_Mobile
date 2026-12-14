package services

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"desaku/app/enums"
	"desaku/app/models"
	"desaku/app/support"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ActivityService struct {
	db     *gorm.DB
	logs   *LogService
	notify *NotificationService
}

// withCounts mengisi jumlah pendaftar dan status "saya terdaftar" untuk banyak kegiatan sekaligus
// (dua query, bukan N+1).
func (s *ActivityService) withCounts(items []models.Activity, userID int) error {
	if len(items) == 0 {
		return nil
	}
	ids := make([]int, len(items))
	for i := range items {
		ids[i] = items[i].ID
	}
	type row struct {
		ActivityID int
		C          int
	}
	var rows []row
	if err := s.db.Model(&models.ActivityRegistration{}).Select("activity_id, COUNT(*) AS c").
		Where("activity_id IN ? AND status = ?", ids, enums.RegistrationRegistered).
		Group("activity_id").Scan(&rows).Error; err != nil {
		return err
	}
	counts := map[int]int{}
	for _, r := range rows {
		counts[r.ActivityID] = r.C
	}
	mine := map[int]bool{}
	if userID > 0 {
		var mineIDs []int
		s.db.Model(&models.ActivityRegistration{}).
			Where("activity_id IN ? AND user_id = ? AND status = ?", ids, userID, enums.RegistrationRegistered).
			Pluck("activity_id", &mineIDs)
		for _, id := range mineIDs {
			mine[id] = true
		}
	}
	for i := range items {
		items[i].Registered = counts[items[i].ID]
		items[i].IsRegistered = mine[items[i].ID]
	}
	return nil
}

// List FR-07: kegiatan tidak dibatalkan, terurut dari yang terdekat.
func (s *ActivityService) List(userID int, category string, upcoming bool) ([]models.Activity, error) {
	q := s.db.Where("status = ?", enums.ActivityPublished)
	if category != "" {
		q = q.Where("category = ?", category)
	}
	if upcoming {
		q = q.Where("starts_at >= ?", support.Now())
	}
	var items []models.Activity
	if err := q.Order("starts_at ASC").Find(&items).Error; err != nil {
		return nil, err
	}
	return items, s.withCounts(items, userID)
}

// Get FR-08.
func (s *ActivityService) Get(userID, id int) (*models.Activity, error) {
	var a models.Activity
	if err := s.db.First(&a, id).Error; err != nil {
		return nil, ErrNotFound
	}
	items := []models.Activity{a}
	if err := s.withCounts(items, userID); err != nil {
		return nil, err
	}
	return &items[0], nil
}

// Mine = kegiatan yang saya ikuti (termasuk yang dibatalkan penyelenggara).
func (s *ActivityService) Mine(userID int) ([]models.Activity, error) {
	var items []models.Activity
	err := s.db.Where("id IN (?)", s.db.Model(&models.ActivityRegistration{}).Select("activity_id").
		Where("user_id = ? AND status = ?", userID, enums.RegistrationRegistered)).
		Order("starts_at ASC").Find(&items).Error
	if err != nil {
		return nil, err
	}
	return items, s.withCounts(items, userID)
}

// Register FR-09, FR-10: kuota dicek di dalam transaksi dengan kunci baris agar tidak kelebihan.
func (s *ActivityService) Register(user *models.User, activityID int) (*models.Activity, error) {
	var act models.Activity
	err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&act, activityID).Error; err != nil {
			return ErrNotFound
		}
		if act.IsCancelled() {
			return support.Business("Kegiatan ini telah dibatalkan oleh penyelenggara.")
		}
		if act.IsPast() {
			return support.Business("Kegiatan ini sudah lewat, pendaftaran ditutup.")
		}
		var existing models.ActivityRegistration
		exErr := tx.Where("user_id = ? AND activity_id = ?", user.ID, act.ID).First(&existing).Error
		found := exErr == nil
		if found && existing.Status == enums.RegistrationRegistered {
			return support.Business("Anda sudah terdaftar pada kegiatan ini.")
		}
		var registered int64
		tx.Model(&models.ActivityRegistration{}).
			Where("activity_id = ? AND status = ?", act.ID, enums.RegistrationRegistered).Count(&registered)
		if int(registered) >= act.Quota {
			return support.Business("Kuota kegiatan sudah penuh.")
		}
		now := support.Now()
		if found {
			return tx.Model(&existing).Updates(map[string]any{
				"status": enums.RegistrationRegistered, "registered_at": now, "cancelled_at": nil,
			}).Error
		}
		return tx.Create(&models.ActivityRegistration{UserID: user.ID, ActivityID: act.ID,
			Status: enums.RegistrationRegistered, RegisteredAt: now}).Error
	})
	if err != nil {
		return nil, err
	}
	s.notify.NotifyTarget(user.ID, enums.NotifActivity, "Pendaftaran kegiatan berhasil",
		fmt.Sprintf("Anda terdaftar pada \"%s\".", act.Title), act.ID)
	return s.Get(user.ID, act.ID)
}

// Cancel: pembatalan hanya sampai 24 jam sebelum mulai.
func (s *ActivityService) Cancel(user *models.User, activityID int) (*models.Activity, error) {
	var act models.Activity
	if err := s.db.First(&act, activityID).Error; err != nil {
		return nil, ErrNotFound
	}
	var reg models.ActivityRegistration
	if err := s.db.Where("user_id = ? AND activity_id = ? AND status = ?", user.ID, act.ID,
		enums.RegistrationRegistered).First(&reg).Error; err != nil {
		return nil, support.Business("Anda belum terdaftar pada kegiatan ini.")
	}
	if !act.CanCancel() {
		return nil, support.Business("Batas waktu pembatalan telah lewat.")
	}
	now := support.Now()
	if err := s.db.Model(&reg).Updates(map[string]any{"status": enums.RegistrationCancelled, "cancelled_at": now}).Error; err != nil {
		return nil, err
	}
	s.notify.NotifyTarget(user.ID, enums.NotifActivity, "Pendaftaran dibatalkan",
		fmt.Sprintf("Pendaftaran Anda pada \"%s\" telah dibatalkan.", act.Title), act.ID)
	return s.Get(user.ID, act.ID)
}

// ---------------------------------------------------------------- admin

type ActivityInput struct {
	Title, Description, Location, Organizer, Category string
	StartsAt                                          time.Time
	Quota                                             int
}

func (s *ActivityService) validate(in ActivityInput, requireFuture bool) error {
	v := support.NewValidator()
	if v.Required("title", "Judul", in.Title) {
		v.MaxLen("title", "Judul", in.Title, 150)
	}
	if v.Required("description", "Deskripsi", in.Description) {
		v.MaxLen("description", "Deskripsi", in.Description, 5000)
	}
	if v.Required("location", "Lokasi", in.Location) {
		v.MaxLen("location", "Lokasi", in.Location, 150)
	}
	if v.Required("organizer", "Penyelenggara", in.Organizer) {
		v.MaxLen("organizer", "Penyelenggara", in.Organizer, 150)
	}
	if v.Required("category", "Kategori", in.Category) {
		v.MaxLen("category", "Kategori", in.Category, 60)
	}
	if in.StartsAt.IsZero() {
		v.Add("starts_at", "Waktu mulai wajib diisi.")
	} else if requireFuture && !in.StartsAt.After(support.Now()) {
		v.Add("starts_at", "Waktu mulai harus setelah sekarang.")
	}
	if in.Quota < 1 || in.Quota > 100000 {
		v.Add("quota", "Kuota harus antara 1 dan 100000.")
	}
	return v.Err()
}

// Create FR-11, FR-13: kegiatan baru langsung diberitahukan ke seluruh warga terverifikasi.
func (s *ActivityService) Create(admin *models.User, in ActivityInput) (*models.Activity, error) {
	if err := s.validate(in, true); err != nil {
		return nil, err
	}
	a := models.Activity{Title: strings.TrimSpace(in.Title), Description: in.Description, StartsAt: in.StartsAt,
		Location: in.Location, Organizer: in.Organizer, Category: in.Category, Quota: in.Quota,
		Status: enums.ActivityPublished, CreatedBy: &admin.ID}
	if err := s.db.Create(&a).Error; err != nil {
		return nil, err
	}
	s.logs.Record(admin, "activity_created", "Membuat kegiatan "+a.Title, "Activity", a.ID)
	s.notify.Broadcast(enums.NotifActivity, "Kegiatan baru: "+a.Title,
		"Pendaftaran dibuka. Segera daftar sebelum kuota penuh.", a.ID)
	return &a, nil
}

func (s *ActivityService) Update(admin *models.User, id int, in ActivityInput) (*models.Activity, error) {
	a, err := s.Get(0, id)
	if err != nil {
		return nil, err
	}
	if err := s.validate(in, false); err != nil {
		return nil, err
	}
	if in.Quota < a.Registered {
		return nil, support.Business(fmt.Sprintf("Kuota tidak boleh di bawah jumlah pendaftar saat ini (%d).", a.Registered))
	}
	a.Title, a.Description, a.StartsAt = strings.TrimSpace(in.Title), in.Description, in.StartsAt
	a.Location, a.Organizer, a.Category, a.Quota = in.Location, in.Organizer, in.Category, in.Quota
	if err := s.db.Save(a).Error; err != nil {
		return nil, err
	}
	s.logs.Record(admin, "activity_updated", "Mengubah kegiatan "+a.Title, "Activity", a.ID)
	return a, nil
}

// CancelByAdmin: admin membatalkan kegiatan, seluruh peserta diberi tahu.
func (s *ActivityService) CancelByAdmin(admin *models.User, id int) (*models.Activity, error) {
	a, err := s.Get(0, id)
	if err != nil {
		return nil, err
	}
	if a.IsCancelled() {
		return nil, support.Business("Kegiatan sudah dibatalkan.")
	}
	if err := s.db.Model(a).Update("status", enums.ActivityCancelled).Error; err != nil {
		return nil, err
	}
	a.Status = enums.ActivityCancelled
	var userIDs []int
	s.db.Model(&models.ActivityRegistration{}).
		Where("activity_id = ? AND status = ?", a.ID, enums.RegistrationRegistered).Pluck("user_id", &userIDs)
	for _, uid := range userIDs {
		s.notify.NotifyTargetExternal(uid, enums.NotifActivity, "Kegiatan dibatalkan",
			fmt.Sprintf("Kegiatan \"%s\" dibatalkan oleh penyelenggara.", a.Title), a.ID)
	}
	s.logs.Record(admin, "activity_cancelled", "Membatalkan kegiatan "+a.Title, "Activity", a.ID)
	return a, nil
}

// Delete: kegiatan yang sudah punya pendaftar tidak boleh dihapus, hanya dibatalkan.
func (s *ActivityService) Delete(admin *models.User, id int) error {
	var a models.Activity
	if err := s.db.First(&a, id).Error; err != nil {
		return ErrNotFound
	}
	var n int64
	s.db.Model(&models.ActivityRegistration{}).Where("activity_id = ?", id).Count(&n)
	if n > 0 {
		return support.Business("Kegiatan sudah memiliki pendaftar. Batalkan kegiatan, jangan dihapus.")
	}
	s.logs.Record(admin, "activity_deleted", "Menghapus kegiatan "+a.Title, "", 0)
	return s.db.Delete(&a).Error
}

// AdminList: semua kegiatan (termasuk dibatalkan), terbaru dulu.
func (s *ActivityService) AdminList(page, perPage int) ([]models.Activity, support.Page, error) {
	page, perPage = support.NormPage(page, perPage, 15, 100)
	p := support.Page{Page: page, PerPage: perPage}
	if err := s.db.Model(&models.Activity{}).Count(&p.Total).Error; err != nil {
		return nil, p, err
	}
	var items []models.Activity
	if err := s.db.Order("starts_at DESC").Limit(perPage).Offset(p.Offset()).Find(&items).Error; err != nil {
		return nil, p, err
	}
	return items, p, s.withCounts(items, 0)
}

// Participants FR-12: daftar peserta suatu kegiatan.
func (s *ActivityService) Participants(id int) ([]models.ActivityRegistration, error) {
	var regs []models.ActivityRegistration
	err := s.db.Preload("User").
		Where("activity_id = ? AND status = ?", id, enums.RegistrationRegistered).
		Order("registered_at ASC").Find(&regs).Error
	return regs, err
}

var _ = errors.Is
