// Package services berisi aturan bisnis (padanan app/Services di Laravel).
// Controller REST dan resolver GraphQL sama-sama tipis dan memanggil service ini,
// sehingga kedua pintu masuk berperilaku identik.
package services

import (
	"errors"
	"strconv"

	"desaku/app/models"
	"desaku/app/support"

	"gorm.io/gorm"
)

var (
	ErrNotFound        = errors.New("data tidak ditemukan")
	ErrUnauthenticated = errors.New("Unauthenticated.")
	ErrForbidden       = errors.New("Anda tidak memiliki akses.")
)

func itoa(i int) string { return strconv.Itoa(i) }

// Services = wadah semua service (padanan service container Laravel).
type Services struct {
	DB            *gorm.DB
	Storage       *Storage
	FCM           *FCM
	Delivery      *DeliveryService
	Notifications *NotificationService
	Logs          *LogService
	Auth          *AuthService
	OTP           *OTPService
	Profile       *ProfileService
	News          *NewsService
	Activities    *ActivityService
	Aid           *AidService
	Residents     *ResidentService
	Admins        *AdminUserService
	Dashboard     *DashboardService
	System        *SystemService
}

type Options struct {
	StoragePath    string
	FCMProjectID   string
	FCMCredentials string
	Debug          bool
	Delivery       DeliveryOptions
	Meta           SystemMeta
}

func New(db *gorm.DB, o Options) *Services {
	s := &Services{DB: db}
	s.Storage = NewStorage(o.StoragePath)
	s.FCM = NewFCM(o.FCMProjectID, o.FCMCredentials)
	s.Delivery = NewDeliveryService(db, o.Delivery)
	s.Notifications = NewNotificationService(db, s.FCM, s.Delivery, o.Delivery.BroadcastChannels)
	s.Logs = &LogService{db: db}
	s.OTP = &OTPService{db: db}
	s.Auth = &AuthService{db: db, otp: s.OTP, delivery: s.Delivery, debug: o.Debug}
	s.Profile = &ProfileService{db: db, storage: s.Storage, otp: s.OTP, delivery: s.Delivery}
	s.News = &NewsService{db: db, storage: s.Storage, logs: s.Logs, notify: s.Notifications}
	s.Activities = &ActivityService{db: db, logs: s.Logs, notify: s.Notifications}
	s.Aid = &AidService{db: db, storage: s.Storage, logs: s.Logs, notify: s.Notifications}
	s.Residents = &ResidentService{db: db, logs: s.Logs, notify: s.Notifications}
	s.Admins = &AdminUserService{db: db, logs: s.Logs}
	s.Dashboard = &DashboardService{db: db}
	s.System = &SystemService{db: db, meta: o.Meta, started: support.Now(), delivery: s.Delivery, fcm: s.FCM}
	return s
}

// ---------------------------------------------------------------- log aktivitas admin (FR-30)

type LogService struct{ db *gorm.DB }

// Record mencatat satu aksi admin. subjectType/subjectID boleh kosong.
func (l *LogService) Record(admin *models.User, action, description string, subjectType string, subjectID int) {
	e := models.ActivityLog{Action: action, Description: description, CreatedAt: support.Now()}
	if admin != nil {
		e.AdminID = &admin.ID
	}
	if subjectType != "" {
		e.SubjectType = &subjectType
		e.SubjectID = &subjectID
	}
	l.db.Create(&e)
}

func (l *LogService) List(page, perPage int) ([]models.ActivityLog, support.Page, error) {
	page, perPage = support.NormPage(page, perPage, 25, 100)
	p := support.Page{Page: page, PerPage: perPage}
	if err := l.db.Model(&models.ActivityLog{}).Count(&p.Total).Error; err != nil {
		return nil, p, err
	}
	var items []models.ActivityLog
	err := l.db.Preload("Admin").Order("id DESC").Limit(perPage).Offset(p.Offset()).Find(&items).Error
	return items, p, err
}
