package services

import (
	"strings"
	"time"

	"desaku/app/enums"
	"desaku/app/models"
	"desaku/app/support"

	"gorm.io/gorm"
)

// AdminUserService = manajemen pengguna oleh Super Admin: buat, ubah peran, nonaktifkan, reset sandi, hapus.
// Pagar pengaman: tidak boleh mengubah/menonaktifkan/menghapus diri sendiri, dan harus selalu tersisa
// minimal satu Super Admin aktif (kalau tidak, tidak ada lagi yang bisa mengelola sistem).
type AdminUserService struct {
	db   *gorm.DB
	logs *LogService
}

var staffRoles = map[enums.UserRole]bool{enums.RoleSuperAdmin: true, enums.RoleAdmin: true, enums.RoleContentAdmin: true}

// List = seluruh akun pegawai.
func (s *AdminUserService) List() ([]models.User, error) {
	var items []models.User
	err := s.db.Where("role <> ?", enums.RoleResident).Order("name ASC").Find(&items).Error
	s.fillActivity(items)
	return items, err
}

type UserFilter struct {
	Role   *enums.UserRole
	Status string // active | disabled | "" (semua)
	Query  string
}

// Search = daftar semua pengguna (pegawai dan warga) dengan filter.
func (s *AdminUserService) Search(f UserFilter, page, perPage int) ([]models.User, support.Page, error) {
	page, perPage = support.NormPage(page, perPage, 15, 100)
	p := support.Page{Page: page, PerPage: perPage}
	q := s.db.Model(&models.User{})
	if f.Role != nil {
		q = q.Where("role = ?", *f.Role)
	}
	switch f.Status {
	case "active":
		q = q.Where("disabled_at IS NULL")
	case "disabled":
		q = q.Where("disabled_at IS NOT NULL")
	}
	if t := strings.TrimSpace(f.Query); t != "" {
		like := "%" + strings.ReplaceAll(strings.ReplaceAll(t, "%", ""), "_", "") + "%"
		digits := support.OnlyDigits(t)
		switch {
		case len(digits) == 16: // NIK dicari lewat hash (kolomnya terenkripsi)
			q = q.Where("nik_hash = ?", support.HashNIK(digits))
		case len(digits) >= 5 && digits == t:
			q = q.Where("phone LIKE ?", "%"+support.NormalizePhone(digits)+"%")
		default:
			q = q.Where("name LIKE ? OR email LIKE ?", like, like)
		}
	}
	if err := q.Count(&p.Total).Error; err != nil {
		return nil, p, err
	}
	var items []models.User
	err := q.Order("CASE role WHEN 'super_admin' THEN 0 WHEN 'admin' THEN 1 WHEN 'content_admin' THEN 2 ELSE 3 END, name ASC").Limit(perPage).Offset(p.Offset()).Find(&items).Error
	s.fillActivity(items)
	return items, p, err
}

// fillActivity mengisi "terakhir aktif" dari pemakaian token (tanpa fungsi MAX agar jalan di MySQL & SQLite).
func (s *AdminUserService) fillActivity(items []models.User) {
	if len(items) == 0 {
		return
	}
	ids := make([]int, len(items))
	idx := map[int]int{}
	for i := range items {
		ids[i] = items[i].ID
		idx[items[i].ID] = i
	}
	var toks []models.PersonalAccessToken
	s.db.Select("user_id", "last_used_at").Where("user_id IN ? AND last_used_at IS NOT NULL", ids).Find(&toks)
	for _, t := range toks {
		i := idx[t.UserID]
		if items[i].LastActiveAt == nil || t.LastUsedAt.After(*items[i].LastActiveAt) {
			items[i].LastActiveAt = t.LastUsedAt
		}
	}
}

type AdminInput struct {
	Name, Email, Password string
	Role                  enums.UserRole
}

func (s *AdminUserService) validateIdentity(v *support.Validator, name, email string, exceptID int) {
	if v.Required("name", "Nama", name) {
		v.MaxLen("name", "Nama", name, 100)
	}
	if v.Required("email", "Email", email) {
		v.Email("email", "Email", email)
		v.MaxLen("email", "Email", email, 150)
		if !v.Has("email") {
			var n int64
			s.db.Model(&models.User{}).Where("email = ? AND id <> ?", email, exceptID).Count(&n)
			if n > 0 {
				v.Add("email", "Email sudah digunakan.")
			}
		}
	}
}

// Create FR-28: kelola akun pegawai dengan peran berbeda.
func (s *AdminUserService) Create(actor *models.User, in AdminInput) (*models.User, error) {
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	in.Name = strings.TrimSpace(in.Name)
	v := support.NewValidator()
	s.validateIdentity(v, in.Name, in.Email, 0)
	if v.Required("password", "Kata sandi", in.Password) {
		v.MinLen("password", "Kata sandi", in.Password, 8)
		v.MaxLen("password", "Kata sandi", in.Password, 100)
	}
	if !staffRoles[in.Role] {
		v.Add("role", "Peran tidak valid.")
	}
	if err := v.Err(); err != nil {
		return nil, err
	}
	hash, err := HashPassword(in.Password)
	if err != nil {
		return nil, err
	}
	u := models.User{Name: in.Name, Email: &in.Email, Password: hash, Role: in.Role, VerificationStatus: enums.VerificationVerified}
	if err := s.db.Create(&u).Error; err != nil {
		return nil, err
	}
	s.logs.Record(actor, "user_created", "Membuat akun "+u.Role.Label()+": "+in.Email, "User", u.ID)
	return &u, nil
}

func (s *AdminUserService) get(id int) (*models.User, error) {
	var u models.User
	if err := s.db.First(&u, id).Error; err != nil {
		return nil, ErrNotFound
	}
	return &u, nil
}

// otherActiveSupers = jumlah Super Admin aktif selain akun itu.
func (s *AdminUserService) otherActiveSupers(exceptID int) int64 {
	var n int64
	s.db.Model(&models.User{}).Where("role = ? AND disabled_at IS NULL AND id <> ?", enums.RoleSuperAdmin, exceptID).Count(&n)
	return n
}

func (s *AdminUserService) revokeTokens(tx *gorm.DB, userID int) error {
	return tx.Where("user_id = ?", userID).Delete(&models.PersonalAccessToken{}).Error
}

type UserUpdate struct {
	Name, Email string
	Role        enums.UserRole
}

// Update mengubah nama, email, dan peran akun pegawai. Akun warga tidak diubah dari sini.
// Perubahan peran mencabut semua sesi akun itu, supaya hak lama tidak terbawa.
func (s *AdminUserService) Update(actor *models.User, id int, in UserUpdate) (*models.User, error) {
	u, err := s.get(id)
	if err != nil {
		return nil, err
	}
	if u.IsResident() {
		return nil, support.Business("Data warga tidak dapat diubah dari sini. Gunakan menu Verifikasi Warga.")
	}
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	in.Name = strings.TrimSpace(in.Name)
	v := support.NewValidator()
	s.validateIdentity(v, in.Name, in.Email, u.ID)
	if !staffRoles[in.Role] {
		v.Add("role", "Peran tidak valid.")
	}
	if err := v.Err(); err != nil {
		return nil, err
	}
	roleChanged := in.Role != u.Role
	if roleChanged {
		if u.ID == actor.ID {
			return nil, support.Business("Anda tidak dapat mengubah peran akun Anda sendiri.")
		}
		if u.Role == enums.RoleSuperAdmin && s.otherActiveSupers(u.ID) == 0 {
			return nil, support.Business("Harus tersisa minimal satu Super Admin aktif.")
		}
	}
	before := u.Role
	u.Name, u.Email, u.Role = in.Name, &in.Email, in.Role
	err = s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(u).Select("name", "email", "role").Updates(u).Error; err != nil {
			return err
		}
		if roleChanged {
			return s.revokeTokens(tx, u.ID)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	desc := "Mengubah akun " + in.Email
	if roleChanged {
		desc += ": peran " + before.Label() + " → " + in.Role.Label()
	}
	s.logs.Record(actor, "user_updated", desc, "User", u.ID)
	return u, nil
}

// SetDisabled menonaktifkan/mengaktifkan akun (pegawai maupun warga). Menonaktifkan mencabut semua sesi.
func (s *AdminUserService) SetDisabled(actor *models.User, id int, disabled bool) (*models.User, error) {
	u, err := s.get(id)
	if err != nil {
		return nil, err
	}
	if u.ID == actor.ID {
		return nil, support.Business("Anda tidak dapat menonaktifkan akun Anda sendiri.")
	}
	if disabled && u.Role == enums.RoleSuperAdmin && s.otherActiveSupers(u.ID) == 0 {
		return nil, support.Business("Harus tersisa minimal satu Super Admin aktif.")
	}
	var at *time.Time
	if disabled {
		n := support.Now()
		at = &n
	}
	err = s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(u).Update("disabled_at", at).Error; err != nil {
			return err
		}
		if disabled {
			return s.revokeTokens(tx, u.ID)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	u.DisabledAt = at
	label := "Mengaktifkan kembali akun "
	action := "user_enabled"
	if disabled {
		label, action = "Menonaktifkan akun ", "user_disabled"
	}
	s.logs.Record(actor, action, label+u.Name, "User", u.ID)
	return u, nil
}

// ResetPassword mengganti kata sandi akun dan mencabut semua sesinya. Sandi baru disampaikan pengelola
// langsung ke pemilik akun (jangan lewat kanal yang tidak aman).
func (s *AdminUserService) ResetPassword(actor *models.User, id int, password string) error {
	u, err := s.get(id)
	if err != nil {
		return err
	}
	v := support.NewValidator()
	if v.Required("password", "Kata sandi", password) {
		v.MinLen("password", "Kata sandi", password, 8)
		v.MaxLen("password", "Kata sandi", password, 100)
	}
	if err := v.Err(); err != nil {
		return err
	}
	hash, err := HashPassword(password)
	if err != nil {
		return err
	}
	err = s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(u).Update("password", hash).Error; err != nil {
			return err
		}
		return s.revokeTokens(tx, u.ID)
	})
	if err != nil {
		return err
	}
	s.logs.Record(actor, "user_password_reset", "Mereset kata sandi akun "+u.Name, "User", u.ID)
	return nil
}

// Delete menghapus akun pegawai. Akun warga hanya bisa dinonaktifkan (datanya dipakai pengajuan & kegiatan).
func (s *AdminUserService) Delete(actor *models.User, id int) error {
	if id == actor.ID {
		return support.Business("Anda tidak dapat menghapus akun Anda sendiri.")
	}
	u, err := s.get(id)
	if err != nil || u.IsResident() {
		return ErrNotFound
	}
	if u.Role == enums.RoleSuperAdmin && s.otherActiveSupers(u.ID) == 0 {
		return support.Business("Harus tersisa minimal satu Super Admin aktif.")
	}
	email := ""
	if u.Email != nil {
		email = *u.Email
	}
	s.logs.Record(actor, "user_deleted", "Menghapus akun "+u.Role.Label()+" "+email, "", 0)
	return s.db.Transaction(func(tx *gorm.DB) error {
		if err := s.revokeTokens(tx, u.ID); err != nil {
			return err
		}
		return tx.Delete(u).Error
	})
}
