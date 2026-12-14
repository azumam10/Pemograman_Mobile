// Package support berisi alat bantu kecil yang dipakai semua lapisan:
// galat bisnis/validasi, enkripsi NIK, normalisasi nomor HP, dan format waktu.
package support

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net/http"
	"reflect"
	"regexp"
	"strings"
	"time"
)

// ---------------------------------------------------------------- galat

// BusinessError = pelanggaran aturan bisnis. Pesannya siap ditampilkan ke pengguna
// (padanan BusinessRuleException di Laravel).
type BusinessError struct {
	Message string
	Status  int
}

func (e *BusinessError) Error() string { return e.Message }

// Business membuat galat bisnis. Status default 422.
func Business(message string, status ...int) *BusinessError {
	s := http.StatusUnprocessableEntity
	if len(status) > 0 {
		s = status[0]
	}
	return &BusinessError{Message: message, Status: s}
}

// ValidationError = galat validasi per kolom (422).
type ValidationError struct {
	Errors map[string][]string
	order  []string
}

func (e *ValidationError) Error() string {
	for _, k := range e.order {
		if m := e.Errors[k]; len(m) > 0 {
			return m[0]
		}
	}
	return "Data yang dikirim tidak valid."
}

// Validator mengumpulkan galat validasi.
type Validator struct{ err *ValidationError }

func NewValidator() *Validator {
	return &Validator{err: &ValidationError{Errors: map[string][]string{}}}
}

func (v *Validator) Add(field, message string) {
	if _, ok := v.err.Errors[field]; !ok {
		v.err.order = append(v.err.order, field)
	}
	v.err.Errors[field] = append(v.err.Errors[field], message)
}

// Failed true bila sudah ada galat.
func (v *Validator) Failed() bool { return len(v.err.Errors) > 0 }

// Has true bila kolom tersebut sudah punya galat.
func (v *Validator) Has(field string) bool { return len(v.err.Errors[field]) > 0 }

// Err mengembalikan nil bila valid.
func (v *Validator) Err() error {
	if v.Failed() {
		return v.err
	}
	return nil
}

// Required: teks tidak boleh kosong. Mengembalikan true bila lolos.
func (v *Validator) Required(field, label, value string) bool {
	if strings.TrimSpace(value) == "" {
		v.Add(field, label+" wajib diisi.")
		return false
	}
	return true
}

func (v *Validator) MaxLen(field, label, value string, max int) {
	if len([]rune(value)) > max {
		v.Add(field, fmt.Sprintf("%s maksimal %d karakter.", label, max))
	}
}

func (v *Validator) MinLen(field, label, value string, min int) {
	if len([]rune(value)) < min {
		v.Add(field, fmt.Sprintf("%s minimal %d karakter.", label, min))
	}
}

var digitsRe = regexp.MustCompile(`^\d+$`)

func (v *Validator) Digits(field, label, value string, n int) {
	if !digitsRe.MatchString(value) || len(value) != n {
		v.Add(field, fmt.Sprintf("%s harus %d digit.", label, n))
	}
}

var phoneRe = regexp.MustCompile(`^\d{9,13}$`)

// Phone memeriksa nomor yang sudah dinormalisasi.
func (v *Validator) Phone(field, label, value string) {
	if !phoneRe.MatchString(value) {
		v.Add(field, "Format "+label+" tidak valid.")
	}
}

var emailRe = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

func (v *Validator) Email(field, label, value string) {
	if !emailRe.MatchString(value) {
		v.Add(field, label+" harus berupa alamat email yang valid.")
	}
}

// ---------------------------------------------------------------- nomor HP / NIK

var nonDigit = regexp.MustCompile(`\D`)
var phonePrefix = regexp.MustCompile(`^(62|0)`)

// NormalizePhone: 0812…, +62812…, 62812… semuanya menjadi 812…
func NormalizePhone(p string) string {
	return phonePrefix.ReplaceAllString(nonDigit.ReplaceAllString(p, ""), "")
}

// OnlyDigits membuang semua karakter selain angka.
func OnlyDigits(s string) string { return nonDigit.ReplaceAllString(s, "") }

// Mask menyamarkan NIK/KK 16 digit: 3603 •••• •••• 0001.
func Mask(v string) string {
	if len(v) == 16 {
		return v[:4] + " •••• •••• " + v[12:]
	}
	return v
}

// ---------------------------------------------------------------- kriptografi

var appKey []byte

// SetKey memasang kunci aplikasi (APP_KEY). Dipanggil sekali saat boot.
// Seperti di Laravel: kunci ini tidak boleh hilang atau diganti, karena NIK/KK
// yang sudah tersimpan tidak bisa didekripsi lagi.
func SetKey(k string) {
	sum := sha256.Sum256([]byte(k))
	appKey = sum[:]
}

func gcm() (cipher.AEAD, error) {
	block, err := aes.NewCipher(appKey)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

// Encrypt: AES-256-GCM, hasil base64.
func Encrypt(plain string) (string, error) {
	g, err := gcm()
	if err != nil {
		return "", err
	}
	nonce := make([]byte, g.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(g.Seal(nonce, nonce, []byte(plain), nil)), nil
}

func Decrypt(enc string) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(enc)
	if err != nil {
		return "", err
	}
	g, err := gcm()
	if err != nil {
		return "", err
	}
	if len(raw) < g.NonceSize() {
		return "", fmt.Errorf("data terenkripsi tidak valid")
	}
	out, err := g.Open(nil, raw[:g.NonceSize()], raw[g.NonceSize():], nil)
	return string(out), err
}

// HashNIK = HMAC NIK: NIK terenkripsi di database tetapi tetap bisa dicari dan unik.
func HashNIK(nik string) string {
	m := hmac.New(sha256.New, appKey)
	m.Write([]byte(nik))
	return hex.EncodeToString(m.Sum(nil))
}

// RandomToken menghasilkan token acak n byte dalam hex.
func RandomToken(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// HashToken: token API disimpan sebagai SHA-256, bukan teks asli.
func HashToken(t string) string {
	s := sha256.Sum256([]byte(t))
	return hex.EncodeToString(s[:])
}

// UUID v4 untuk id notifikasi.
func UUID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

// ---------------------------------------------------------------- waktu

// Location adalah zona waktu aplikasi (default Asia/Jakarta).
var Location = time.FixedZone("WIB", 7*3600)

// SetTimezone memasang zona waktu aplikasi dan menjadikannya time.Local,
// sehingga driver database membaca/menulis waktu dalam zona yang sama.
func SetTimezone(name string) {
	if loc, err := time.LoadLocation(name); err == nil {
		Location = loc
	}
	time.Local = Location
}

func Now() time.Time { return time.Now().In(Location) }

// Today = tanggal hari ini (YYYY-MM-DD) pada zona aplikasi.
func Today() string { return Now().Format("2006-01-02") }

// ISO memformat seperti toIso8601String() Laravel: 2026-11-25T08:00:00+07:00.
func ISO(t time.Time) string { return t.In(Location).Format("2006-01-02T15:04:05-07:00") }

// ---------------------------------------------------------------- konteks (URL dasar & pengguna)

type ctxKey string

const baseURLKey ctxKey = "baseURL"

// WithBaseURL menyimpan alamat dasar permintaan (mis. http://10.0.2.2:8000) agar URL gambar
// dan unduhan mengikuti alamat yang dipakai klien, sama seperti helper url() di Laravel.
func WithBaseURL(ctx context.Context, base string) context.Context {
	return context.WithValue(ctx, baseURLKey, base)
}

func BaseURL(ctx context.Context) string {
	if v, ok := ctx.Value(baseURLKey).(string); ok {
		return v
	}
	return ""
}

// RequestBaseURL menurunkan alamat dasar dari permintaan HTTP (hormati X-Forwarded-*).
func RequestBaseURL(r *http.Request, fallback string) string {
	if r.Host == "" {
		return fallback
	}
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	if p := r.Header.Get("X-Forwarded-Proto"); p == "https" || p == "http" {
		scheme = p
	}
	return scheme + "://" + r.Host
}

// ---------------------------------------------------------------- halaman

// Page = hasil berhalaman.
type Page struct {
	Page, PerPage int
	Total         int64
}

func (p Page) LastPage() int {
	if p.PerPage <= 0 || p.Total == 0 {
		return 1
	}
	return int((p.Total + int64(p.PerPage) - 1) / int64(p.PerPage))
}

func (p Page) Offset() int { return (p.Page - 1) * p.PerPage }

// NormPage merapikan nomor halaman dan ukuran halaman.
func NormPage(page, perPage, defPer, maxPer int) (int, int) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = defPer
	}
	if perPage > maxPer {
		perPage = maxPer
	}
	return page, perPage
}

// ---------------------------------------------------------------- umum

// Ptr mengembalikan pointer ke nilai.
func Ptr[T any](v T) *T { return &v }

// IsZeroValue dipakai helper pengujian/serializer.
func IsZeroValue(v any) bool { return v == nil || reflect.ValueOf(v).IsZero() }

// FirstLine = baris pertama teks (padanan strtok($body, "\n")).
func FirstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	return s
}

// MaskRecipient menyamarkan tujuan pengiriman untuk tampilan admin: 6281•••••890, bu•••@gmail.com.
func MaskRecipient(ch, to string) string {
	if ch == "email" {
		at := strings.IndexByte(to, '@')
		if at <= 2 {
			if at < 0 {
				return "•••"
			}
			return "•••" + to[at:]
		}
		return to[:2] + "•••" + to[at:]
	}
	if len(to) <= 6 {
		return to
	}
	return to[:4] + "•••••" + to[len(to)-3:]
}
