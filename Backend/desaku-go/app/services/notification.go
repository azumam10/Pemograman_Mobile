package services

import (
	"context"
	"log"
	"time"

	"desaku/app/enums"
	"desaku/app/models"
	"desaku/app/support"

	"gorm.io/gorm"
)

// NotificationService menyimpan riwayat notifikasi (FR-14) dan mengantre push ke perangkat (FR-13).
type NotificationService struct {
	db        *gorm.DB
	fcm       *FCM
	delivery  *DeliveryService
	broadcast []string // saluran siaran di luar aplikasi
}

func NewNotificationService(db *gorm.DB, fcm *FCM, d *DeliveryService, broadcast []string) *NotificationService {
	return &NotificationService{db: db, fcm: fcm, delivery: d, broadcast: broadcast}
}

// kindOf memetakan jenis notifikasi aplikasi ke jenis pesan eksternal.
func kindOf(t enums.NotifType) string {
	switch t {
	case enums.NotifAid:
		return KindStatus
	case enums.NotifAccount:
		return KindAccount
	case enums.NotifNews:
		return KindNews
	}
	return KindActivity
}

// NotifyExternal = Notify + kirim ke WhatsApp (cadangan: email) bila warga punya saluran aktif.
// Dipakai untuk kabar penting yang tidak boleh terlewat: status bantuan, verifikasi akun, kegiatan dibatalkan.
func (s *NotificationService) NotifyExternal(userID int, t enums.NotifType, title, body string, targetID *string) {
	s.Notify(userID, t, title, body, targetID)
	var u models.User
	if err := s.db.First(&u, userID).Error; err != nil {
		return
	}
	s.delivery.ToFirst(&u, []string{ChannelWhatsApp, ChannelEmail}, Message{Kind: kindOf(t), Title: title, Body: body, Priority: 5})
}

func (s *NotificationService) NotifyTargetExternal(userID int, t enums.NotifType, title, body string, targetID int) {
	id := itoa(targetID)
	s.NotifyExternal(userID, t, title, body, &id)
}

// Notify: simpan ke riwayat (langsung), lalu antre push bila FCM aktif.
func (s *NotificationService) Notify(userID int, t enums.NotifType, title, body string, targetID *string) {
	n := models.Notification{
		ID: support.UUID(), UserID: userID, Type: t, Title: title, Body: body, TargetID: targetID,
		CreatedAt: support.Now(),
	}
	if err := s.db.Create(&n).Error; err != nil {
		log.Printf("gagal menyimpan notifikasi: %v", err)
		return
	}
	if s.fcm.Enabled() {
		data := map[string]string{"type": string(t)}
		if targetID != nil {
			data["target_id"] = *targetID
		}
		s.fcm.Enqueue(userID, title, body, data)
	}
}

// NotifyTarget memudahkan pemanggilan dengan id numerik.
func (s *NotificationService) NotifyTarget(userID int, t enums.NotifType, title, body string, targetID int) {
	id := itoa(targetID)
	s.Notify(userID, t, title, body, &id)
}

// Broadcast: kirim ke seluruh warga terverifikasi (kegiatan baru, pengumuman).
func (s *NotificationService) Broadcast(t enums.NotifType, title, body string, targetID int) {
	var users []models.User
	s.db.Where("role = ? AND verification_status = ?", enums.RoleResident, enums.VerificationVerified).Find(&users)
	for i := range users {
		s.NotifyTarget(users[i].ID, t, title, body, targetID)
		// siaran: semua saluran siaran yang aktif (default hanya email, agar WhatsApp tidak dipakai untuk massal)
		s.delivery.ToChannels(&users[i], s.broadcast, Message{Kind: kindOf(t), Title: title, Body: body, Priority: 0})
	}
}

// List mengembalikan satu halaman notifikasi milik pengguna (terbaru dulu).
func (s *NotificationService) List(userID, page, perPage int) ([]models.Notification, support.Page, error) {
	page, perPage = support.NormPage(page, perPage, 30, 100)
	p := support.Page{Page: page, PerPage: perPage}
	q := s.db.Model(&models.Notification{}).Where("user_id = ?", userID)
	if err := q.Count(&p.Total).Error; err != nil {
		return nil, p, err
	}
	var items []models.Notification
	err := q.Order("created_at DESC, id DESC").Limit(perPage).Offset(p.Offset()).Find(&items).Error
	return items, p, err
}

func (s *NotificationService) UnreadCount(userID int) (int64, error) {
	var n int64
	err := s.db.Model(&models.Notification{}).Where("user_id = ? AND read_at IS NULL", userID).Count(&n).Error
	return n, err
}

func (s *NotificationService) MarkRead(userID int, id string) (*models.Notification, error) {
	var n models.Notification
	if err := s.db.Where("id = ? AND user_id = ?", id, userID).First(&n).Error; err != nil {
		return nil, ErrNotFound
	}
	if n.ReadAt == nil {
		now := support.Now()
		n.ReadAt = &now
		s.db.Model(&n).Update("read_at", now)
	}
	return &n, nil
}

func (s *NotificationService) MarkAllRead(userID int) error {
	return s.db.Model(&models.Notification{}).Where("user_id = ? AND read_at IS NULL", userID).
		Update("read_at", support.Now()).Error
}

// ---------------------------------------------------------------- pekerja push

// RunPushWorker memproses antrean push sampai ctx selesai (padanan `queue:work`, tries=3).
func (s *NotificationService) RunPushWorker(ctx context.Context) { s.fcm.Run(ctx, s.db) }

var _ = time.Second
