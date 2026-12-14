package tests

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"desaku/app/enums"
	"desaku/app/models"
	"desaku/app/services"
	"desaku/app/support"
)

// fakeSender merekam pesan; failN = berapa kali pertama dibuat gagal.
type fakeSender struct {
	ch    string
	mu    sync.Mutex
	sent  []string // "tujuan|isi"
	failN int
}

func (f *fakeSender) Channel() string { return f.ch }
func (f *fakeSender) Send(_ context.Context, to, subject, body string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.failN > 0 {
		f.failN--
		return errors.New("gateway mati")
	}
	f.sent = append(f.sent, to+"|"+subject+body)
	return nil
}
func (f *fakeSender) all() string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return strings.Join(f.sent, "\n")
}
func (f *fakeSender) count() int { f.mu.Lock(); defer f.mu.Unlock(); return len(f.sent) }

type chans struct{ wa, mail *fakeSender }

func deliveryEnv(t *testing.T, dailyLimit int) (*env, *chans) {
	c := &chans{wa: &fakeSender{ch: "whatsapp"}, mail: &fakeSender{ch: "email"}}
	e := newEnvWith(t, func(o *services.Options) {
		o.Delivery = services.DeliveryOptions{Email: c.mail, WhatsApp: c.wa, BroadcastChannels: []string{"email"}, EmailDailyLimit: dailyLimit}
	})
	return e, c
}

func (e *env) process() { e.svc.Delivery.ProcessDue(context.Background()) }

// dueNow memajukan jadwal percobaan ulang agar tes tidak perlu menunggu.
func (e *env) dueNow() {
	e.db.Model(&models.Delivery{}).Where("status = ?", "pending").Update("next_attempt_at", support.Now().Add(-time.Second))
}

func (e *env) verifiedEmail(u *models.User, addr string) {
	now := support.Now()
	e.db.Model(u).Updates(map[string]any{"contact_email": addr, "contact_email_verified_at": now})
	u.ContactEmail, u.ContactEmailVerifiedAt = &addr, &now
}

var sixDigits = regexp.MustCompile(`\b\d{6}\b`)

func TestOTPDikirimLewatWhatsAppDanKodeTidakMenetapDiDatabase(t *testing.T) {
	e, c := deliveryEnv(t, 0)
	e.resident("Siti", "3603010101900011", "81234567890", enums.VerificationVerified)

	r := e.do("POST", "/api/v1/auth/forgot-password", "", map[string]any{"phone": "081234567890"})
	if r.Status != 200 {
		t.Fatalf("status %d: %s", r.Status, r.Raw)
	}
	e.process()

	if c.wa.count() != 1 || !strings.HasPrefix(c.wa.all(), "6281234567890|") {
		t.Fatalf("OTP harus ke WhatsApp 6281234567890, dapat: %q", c.wa.all())
	}
	code := sixDigits.FindString(c.wa.all())
	if code == "" {
		t.Fatalf("kode 6 digit tidak ada di pesan: %q", c.wa.all())
	}
	if c.mail.count() != 0 {
		t.Fatal("email tidak boleh dikirim bila WhatsApp berhasil")
	}
	// kode yang dikirim benar-benar valid
	r = e.do("POST", "/api/v1/auth/reset-password", "", map[string]any{"phone": "081234567890", "code": code, "password": "sandibaru123", "password_confirmation": "sandibaru123"})
	if r.Status != 200 {
		t.Fatalf("reset dengan kode yang dikirim gagal: %d %s", r.Status, r.Raw)
	}
	// kode rahasia tidak boleh tersisa di antrean
	var d models.Delivery
	e.db.First(&d)
	if d.Status != "sent" || strings.Contains(d.Body, code) {
		t.Fatalf("isi OTP harus dihapus setelah diproses: status=%s body=%q", d.Status, d.Body)
	}
}

func TestOTPCadanganEmailBilaWhatsAppGagal(t *testing.T) {
	e, c := deliveryEnv(t, 0)
	u := e.resident("Siti", "3603010101900012", "81234567891", enums.VerificationVerified)
	e.verifiedEmail(u, "siti@example.com")
	c.wa.failN = 99

	e.do("POST", "/api/v1/auth/forgot-password", "", map[string]any{"phone": "081234567891"})
	e.process() // percobaan 1 gagal
	e.dueNow()
	e.process() // percobaan 2 gagal -> gagal permanen -> cadangan email dibuat
	e.process() // email terkirim

	if c.mail.count() != 1 || !strings.HasPrefix(c.mail.all(), "siti@example.com|") {
		t.Fatalf("OTP harus pindah ke email, dapat: %q", c.mail.all())
	}
	if sixDigits.FindString(c.mail.all()) == "" {
		t.Fatal("kode OTP tidak ada di email cadangan")
	}
}

func TestOTPNomorTidakTerdaftarTidakMengirimApaPun(t *testing.T) {
	e, c := deliveryEnv(t, 0)
	r := e.do("POST", "/api/v1/auth/forgot-password", "", map[string]any{"phone": "085555555555"})
	if r.Status != 200 {
		t.Fatalf("respons harus sama untuk nomor tak terdaftar, dapat %d", r.Status)
	}
	e.process()
	if c.wa.count()+c.mail.count() != 0 {
		t.Fatal("tidak boleh ada pesan untuk nomor tak terdaftar")
	}
}

func TestStatusBantuanDikirimKeWhatsAppLaluEmailBilaOptOut(t *testing.T) {
	e, c := deliveryEnv(t, 0)
	admin := e.staff("a@x.id", enums.RoleAdmin)
	warga := e.resident("Budi", "3603010101900013", "81234567892", enums.VerificationVerified)
	e.verifiedEmail(warga, "budi@example.com")
	prog := e.program("Bantuan Pangan", true)
	app := models.AidApplication{UserID: warga.ID, AidProgramID: prog.ID, Status: enums.AppSent}
	if err := e.db.Create(&app).Error; err != nil {
		t.Fatal(err)
	}

	if _, err := e.svc.Aid.ChangeStatus(admin, app.ID, enums.AppApproved, nil); err != nil {
		t.Fatal(err)
	}
	e.process()
	if c.wa.count() != 1 || !strings.Contains(c.wa.all(), "Disetujui") || c.mail.count() != 0 {
		t.Fatalf("status harus ke WhatsApp saja: wa=%q mail=%q", c.wa.all(), c.mail.all())
	}

	// warga mematikan WhatsApp -> pindah ke email
	if _, err := e.svc.Profile.SetNotificationPrefs(warga, false, true); err != nil {
		t.Fatal(err)
	}
	app2 := models.AidApplication{UserID: warga.ID, AidProgramID: e.program("Bantuan Tunai", true).ID, Status: enums.AppSent}
	e.db.Create(&app2)
	e.svc.Aid.ChangeStatus(admin, app2.ID, enums.AppApproved, nil)
	e.process()
	if c.mail.count() != 1 || c.wa.count() != 1 {
		t.Fatalf("setelah opt-out WhatsApp, kabar harus lewat email: wa=%d mail=%d", c.wa.count(), c.mail.count())
	}
}

func TestEmailBelumTerverifikasiTidakDipakai(t *testing.T) {
	e, c := deliveryEnv(t, 0)
	admin := e.staff("a@x.id", enums.RoleAdmin)
	warga := e.resident("Budi", "3603010101900014", "81234567893", enums.VerificationVerified)
	// email diisi tetapi belum dikonfirmasi; WhatsApp dimatikan
	e.db.Model(warga).Updates(map[string]any{"contact_email": "orang-lain@example.com", "whatsapp_opt_out": true})
	prog := e.program("Bantuan", true)
	app := models.AidApplication{UserID: warga.ID, AidProgramID: prog.ID, Status: enums.AppSent}
	e.db.Create(&app)
	e.svc.Aid.ChangeStatus(admin, app.ID, enums.AppApproved, nil)
	e.process()
	if c.mail.count() != 0 {
		t.Fatalf("email yang belum dikonfirmasi tidak boleh menerima kabar bantuan: %q", c.mail.all())
	}
}

func TestSiaranKegiatanHanyaLewatSalurannSiaranDanBukanWhatsApp(t *testing.T) {
	e, c := deliveryEnv(t, 0)
	admin := e.staff("a@x.id", enums.RoleAdmin)
	w1 := e.resident("A", "3603010101900015", "81234567894", enums.VerificationVerified)
	w2 := e.resident("B", "3603010101900016", "81234567895", enums.VerificationVerified)
	e.resident("C-belum-verifikasi", "3603010101900017", "81234567896", enums.VerificationPending)
	e.verifiedEmail(w1, "a@example.com")
	e.verifiedEmail(w2, "b@example.com")

	_, err := e.svc.Activities.Create(admin, services.ActivityInput{Title: "Gotong Royong", Description: "d", StartsAt: support.Now().Add(72 * time.Hour),
		Location: "Balai", Organizer: "RW", Category: "sosial", Quota: 10})
	if err != nil {
		t.Fatal(err)
	}
	e.process()
	if c.mail.count() != 2 {
		t.Fatalf("siaran harus ke 2 warga terverifikasi ber-email, dapat %d", c.mail.count())
	}
	if c.wa.count() != 0 {
		t.Fatal("siaran massal tidak boleh memakai WhatsApp bila tidak dikonfigurasi sebagai saluran siaran")
	}
}

func TestBatasEmailHarianMenundaSisanyaBukanMembuang(t *testing.T) {
	e, c := deliveryEnv(t, 2)
	for i, n := range []string{"3603010101900021", "3603010101900022", "3603010101900023"} {
		u := e.resident("W", n, "8123456780"+string(rune('0'+i)), enums.VerificationVerified)
		e.verifiedEmail(u, "w"+string(rune('0'+i))+"@example.com")
		e.svc.Delivery.ToChannels(u, []string{"email"}, services.Message{Kind: services.KindNews, Title: "Info", Body: "isi"})
	}
	e.process()
	if c.mail.count() != 2 {
		t.Fatalf("batas 2/hari: terkirim %d", c.mail.count())
	}
	var pending int64
	e.db.Model(&models.Delivery{}).Where("status = ?", "pending").Count(&pending)
	if pending != 1 {
		t.Fatalf("sisa 1 pesan harus tetap antre, bukan hilang; pending=%d", pending)
	}
}

func TestVerifikasiEmailKontak(t *testing.T) {
	e, c := deliveryEnv(t, 0)
	u := e.resident("Siti", "3603010101900031", "81234567897", enums.VerificationVerified)

	if err := e.svc.Profile.RequestEmailVerification(u, "bukan-email"); err == nil {
		t.Fatal("email tidak valid harus ditolak")
	}
	if err := e.svc.Profile.RequestEmailVerification(u, " Siti@Example.com "); err != nil {
		t.Fatal(err)
	}
	if u.ContactEmailVerified() {
		t.Fatal("email belum boleh aktif sebelum dikonfirmasi")
	}
	e.process()
	code := sixDigits.FindString(c.mail.all())
	if code == "" || !strings.HasPrefix(c.mail.all(), "siti@example.com|") {
		t.Fatalf("kode konfirmasi harus dikirim ke email (huruf kecil): %q", c.mail.all())
	}
	if _, err := e.svc.Profile.ConfirmEmail(u, "000000"); err == nil {
		t.Fatal("kode salah harus ditolak")
	}
	if _, err := e.svc.Profile.ConfirmEmail(u, code); err != nil {
		t.Fatal(err)
	}
	if !u.ContactEmailVerified() {
		t.Fatal("email harus aktif setelah kode benar")
	}
	// mengganti email membatalkan status terverifikasi
	e.svc.Profile.RequestEmailVerification(u, "baru@example.com")
	if u.ContactEmailVerified() {
		t.Fatal("email baru harus dikonfirmasi ulang")
	}
}

func TestSMTPMenolakInjeksiHeader(t *testing.T) {
	s := services.NewSMTPSender(services.SMTPConfig{Host: "127.0.0.1", Port: "1", Encryption: "none", FromAddress: "x@desaku.id", FromName: "DesaKu"})
	err := s.Send(context.Background(), "korban@example.com\r\nBcc: penjahat@example.com", "subjek", "isi")
	if err == nil || !strings.Contains(err.Error(), "tidak valid") {
		t.Fatalf("alamat dengan CRLF harus ditolak sebelum koneksi, dapat: %v", err)
	}
}

func TestGatewayWhatsApp(t *testing.T) {
	var gotAuth, gotTarget, gotMsg, gotCC string
	reply := `{"status":true}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		gotAuth, gotTarget, gotMsg, gotCC = r.Header.Get("Authorization"), r.PostFormValue("target"), r.PostFormValue("message"), r.PostFormValue("countryCode")
		w.Write([]byte(reply))
	}))
	defer srv.Close()
	g := services.NewGatewaySender(services.GatewayConfig{URL: srv.URL, Token: "rahasia", AuthHeader: "Authorization",
		TargetField: "target", MessageField: "message", Extra: services.ParseExtra("countryCode=62")})

	if err := g.Send(context.Background(), "6281234567890", "", "halo"); err != nil {
		t.Fatal(err)
	}
	if gotAuth != "rahasia" || gotTarget != "6281234567890" || gotMsg != "halo" || gotCC != "62" {
		t.Fatalf("permintaan gateway keliru: %q %q %q %q", gotAuth, gotTarget, gotMsg, gotCC)
	}
	reply = `{"status":false,"reason":"device disconnected"}`
	if err := g.Send(context.Background(), "6281234567890", "", "halo"); err == nil {
		t.Fatal("HTTP 200 dengan status:false harus dianggap gagal")
	}
}

func TestMaskRecipient(t *testing.T) {
	if got := services.MaskRecipient("email", "budi.santoso@gmail.com"); got != "bu•••@gmail.com" {
		t.Fatal(got)
	}
	if got := services.MaskRecipient("whatsapp", "6281234567890"); got != "6281•••••890" {
		t.Fatal(got)
	}
}

func TestGraphQLEmailKontakDanAntreanAdmin(t *testing.T) {
	e, c := deliveryEnv(t, 0)
	warga := e.resident("Siti", "3603010101900041", "81234567898", enums.VerificationVerified)
	wTok := e.token(warga)
	admin := e.staff("a@x.id", enums.RoleAdmin)
	aTok := e.token(admin)
	konten := e.staff("k@x.id", enums.RoleContentAdmin)
	kTok := e.token(konten)

	d, code, _ := e.gql(wTok, `query { deliveryChannels { whatsapp email } }`, nil)
	if code != "" || path(d, "deliveryChannels", "email") != true {
		t.Fatalf("saluran harus terbaca: %v %s", d, code)
	}
	d, code, _ = e.gql(wTok, `mutation { requestEmailVerification(email:"siti@example.com") { message } }`, nil)
	if code != "" {
		t.Fatalf("request email: %v %s", d, code)
	}
	e.process()
	otp := sixDigits.FindString(c.mail.all())
	d, code, _ = e.gql(wTok, `mutation($c:String!){ confirmEmail(code:$c) { contactEmail contactEmailVerified notifyEmail notifyWhatsapp } }`, map[string]any{"c": otp})
	if code != "" || path(d, "confirmEmail", "contactEmailVerified") != true || path(d, "confirmEmail", "contactEmail") != "siti@example.com" {
		t.Fatalf("konfirmasi: %v %s", d, code)
	}
	d, _, _ = e.gql(wTok, `mutation { setNotificationPrefs(whatsapp:false, email:true) { notifyWhatsapp notifyEmail } }`, nil)
	if path(d, "setNotificationPrefs", "notifyWhatsapp") != false {
		t.Fatalf("preferensi: %v", d)
	}

	// admin melihat antrean dengan tujuan tersamar dan tanpa isi pesan
	d, code, _ = e.gql(aTok, `query { deliveries { pending failed items { channel kind recipientMasked status } } }`, nil)
	if code != "" {
		t.Fatalf("deliveries: %v %s", d, code)
	}
	raw := toJSON(d)
	if strings.Contains(raw, "siti@example.com") || !strings.Contains(raw, "si•••@example.com") {
		t.Fatalf("tujuan harus tersamar: %s", raw)
	}
	// warga & admin konten tidak boleh melihat antrean
	for _, tok := range []string{wTok, kTok} {
		_, code, _ = e.gql(tok, `query { deliveries { pending } }`, nil)
		if code != "FORBIDDEN" {
			t.Fatalf("antrean pengiriman hanya untuk admin penuh, dapat %q", code)
		}
	}
}

func TestBatasKodePerJamMelindungiNomorWarga(t *testing.T) {
	e, c := deliveryEnv(t, 0)
	e.resident("Siti", "3603010101900051", "81234567899", enums.VerificationVerified)
	for i := 0; i < 8; i++ {
		e.svc.Auth.ForgotPassword("081234567899")
	}
	e.process()
	if n := c.wa.count(); n != 5 {
		t.Fatalf("maksimal 5 kode per jam per warga, terkirim %d", n)
	}
}

func toJSON(v any) string { b, _ := json.Marshal(v); return string(b) }
