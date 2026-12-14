package services

import (
	"strings"

	"desaku/app/enums"
	"desaku/app/models"
	"desaku/app/support"

	"gorm.io/gorm"
)

// ================================================================ Verifikasi warga

type ResidentService struct {
	db     *gorm.DB
	logs   *LogService
	notify *NotificationService
}

type ResidentFilter struct {
	Status string
	Query  string
}

// List FR-04: daftar warga, bisa difilter status dan dicari (nama, HP, atau NIK persis).
func (s *ResidentService) List(f ResidentFilter, page, perPage int) ([]models.User, support.Page, error) {
	page, perPage = support.NormPage(page, perPage, 15, 100)
	p := support.Page{Page: page, PerPage: perPage}
	q := s.db.Model(&models.User{}).Where("role = ?", enums.RoleResident)
	if f.Status != "" {
		q = q.Where("verification_status = ?", strings.ToLower(f.Status))
	}
	if t := strings.TrimSpace(f.Query); t != "" {
		digits := support.OnlyDigits(t)
		cond := s.db.Where("name LIKE ?", "%"+t+"%")
		if digits != "" {
			cond = cond.Or("phone LIKE ?", "%"+support.NormalizePhone(digits)+"%")
			if len(digits) == 16 {
				cond = cond.Or("nik_hash = ?", support.HashNIK(digits))
			}
		}
		q = q.Where(cond)
	}
	if err := q.Count(&p.Total).Error; err != nil {
		return nil, p, err
	}
	var items []models.User
	err := q.Order("created_at DESC, id DESC").Limit(perPage).Offset(p.Offset()).Find(&items).Error
	return items, p, err
}

func (s *ResidentService) Get(id int) (*models.User, error) {
	var u models.User
	if err := s.db.Where("role = ?", enums.RoleResident).First(&u, id).Error; err != nil {
		return nil, ErrNotFound
	}
	return &u, nil
}

// Approve FR-04: setujui akun warga.
func (s *ResidentService) Approve(admin *models.User, id int) (*models.User, error) {
	u, err := s.Get(id)
	if err != nil {
		return nil, err
	}
	now := support.Now()
	u.VerificationStatus, u.RejectReason, u.VerifiedAt, u.VerifiedBy = enums.VerificationVerified, nil, &now, &admin.ID
	if err := s.db.Model(u).Select("verification_status", "reject_reason", "verified_at", "verified_by").Updates(u).Error; err != nil {
		return nil, err
	}
	s.logs.Record(admin, "resident_verified", "Menyetujui akun warga "+u.Name, "User", u.ID)
	s.notify.NotifyExternal(u.ID, enums.NotifAccount, "Akun Anda telah diverifikasi",
		"Selamat datang di DesaKu. Anda kini dapat mendaftar kegiatan dan mengajukan bantuan.", nil)
	return u, nil
}

// Reject: alasan wajib; warga diberi tahu.
func (s *ResidentService) Reject(admin *models.User, id int, reason string) (*models.User, error) {
	reason = strings.TrimSpace(reason)
	v := support.NewValidator()
	if v.Required("reason", "Alasan", reason) {
		v.MaxLen("reason", "Alasan", reason, 500)
	}
	if err := v.Err(); err != nil {
		return nil, err
	}
	u, err := s.Get(id)
	if err != nil {
		return nil, err
	}
	u.VerificationStatus, u.RejectReason, u.VerifiedAt, u.VerifiedBy = enums.VerificationRejected, &reason, nil, &admin.ID
	if err := s.db.Model(u).Select("verification_status", "reject_reason", "verified_at", "verified_by").Updates(u).Error; err != nil {
		return nil, err
	}
	s.logs.Record(admin, "resident_rejected", "Menolak akun warga "+u.Name+": "+reason, "User", u.ID)
	s.notify.NotifyExternal(u.ID, enums.NotifAccount, "Verifikasi akun ditolak", reason, nil)
	return u, nil
}

// ================================================================ Akun admin
