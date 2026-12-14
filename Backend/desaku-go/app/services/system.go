package services

import (
	"runtime"
	"time"

	"desaku/app/enums"
	"desaku/app/models"
	"desaku/app/support"

	"gorm.io/gorm"
)

// SystemMeta = keterangan proses yang diisi saat boot (tanpa rahasia).
type SystemMeta struct {
	Env, DBDriver string
	Debug         bool
	Playground    bool
}

type SystemCount struct {
	Label string
	Value int
}

type DeliveryStat struct {
	Channel, Status string
	Count           int
}

// SystemInfo = ringkasan kondisi sistem untuk Super Admin. Tidak memuat kata sandi, kunci, atau token.
type SystemInfo struct {
	AppEnv, GoVersion, DBDriver string
	Debug, Playground           bool
	FCMEnabled                  bool
	WhatsappEnabled             bool
	EmailEnabled                bool
	UptimeSeconds               int
	StartedAt                   time.Time
	Counts                      []SystemCount
	DeliveryStats               []DeliveryStat
}

type SystemService struct {
	db       *gorm.DB
	meta     SystemMeta
	started  time.Time
	delivery *DeliveryService
	fcm      *FCM
}

func (s *SystemService) Info() (*SystemInfo, error) {
	wa, em := s.delivery.Channels()
	info := &SystemInfo{
		AppEnv: s.meta.Env, GoVersion: runtime.Version(), DBDriver: s.meta.DBDriver, Debug: s.meta.Debug,
		Playground: s.meta.Playground, FCMEnabled: s.fcm.Enabled(), WhatsappEnabled: wa, EmailEnabled: em,
		UptimeSeconds: int(time.Since(s.started).Seconds()), StartedAt: s.started,
	}
	count := func(label string, model any, cond string, args ...any) {
		var n int64
		s.db.Model(model).Where(cond, args...).Count(&n)
		info.Counts = append(info.Counts, SystemCount{Label: label, Value: int(n)})
	}
	count("Warga terverifikasi", &models.User{}, "role = ? AND verification_status = ?", enums.RoleResident, enums.VerificationVerified)
	count("Warga menunggu verifikasi", &models.User{}, "role = ? AND verification_status = ?", enums.RoleResident, enums.VerificationPending)
	count("Pegawai aktif", &models.User{}, "role <> ? AND disabled_at IS NULL", enums.RoleResident)
	count("Akun dinonaktifkan", &models.User{}, "disabled_at IS NOT NULL")
	count("Sesi login aktif", &models.PersonalAccessToken{}, "1 = 1")
	count("Program bantuan", &models.AidProgram{}, "1 = 1")
	count("Pengajuan bantuan", &models.AidApplication{}, "1 = 1")
	count("Kegiatan", &models.Activity{}, "1 = 1")
	count("Berita & pengumuman", &models.News{}, "1 = 1")

	var rows []DeliveryStat
	s.db.Model(&models.Delivery{}).Select("channel, status, COUNT(*) AS count").
		Where("created_at >= ?", support.Now().AddDate(0, 0, -30)).Group("channel, status").Scan(&rows)
	info.DeliveryStats = rows
	return info, nil
}
