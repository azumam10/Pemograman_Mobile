package services

import (
	"crypto/rand"
	"errors"
	"math/big"
	"strconv"
	"strings"
	"time"

	"desaku/app/enums"
	"desaku/app/models"
	"desaku/app/support"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthService struct {
	db       *gorm.DB
	otp      *OTPService
	delivery *DeliveryService
	debug    bool
}

// BcryptCost: biaya hash kata sandi. Pengujian menurunkannya agar cepat.
var BcryptCost = 12

func HashPassword(p string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(p), BcryptCost)
	return string(b), err
}

func CheckPassword(hash, p string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(p)) == nil
}

// ---------------------------------------------------------------- token

// IssueToken membuat token baru untuk pengguna. Token asli hanya dikembalikan sekali.
func (s *AuthService) IssueToken(userID int, name string) (string, error) {
	plain := support.RandomToken(32)
	t := models.PersonalAccessToken{UserID: userID, Name: name, TokenHash: support.HashToken(plain), CreatedAt: support.Now()}
	if err := s.db.Create(&t).Error; err != nil {
		return "", err
	}
	return plain, nil
}

// Authenticate memetakan token Bearer ke pengguna.
func (s *AuthService) Authenticate(plain string) (*models.User, *models.PersonalAccessToken, error) {
	var t models.PersonalAccessToken
	if err := s.db.Where("token_hash = ?", support.HashToken(plain)).First(&t).Error; err != nil {
		return nil, nil, ErrUnauthenticated
	}
	var u models.User
	if err := s.db.First(&u, t.UserID).Error; err != nil || u.IsDisabled() {
		return nil, nil, ErrUnauthenticated
	}
	// tandai pemakaian paling banyak sekali per menit agar tidak menulis di tiap permintaan
	if t.LastUsedAt == nil || time.Since(*t.LastUsedAt) > time.Minute {
		now := support.Now()
		s.db.Model(&t).Update("last_used_at", now)
	}
	return &u, &t, nil
}

func (s *AuthService) Logout(tokenID int) error {
	return s.db.Delete(&models.PersonalAccessToken{}, tokenID).Error
}

// ---------------------------------------------------------------- registrasi & login

type RegisterInput struct {
	Name, NIK, KK, Phone, Password string
}

// Register FR-01..FR-03: akun baru berstatus "menunggu verifikasi".
func (s *AuthService) Register(in RegisterInput) (*models.User, string, error) {
	in.Phone = support.NormalizePhone(in.Phone)
	v := support.NewValidator()
	if v.Required("name", "Nama", in.Name) {
		v.MaxLen("name", "Nama", in.Name, 100)
	}
	if v.Required("nik", "NIK", in.NIK) {
		v.Digits("nik", "NIK", in.NIK, 16)
		if !v.Has("nik") {
			if s.NikTaken(in.NIK) {
				v.Add("nik", "NIK sudah terdaftar pada akun lain. Hubungi kantor desa bila ini kesalahan.")
			}
		}
	}
	if v.Required("kk", "Nomor KK", in.KK) {
		v.Digits("kk", "Nomor KK", in.KK, 16)
	}
	if v.Required("phone", "Nomor HP", in.Phone) {
		v.Phone("phone", "Nomor HP", in.Phone)
		if !v.Has("phone") && s.phoneTaken(in.Phone, 0) {
			v.Add("phone", "Nomor HP sudah terdaftar pada akun lain.")
		}
	}
	if v.Required("password", "Kata sandi", in.Password) {
		v.MinLen("password", "Kata sandi", in.Password, 8)
		v.MaxLen("password", "Kata sandi", in.Password, 100)
	}
	if err := v.Err(); err != nil {
		return nil, "", err
	}

	hash, err := HashPassword(in.Password)
	if err != nil {
		return nil, "", err
	}
	nikHash := support.HashNIK(in.NIK)
	u := models.User{
		Name: strings.TrimSpace(in.Name), NIK: in.NIK, NIKHash: &nikHash, KK: in.KK, Phone: &in.Phone,
		Password: hash, Role: enums.RoleResident, VerificationStatus: enums.VerificationPending,
	}
	if err := s.db.Create(&u).Error; err != nil {
		// balapan: dua permintaan dengan NIK/HP sama bersamaan → ditangkap unique index
		if isDuplicate(err) {
			vv := support.NewValidator()
			vv.Add("nik", "NIK atau nomor HP sudah terdaftar pada akun lain.")
			return nil, "", vv.Err()
		}
		return nil, "", err
	}
	tok, err := s.IssueToken(u.ID, "mobile")
	return &u, tok, err
}

func isDuplicate(err error) bool {
	m := strings.ToLower(err.Error())
	return strings.Contains(m, "duplicate") || strings.Contains(m, "unique constraint")
}

// NikTaken true bila NIK sudah dipakai akun lain.
func (s *AuthService) NikTaken(nik string) bool {
	var n int64
	s.db.Model(&models.User{}).Where("nik_hash = ?", support.HashNIK(nik)).Count(&n)
	return n > 0
}

func (s *AuthService) phoneTaken(phone string, exceptID int) bool {
	var n int64
	s.db.Model(&models.User{}).Where("phone = ? AND id <> ?", phone, exceptID).Count(&n)
	return n > 0
}

// Login FR-05: masuk memakai NIK atau nomor HP (hanya warga).
func (s *AuthService) Login(identifier, password string) (*models.User, string, error) {
	v := support.NewValidator()
	v.Required("identifier", "Identitas", identifier)
	v.Required("password", "Kata sandi", password)
	if err := v.Err(); err != nil {
		return nil, "", err
	}
	id := support.OnlyDigits(identifier)
	var u models.User
	var err error
	if len(id) == 16 {
		err = s.db.Where("nik_hash = ?", support.HashNIK(id)).First(&u).Error
	} else {
		err = s.db.Where("phone = ?", support.NormalizePhone(id)).First(&u).Error
	}
	bad := support.Business("NIK / nomor HP atau kata sandi salah.", 401)
	if err != nil || !u.IsResident() || !CheckPassword(u.Password, password) {
		return nil, "", bad
	}
	if u.IsDisabled() {
		return nil, "", support.Business("Akun Anda dinonaktifkan. Hubungi admin desa.", 403)
	}
	tok, err := s.IssueToken(u.ID, "mobile")
	return &u, tok, err
}

// AdminLogin: masuk admin memakai email (panel admin / GraphQL).
func (s *AuthService) AdminLogin(email, password string) (*models.User, string, error) {
	v := support.NewValidator()
	if v.Required("email", "Email", email) {
		v.Email("email", "Email", email)
	}
	v.Required("password", "Kata sandi", password)
	if err := v.Err(); err != nil {
		return nil, "", err
	}
	var u models.User
	err := s.db.Where("email = ?", strings.ToLower(strings.TrimSpace(email))).First(&u).Error
	if err != nil || !u.IsStaff() || !CheckPassword(u.Password, password) {
		return nil, "", support.Business("Email atau kata sandi salah.", 401)
	}
	if u.IsDisabled() {
		return nil, "", support.Business("Akun dinonaktifkan. Hubungi Super Admin.", 403)
	}
	tok, err := s.IssueToken(u.ID, "admin")
	return &u, tok, err
}

// ---------------------------------------------------------------- OTP / reset sandi

// ForgotPassword: respons sama baik nomor terdaftar maupun tidak (nomor warga tidak bisa ditebak).
// Kode dikembalikan hanya saat mode debug.
func (s *AuthService) ForgotPassword(phone string) (*string, error) {
	phone = support.NormalizePhone(phone)
	v := support.NewValidator()
	if v.Required("phone", "Nomor HP", phone) {
		v.Phone("phone", "Nomor HP", phone)
	}
	if err := v.Err(); err != nil {
		return nil, err
	}
	var u models.User
	if err := s.db.Where("role = ? AND phone = ? AND disabled_at IS NULL", enums.RoleResident, phone).First(&u).Error; err != nil {
		return nil, nil // respons sama untuk nomor yang tidak terdaftar
	}
	code, err := s.otp.Send(phone, "reset_password")
	if err != nil {
		return nil, err
	}
	s.delivery.SendOTP(&u, code) // WhatsApp, cadangan email; antrean di latar belakang (respons tidak melambat)
	if s.debug {
		return &code, nil
	}
	return nil, nil
}

func (s *AuthService) ResetPassword(phone, code, password string) error {
	phone = support.NormalizePhone(phone)
	v := support.NewValidator()
	if v.Required("phone", "Nomor HP", phone) {
		v.Phone("phone", "Nomor HP", phone)
	}
	if v.Required("code", "Kode OTP", code) {
		v.Digits("code", "Kode OTP", code, 6)
	}
	if v.Required("password", "Kata sandi", password) {
		v.MinLen("password", "Kata sandi", password, 8)
		v.MaxLen("password", "Kata sandi", password, 100)
	}
	if err := v.Err(); err != nil {
		return err
	}
	if err := s.otp.Verify(phone, "reset_password", code); err != nil {
		return err
	}
	var u models.User
	if err := s.db.Where("role = ? AND phone = ?", enums.RoleResident, phone).First(&u).Error; err != nil {
		return support.Business("Kode OTP tidak valid atau sudah kedaluwarsa.")
	}
	hash, err := HashPassword(password)
	if err != nil {
		return err
	}
	if err := s.db.Model(&u).Update("password", hash).Error; err != nil {
		return err
	}
	// semua perangkat harus masuk ulang
	return s.db.Where("user_id = ?", u.ID).Delete(&models.PersonalAccessToken{}).Error
}

// ---------------------------------------------------------------- OTP

// OTPService: kode 6 digit, berlaku 5 menit, maksimal 5 percobaan.
type OTPService struct{ db *gorm.DB }

const (
	OTPTTL         = 5 * time.Minute
	OTPMaxAttempts = 5
)

// Send membuat kode baru. Pengiriman SMS/WhatsApp belum tersedia: kode dicatat di log server.
func (s *OTPService) Send(phone, purpose string) (string, error) {
	s.db.Where("phone = ? AND purpose = ? AND consumed_at IS NULL", phone, purpose).Delete(&models.VerificationCode{})

	code := randomCode()
	hash, err := bcrypt.GenerateFromPassword([]byte(code), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	rec := models.VerificationCode{Phone: phone, Purpose: purpose, CodeHash: string(hash),
		ExpiresAt: support.Now().Add(OTPTTL), CreatedAt: support.Now()}
	if err := s.db.Create(&rec).Error; err != nil {
		return "", err
	}
	return code, nil
}

func (s *OTPService) Verify(phone, purpose, code string) error {
	var rec models.VerificationCode
	err := s.db.Where("phone = ? AND purpose = ? AND consumed_at IS NULL", phone, purpose).
		Order("id DESC").First(&rec).Error
	if errors.Is(err, gorm.ErrRecordNotFound) || err != nil ||
		rec.ExpiresAt.Before(support.Now()) || rec.Attempts >= OTPMaxAttempts {
		return support.Business("Kode OTP tidak valid atau sudah kedaluwarsa.")
	}
	if bcrypt.CompareHashAndPassword([]byte(rec.CodeHash), []byte(code)) != nil {
		s.db.Model(&rec).UpdateColumn("attempts", gorm.Expr("attempts + 1"))
		return support.Business("Kode OTP salah.")
	}
	now := support.Now()
	return s.db.Model(&rec).Update("consumed_at", now).Error
}

// randomCode = kode 6 digit acak yang aman secara kriptografis (setara random_int(100000, 999999)).
func randomCode() string {
	n, err := rand.Int(rand.Reader, big.NewInt(900000))
	if err != nil {
		panic(err)
	}
	return strconv.Itoa(int(n.Int64()) + 100000)
}
