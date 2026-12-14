package services

import (
	"errors"
	"strings"
	"time"

	"desaku/app/enums"
	"desaku/app/models"
	"desaku/app/support"

	"gorm.io/gorm"
)

// ================================================================ Profil

type ProfileService struct {
	db       *gorm.DB
	storage  *Storage
	otp      *OTPService
	delivery *DeliveryService
}

func emailPurposeKey(u *models.User) string { return "u" + itoa(u.ID) }

// RequestEmailVerification menyimpan email kontak (belum aktif) dan mengirim kode ke email itu.
// Email baru dipakai untuk pemberitahuan setelah dikonfirmasi, supaya orang lain tidak bisa
// menerima kabar bantuan seseorang dengan memasukkan emailnya.
func (s *ProfileService) RequestEmailVerification(u *models.User, email string) error {
	email = strings.ToLower(strings.TrimSpace(email))
	v := support.NewValidator()
	if v.Required("email", "Email", email) {
		v.Email("email", "Email", email)
		v.MaxLen("email", "Email", email, 150)
	}
	if err := v.Err(); err != nil {
		return err
	}
	if s.delivery.sender(ChannelEmail) == nil {
		return support.Business("Pengiriman email belum diaktifkan oleh pengelola desa.")
	}
	if s.delivery.codeQuotaExceeded(u.ID) {
		return support.Business("Terlalu banyak permintaan kode. Coba lagi dalam satu jam.", 429)
	}
	if err := s.db.Model(u).Select("contact_email", "contact_email_verified_at").
		Updates(map[string]any{"contact_email": email, "contact_email_verified_at": nil}).Error; err != nil {
		return err
	}
	u.ContactEmail, u.ContactEmailVerifiedAt = &email, nil
	code, err := s.otp.Send(emailPurposeKey(u), "verify_email")
	if err != nil {
		return err
	}
	exp := support.Now().Add(OTPTTL)
	s.delivery.ToAddress(u.ID, ChannelEmail, email, Message{Kind: KindVerify, Priority: 10, Expires: &exp, Title: "Konfirmasi email",
		Body: "Kode konfirmasi email DesaKu Anda: " + code + "\nBerlaku 5 menit. Abaikan pesan ini jika Anda tidak memintanya."})
	return nil
}

// ConfirmEmail mengaktifkan email kontak bila kode benar.
func (s *ProfileService) ConfirmEmail(u *models.User, code string) (*models.User, error) {
	code = strings.TrimSpace(code)
	v := support.NewValidator()
	if v.Required("code", "Kode", code) {
		v.Digits("code", "Kode", code, 6)
	}
	if err := v.Err(); err != nil {
		return nil, err
	}
	if u.ContactEmail == nil {
		return nil, support.Business("Minta kode konfirmasi email terlebih dahulu.")
	}
	if err := s.otp.Verify(emailPurposeKey(u), "verify_email", code); err != nil {
		return nil, err
	}
	now := support.Now()
	if err := s.db.Model(u).Update("contact_email_verified_at", now).Error; err != nil {
		return nil, err
	}
	u.ContactEmailVerifiedAt = &now
	return u, nil
}

// RemoveEmail menghapus email kontak.
func (s *ProfileService) RemoveEmail(u *models.User) (*models.User, error) {
	if err := s.db.Model(u).Select("contact_email", "contact_email_verified_at").
		Updates(map[string]any{"contact_email": nil, "contact_email_verified_at": nil}).Error; err != nil {
		return nil, err
	}
	u.ContactEmail, u.ContactEmailVerifiedAt = nil, nil
	return u, nil
}

// SetNotificationPrefs: warga memilih saluran pemberitahuan. Pesan kode OTP tidak terpengaruh.
func (s *ProfileService) SetNotificationPrefs(u *models.User, whatsapp, email bool) (*models.User, error) {
	u.WhatsappOptOut, u.EmailOptOut = !whatsapp, !email
	if err := s.db.Model(u).Select("whatsapp_opt_out", "email_opt_out").Updates(u).Error; err != nil {
		return nil, err
	}
	return u, nil
}

// UpdatePhone FR-06: hanya nomor HP yang boleh diubah (nama, NIK, KK tidak).
func (s *ProfileService) UpdatePhone(u *models.User, phone string) (*models.User, error) {
	phone = support.NormalizePhone(phone)
	v := support.NewValidator()
	if v.Required("phone", "Nomor HP", phone) {
		v.Phone("phone", "Nomor HP", phone)
		if !v.Has("phone") {
			var n int64
			s.db.Model(&models.User{}).Where("phone = ? AND id <> ?", phone, u.ID).Count(&n)
			if n > 0 {
				v.Add("phone", "Nomor HP sudah terdaftar pada akun lain.")
			}
		}
	}
	if err := v.Err(); err != nil {
		return nil, err
	}
	if err := s.db.Model(u).Update("phone", phone).Error; err != nil {
		return nil, err
	}
	return u, nil
}

// SetPhoto: jpg/png maksimal 5 MB, disimpan di disk publik.
func (s *ProfileService) SetPhoto(u *models.User, f *UploadedFile) (*models.User, error) {
	v := support.NewValidator()
	ext, _, ok := ValidateUpload(v, "photo", "Foto", f, false, 5120, false)
	if err := v.Err(); err != nil || !ok {
		return nil, v.Err()
	}
	rel, err := s.storage.Put("public", "photos", f, ext)
	if err != nil {
		return nil, err
	}
	if u.PhotoPath != nil {
		s.storage.Delete("public", *u.PhotoPath)
	}
	if err := s.db.Model(u).Update("photo_path", rel).Error; err != nil {
		return nil, err
	}
	return u, nil
}

// SaveDeviceToken menyimpan token FCM perangkat (FR-13).
func (s *ProfileService) SaveDeviceToken(userID int, token, platform string) error {
	v := support.NewValidator()
	if v.Required("token", "Token", token) {
		v.MaxLen("token", "Token", token, 512)
	}
	if platform == "" {
		platform = "android"
	}
	if platform != "android" && platform != "ios" {
		v.Add("platform", "Platform tidak valid.")
	}
	if err := v.Err(); err != nil {
		return err
	}
	var d models.DeviceToken
	err := s.db.Where("token = ?", token).First(&d).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return s.db.Create(&models.DeviceToken{UserID: userID, Token: token, Platform: platform}).Error
	}
	if err != nil {
		return err
	}
	return s.db.Model(&d).Updates(map[string]any{"user_id": userID, "platform": platform}).Error
}

func (s *ProfileService) RemoveDeviceToken(userID int, token string) error {
	v := support.NewValidator()
	v.Required("token", "Token", token)
	if err := v.Err(); err != nil {
		return err
	}
	return s.db.Where("user_id = ? AND token = ?", userID, token).Delete(&models.DeviceToken{}).Error
}

// ================================================================ Berita

type NewsService struct {
	db      *gorm.DB
	storage *Storage
	logs    *LogService
	notify  *NotificationService
}

type NewsInput struct {
	Title       string
	Body        string
	Category    enums.NewsCategory
	PublishedAt time.Time
	Image       *UploadedFile
}

// List FR-16: berita yang sudah terbit, terbaru dulu, berhalaman.
func (s *NewsService) List(category string, page, perPage int) ([]models.News, support.Page, error) {
	page, perPage = support.NormPage(page, perPage, 20, 100)
	p := support.Page{Page: page, PerPage: perPage}
	if category != "" && !enums.NewsCategory(category).Valid() {
		v := support.NewValidator()
		v.Add("category", "Kategori tidak valid.")
		return nil, p, v.Err()
	}
	q := s.db.Model(&models.News{}).Where("published_at <= ?", support.Now())
	if category != "" {
		q = q.Where("category = ?", category)
	}
	if err := q.Count(&p.Total).Error; err != nil {
		return nil, p, err
	}
	var items []models.News
	err := q.Preload("Author").Order("published_at DESC, id DESC").Limit(perPage).Offset(p.Offset()).Find(&items).Error
	return items, p, err
}

func (s *NewsService) Get(id int) (*models.News, error) {
	var n models.News
	if err := s.db.Preload("Author").First(&n, id).Error; err != nil || n.PublishedAt.After(support.Now()) {
		return nil, ErrNotFound
	}
	return &n, nil
}

// AdminList: semua berita termasuk yang dijadwalkan.
func (s *NewsService) AdminList(page, perPage int) ([]models.News, support.Page, error) {
	page, perPage = support.NormPage(page, perPage, 15, 100)
	p := support.Page{Page: page, PerPage: perPage}
	if err := s.db.Model(&models.News{}).Count(&p.Total).Error; err != nil {
		return nil, p, err
	}
	var items []models.News
	err := s.db.Preload("Author").Order("published_at DESC, id DESC").Limit(perPage).Offset(p.Offset()).Find(&items).Error
	return items, p, err
}

func (s *NewsService) AdminGet(id int) (*models.News, error) {
	var n models.News
	if err := s.db.Preload("Author").First(&n, id).Error; err != nil {
		return nil, ErrNotFound
	}
	return &n, nil
}

func (s *NewsService) validate(in NewsInput) (ext string, err error) {
	v := support.NewValidator()
	if v.Required("title", "Judul", in.Title) {
		v.MaxLen("title", "Judul", in.Title, 200)
	}
	if v.Required("body", "Isi", in.Body) {
		v.MaxLen("body", "Isi", in.Body, 20000)
	}
	if !in.Category.Valid() {
		v.Add("category", "Kategori tidak valid.")
	}
	if in.PublishedAt.IsZero() {
		v.Add("published_at", "Tanggal terbit wajib diisi.")
	}
	if in.Image != nil {
		ext, _, _ = ValidateUpload(v, "image", "Gambar", in.Image, false, 5120, true)
	}
	return ext, v.Err()
}

// Create FR-15: menerbitkan berita/pengumuman. Pengumuman yang sudah terbit langsung dikirim ke seluruh warga.
func (s *NewsService) Create(admin *models.User, in NewsInput) (*models.News, error) {
	ext, err := s.validate(in)
	if err != nil {
		return nil, err
	}
	n := models.News{Title: strings.TrimSpace(in.Title), Body: in.Body, Category: in.Category,
		PublishedAt: in.PublishedAt, AuthorID: &admin.ID}
	if in.Image != nil && ext != "" {
		rel, err := s.storage.Put("public", "news", in.Image, ext)
		if err != nil {
			return nil, err
		}
		n.ImagePath = &rel
	}
	if err := s.db.Create(&n).Error; err != nil {
		return nil, err
	}
	s.logs.Record(admin, "news_created", "Menerbitkan "+n.Category.Label()+": "+n.Title, "News", n.ID)
	if n.Category == enums.NewsPengumuman && !n.PublishedAt.After(support.Now()) {
		s.notify.Broadcast(enums.NotifNews, "Pengumuman: "+n.Title, support.FirstLine(n.Body), n.ID)
	}
	n.Author = admin
	return &n, nil
}

func (s *NewsService) Update(admin *models.User, id int, in NewsInput) (*models.News, error) {
	n, err := s.AdminGet(id)
	if err != nil {
		return nil, err
	}
	ext, err := s.validate(in)
	if err != nil {
		return nil, err
	}
	n.Title, n.Body, n.Category, n.PublishedAt = strings.TrimSpace(in.Title), in.Body, in.Category, in.PublishedAt
	if in.Image != nil && ext != "" {
		rel, err := s.storage.Put("public", "news", in.Image, ext)
		if err != nil {
			return nil, err
		}
		if n.ImagePath != nil {
			s.storage.Delete("public", *n.ImagePath)
		}
		n.ImagePath = &rel
	}
	if err := s.db.Save(n).Error; err != nil {
		return nil, err
	}
	s.logs.Record(admin, "news_updated", "Mengubah berita: "+n.Title, "News", n.ID)
	return n, nil
}

func (s *NewsService) Delete(admin *models.User, id int) error {
	n, err := s.AdminGet(id)
	if err != nil {
		return err
	}
	s.logs.Record(admin, "news_deleted", "Menghapus berita: "+n.Title, "", 0)
	if n.ImagePath != nil {
		s.storage.Delete("public", *n.ImagePath)
	}
	return s.db.Delete(n).Error
}
