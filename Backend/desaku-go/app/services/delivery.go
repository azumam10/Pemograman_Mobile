package services

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"desaku/app/models"
	"desaku/app/support"

	"gorm.io/gorm"
)

// Saluran pengiriman di luar aplikasi.
const (
	ChannelEmail    = "email"
	ChannelWhatsApp = "whatsapp"
)

// Jenis pesan. OTP/verifikasi berisi kode rahasia: isinya dihapus dari database setelah diproses.
const (
	KindOTP      = "otp"
	KindVerify   = "verify"
	KindStatus   = "status"
	KindAccount  = "account"
	KindActivity = "activity"
	KindNews     = "news"
)

func isSecretKind(k string) bool { return k == KindOTP || k == KindVerify }

// Sender mengirim satu pesan lewat satu saluran.
type Sender interface {
	Channel() string
	Send(ctx context.Context, to, subject, body string) error
}

// DeliveryOptions mengatur perilaku antrean.
type DeliveryOptions struct {
	Email             Sender
	WhatsApp          Sender
	BroadcastChannels []string      // saluran untuk siaran (kegiatan/pengumuman)
	EmailDailyLimit   int           // 0 = tanpa batas
	WADelay           time.Duration // jeda antar pesan WhatsApp
	Debug             bool
}

// DeliveryService = antrean pesan email/WhatsApp. Pesan disimpan di database (tidak hilang saat restart),
// dikirim oleh pekerja latar belakang dengan percobaan ulang, batas harian, dan jeda antar pesan.
type DeliveryService struct {
	db   *gorm.DB
	opt  DeliveryOptions
	wake chan struct{}
}

func NewDeliveryService(db *gorm.DB, opt DeliveryOptions) *DeliveryService {
	return &DeliveryService{db: db, opt: opt, wake: make(chan struct{}, 1)}
}

func (s *DeliveryService) sender(ch string) Sender {
	switch ch {
	case ChannelEmail:
		return s.opt.Email
	case ChannelWhatsApp:
		return s.opt.WhatsApp
	}
	return nil
}

// Message = isi pesan yang akan diantrekan.
type Message struct {
	Kind     string
	Title    string
	Body     string
	Priority int
	Expires  *time.Time
}

// recipient mengembalikan alamat tujuan pengguna pada saluran itu, bila saluran aktif dan diizinkan warga.
func (s *DeliveryService) recipient(u *models.User, ch string) (string, bool) {
	if s.sender(ch) == nil {
		return "", false
	}
	switch ch {
	case ChannelWhatsApp:
		if u.WhatsappOptOut || u.Phone == nil || *u.Phone == "" {
			return "", false
		}
		return "62" + *u.Phone, true
	case ChannelEmail:
		if u.EmailOptOut || !u.ContactEmailVerified() {
			return "", false
		}
		return *u.ContactEmail, true
	}
	return "", false
}

// Available true bila pengguna punya minimal satu saluran aktif dari daftar.
func (s *DeliveryService) Available(u *models.User, channels []string) bool {
	for _, ch := range channels {
		if _, ok := s.recipient(u, ch); ok {
			return true
		}
	}
	return false
}

func format(ch string, m Message) (subject, body string) {
	if ch == ChannelWhatsApp {
		return "", "*DesaKu* — " + m.Title + "\n" + m.Body
	}
	foot := "\n\n—\nPesan otomatis dari DesaKu. Anda dapat mematikan pemberitahuan email di menu Profil aplikasi."
	if isSecretKind(m.Kind) {
		foot = "\n\n—\nPesan otomatis dari DesaKu."
	}
	return "[DesaKu] " + m.Title, m.Body + foot
}

func (s *DeliveryService) enqueue(userID *int, ch, to string, m Message, fallback []string, maxAttempts int) {
	subject, body := format(ch, m)
	d := models.Delivery{
		UserID: userID, Channel: ch, Kind: m.Kind, Recipient: to, Subject: subject, Body: body,
		Priority: m.Priority, Status: "pending", MaxAttempts: maxAttempts,
		NextAttemptAt: support.Now(), ExpiresAt: m.Expires, Fallback: strings.Join(fallback, ","),
		CreatedAt: support.Now(),
	}
	if err := s.db.Create(&d).Error; err != nil {
		log.Printf("gagal mengantrekan pesan %s: %v", ch, err)
		return
	}
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

// ToChannels mengantrekan pesan ke SEMUA saluran yang tersedia bagi pengguna.
func (s *DeliveryService) ToChannels(u *models.User, channels []string, m Message) {
	for _, ch := range channels {
		if to, ok := s.recipient(u, ch); ok {
			s.enqueue(&u.ID, ch, to, m, nil, 4)
		}
	}
}

// ToFirst mengantrekan ke saluran pertama yang tersedia; saluran sisanya menjadi cadangan bila gagal.
// Mengembalikan false bila tidak ada saluran yang tersedia.
func (s *DeliveryService) ToFirst(u *models.User, channels []string, m Message) bool {
	for i, ch := range channels {
		if to, ok := s.recipient(u, ch); ok {
			s.enqueue(&u.ID, ch, to, m, channels[i+1:], 2)
			return true
		}
	}
	return false
}

// ToAddress mengantrekan ke alamat tertentu (mis. kode verifikasi ke email yang belum terverifikasi).
func (s *DeliveryService) ToAddress(userID int, ch, to string, m Message) bool {
	if s.sender(ch) == nil || s.codeQuotaExceeded(userID) {
		return false
	}
	s.enqueue(&userID, ch, to, m, nil, 2)
	return true
}

// Channels melaporkan saluran yang aktif di server ini.
func (s *DeliveryService) Channels() (whatsapp, email bool) {
	return s.sender(ChannelWhatsApp) != nil, s.sender(ChannelEmail) != nil
}

// maxCodesPerHour membatasi kode (OTP/konfirmasi) per pengguna per jam, agar nomor/email seseorang
// tidak bisa dibanjiri pesan oleh orang lain yang hanya tahu nomornya.
const maxCodesPerHour = 5

func (s *DeliveryService) codeQuotaExceeded(userID int) bool {
	var n int64
	s.db.Model(&models.Delivery{}).
		Where("user_id = ? AND kind IN ? AND created_at > ?", userID, []string{KindOTP, KindVerify}, support.Now().Add(-time.Hour)).
		Count(&n)
	return n >= maxCodesPerHour
}

// SendOTP mengirim kode ke WhatsApp dulu, lalu email bila WhatsApp tidak tersedia/gagal.
func (s *DeliveryService) SendOTP(u *models.User, code string) {
	if s.codeQuotaExceeded(u.ID) {
		log.Printf("OTP untuk user %d ditahan: melewati %d kode per jam", u.ID, maxCodesPerHour)
		return
	}
	exp := support.Now().Add(OTPTTL)
	m := Message{Kind: KindOTP, Priority: 10, Expires: &exp, Title: "Kode OTP",
		Body: fmt.Sprintf("Kode OTP Anda: %s\nBerlaku %d menit. Jangan bagikan kode ini kepada siapa pun, termasuk petugas desa.", code, int(OTPTTL.Minutes()))}
	if s.ToFirst(u, []string{ChannelWhatsApp, ChannelEmail}, m) {
		return
	}
	if s.opt.Debug { // tanpa saluran aktif: hanya mode pengembangan yang boleh mencatat kode
		log.Printf("OTP untuk user %d: %s (tidak ada saluran pengiriman aktif)", u.ID, code)
		return
	}
	log.Printf("OTP untuk user %d TIDAK terkirim: tidak ada saluran aktif (aktifkan EMAIL_DRIVER=smtp atau WHATSAPP_DRIVER=gateway)", u.ID)
}

// ---------------------------------------------------------------- pekerja

// Run memproses antrean sampai ctx selesai.
func (s *DeliveryService) Run(ctx context.Context) {
	tick := time.NewTicker(2 * time.Second)
	defer tick.Stop()
	prune := time.NewTicker(time.Hour)
	defer prune.Stop()
	for {
		s.ProcessDue(ctx)
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		case <-s.wake:
		case <-prune.C:
			s.prune()
		}
	}
}

// ProcessDue mengirim pesan yang sudah waktunya. Dipanggil pekerja; terbuka agar bisa diuji.
func (s *DeliveryService) ProcessDue(ctx context.Context) {
	for _, ch := range []string{ChannelEmail, ChannelWhatsApp} {
		if sd := s.sender(ch); sd != nil {
			s.processChannel(ctx, ch, sd)
		}
	}
}

func (s *DeliveryService) sentToday(ch string) int {
	n := time.Now().In(support.Location)
	start := time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, support.Location)
	var c int64
	s.db.Model(&models.Delivery{}).Where("channel = ? AND status = ? AND sent_at >= ?", ch, "sent", start).Count(&c)
	return int(c)
}

func (s *DeliveryService) processChannel(ctx context.Context, ch string, sd Sender) {
	now := support.Now()
	var due []models.Delivery
	s.db.Where("channel = ? AND status = ? AND next_attempt_at <= ?", ch, "pending", now).
		Order("priority DESC, id ASC").Limit(25).Find(&due)

	for i := range due {
		d := &due[i]
		if ctx.Err() != nil {
			return
		}
		if d.ExpiresAt != nil && support.Now().After(*d.ExpiresAt) {
			s.finish(d, "skipped", "kedaluwarsa sebelum terkirim")
			continue
		}
		// batas harian layanan gratis: sisanya ditunda ke hari berikutnya, bukan dibuang
		if ch == ChannelEmail && s.opt.EmailDailyLimit > 0 && s.sentToday(ch) >= s.opt.EmailDailyLimit {
			log.Printf("batas email harian (%d) tercapai; sisa antrean ditunda sampai besok", s.opt.EmailDailyLimit)
			return
		}

		err := sd.Send(ctx, d.Recipient, d.Subject, d.Body)
		d.Attempts++
		if err == nil {
			t := support.Now()
			d.SentAt = &t
			s.finish(d, "sent", "")
		} else if d.Attempts >= d.MaxAttempts {
			log.Printf("pengiriman %s #%d gagal permanen: %v", ch, d.ID, err)
			s.fallback(d)
			s.finish(d, "failed", err.Error())
		} else {
			wait := backoff(d.Attempts)
			if isSecretKind(d.Kind) {
				wait = 10 * time.Second // kode berlaku singkat
			}
			msg := trim(err.Error(), 480)
			d.LastError = &msg
			d.NextAttemptAt = support.Now().Add(wait)
			s.db.Model(d).Select("attempts", "last_error", "next_attempt_at").Updates(d)
		}

		if ch == ChannelWhatsApp && s.opt.WADelay > 0 { // jeda antar pesan: kurangi risiko nomor diblokir
			select {
			case <-ctx.Done():
				return
			case <-time.After(s.opt.WADelay):
			}
		}
	}
}

func backoff(attempt int) time.Duration {
	switch attempt {
	case 1:
		return time.Minute
	case 2:
		return 5 * time.Minute
	case 3:
		return 30 * time.Minute
	}
	return 2 * time.Hour
}

func trim(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}

// finish menutup satu pesan. Isi pesan berkode rahasia dihapus supaya OTP tidak tersimpan di database.
func (s *DeliveryService) finish(d *models.Delivery, status, errMsg string) {
	d.Status = status
	if errMsg != "" {
		m := trim(errMsg, 480)
		d.LastError = &m
	}
	if isSecretKind(d.Kind) {
		d.Body = "[dihapus]"
	}
	s.db.Model(d).Select("status", "attempts", "last_error", "sent_at", "body").Updates(d)
}

// fallback mengantrekan saluran cadangan setelah saluran utama gagal permanen.
func (s *DeliveryService) fallback(d *models.Delivery) {
	if d.Fallback == "" || d.UserID == nil {
		return
	}
	var u models.User
	if err := s.db.First(&u, *d.UserID).Error; err != nil {
		return
	}
	rest := strings.Split(d.Fallback, ",")
	for i, ch := range rest {
		if to, ok := s.recipient(&u, ch); ok {
			// pesan dibentuk ulang dari isi asli (belum dihapus) untuk saluran cadangan
			m := Message{Kind: d.Kind, Priority: d.Priority, Expires: d.ExpiresAt, Title: titleFrom(d), Body: bodyFrom(d)}
			s.enqueue(d.UserID, ch, to, m, rest[i+1:], 2)
			return
		}
	}
}

// titleFrom/bodyFrom mengambil judul dan isi dari baris antrean yang sudah diformat.
func titleFrom(d *models.Delivery) string {
	if d.Subject != "" {
		return strings.TrimPrefix(d.Subject, "[DesaKu] ")
	}
	body := strings.TrimPrefix(d.Body, "*DesaKu* — ")
	if i := strings.IndexByte(body, '\n'); i >= 0 {
		return body[:i]
	}
	return body
}

func bodyFrom(d *models.Delivery) string {
	body := d.Body
	if i := strings.Index(body, "\n\n—\n"); i >= 0 {
		body = body[:i]
	}
	if d.Subject == "" { // format WhatsApp: baris pertama = judul
		if i := strings.IndexByte(body, '\n'); i >= 0 {
			return body[i+1:]
		}
	}
	return body
}

// prune membuang catatan lama agar tabel tidak membesar tanpa batas.
func (s *DeliveryService) prune() {
	s.db.Where("status IN ? AND created_at < ?", []string{"sent", "skipped"}, support.Now().AddDate(0, 0, -30)).Delete(&models.Delivery{})
	s.db.Where("status = ? AND created_at < ?", "failed", support.Now().AddDate(0, 0, -90)).Delete(&models.Delivery{})
}

// ---------------------------------------------------------------- tampilan admin

// MaskRecipient: lihat support.MaskRecipient.
func MaskRecipient(ch, to string) string { return support.MaskRecipient(ch, to) }

type DeliveryFilter struct{ Status, Channel string }

func (s *DeliveryService) List(f DeliveryFilter, page, perPage int) ([]models.Delivery, support.Page, error) {
	page, perPage = support.NormPage(page, perPage, 20, 100)
	p := support.Page{Page: page, PerPage: perPage}
	q := s.db.Model(&models.Delivery{})
	if f.Status != "" {
		q = q.Where("status = ?", strings.ToLower(f.Status))
	}
	if f.Channel != "" {
		q = q.Where("channel = ?", strings.ToLower(f.Channel))
	}
	if err := q.Count(&p.Total).Error; err != nil {
		return nil, p, err
	}
	var items []models.Delivery
	err := q.Order("id DESC").Limit(perPage).Offset(p.Offset()).Find(&items).Error
	return items, p, err
}

// Retry menjadwalkan ulang pesan yang gagal (mis. setelah kredensial SMTP diperbaiki).
func (s *DeliveryService) Retry(id int) (*models.Delivery, error) {
	var d models.Delivery
	if err := s.db.First(&d, id).Error; err != nil {
		return nil, ErrNotFound
	}
	if d.Status != "failed" {
		return nil, support.Business("Hanya pesan yang gagal yang dapat dicoba ulang.")
	}
	if isSecretKind(d.Kind) {
		return nil, support.Business("Pesan berisi kode OTP tidak dapat dikirim ulang. Minta kode baru.")
	}
	d.Status, d.Attempts, d.LastError, d.NextAttemptAt = "pending", 0, nil, support.Now()
	if err := s.db.Model(&d).Select("status", "attempts", "last_error", "next_attempt_at").Updates(&d).Error; err != nil {
		return nil, err
	}
	select {
	case s.wake <- struct{}{}:
	default:
	}
	return &d, nil
}

// Stats = ringkasan untuk dashboard admin.
func (s *DeliveryService) Stats() (pending, failed int) {
	var p, f int64
	s.db.Model(&models.Delivery{}).Where("status = ?", "pending").Count(&p)
	s.db.Model(&models.Delivery{}).Where("status = ?", "failed").Count(&f)
	return int(p), int(f)
}
