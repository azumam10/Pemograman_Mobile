// Package middleware berisi "penjaga pintu" HTTP: autentikasi token, CORS, batas laju, dan header keamanan.
package middleware

import (
	"context"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"desaku/app/models"
	"desaku/app/services"
	"desaku/app/support"
)

type ctxKey string

const (
	userKey  ctxKey = "user"
	tokenKey ctxKey = "tokenID"
	ipKey    ctxKey = "clientIP"
)

// ClientIPFrom mengembalikan alamat klien permintaan ini (untuk pembatas laju).
func ClientIPFrom(ctx context.Context) string {
	ip, _ := ctx.Value(ipKey).(string)
	return ip
}

// UserFrom mengembalikan pengguna yang login (nil bila tamu).
func UserFrom(ctx context.Context) *models.User {
	u, _ := ctx.Value(userKey).(*models.User)
	return u
}

// TokenIDFrom mengembalikan id token yang dipakai permintaan ini.
func TokenIDFrom(ctx context.Context) int {
	id, _ := ctx.Value(tokenKey).(int)
	return id
}

// WithUser dipakai pengujian dan middleware.
func WithUser(ctx context.Context, u *models.User, tokenID int) context.Context {
	ctx = context.WithValue(ctx, userKey, u)
	return context.WithValue(ctx, tokenKey, tokenID)
}

func bearer(r *http.Request) string {
	h := r.Header.Get("Authorization")
	if len(h) > 7 && strings.EqualFold(h[:7], "Bearer ") {
		return strings.TrimSpace(h[7:])
	}
	return ""
}

// Authenticate membaca token Bearer bila ada dan menaruh pengguna di konteks.
// Tidak menolak tamu: penolakan dilakukan guard (REST) atau directive (GraphQL).
// Alamat dasar permintaan juga disimpan agar URL gambar/unduhan mengikuti host klien.
func Authenticate(svc *services.Services, appURL string, trustProxy bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ctx := support.WithBaseURL(r.Context(), support.RequestBaseURL(r, appURL))
			ctx = context.WithValue(ctx, ipKey, ClientIP(r, trustProxy))
			if tok := bearer(r); tok != "" {
				if u, t, err := svc.Auth.Authenticate(tok); err == nil {
					ctx = WithUser(ctx, u, t.ID)
				}
			}
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// ---------------------------------------------------------------- header keamanan & CORS

func SecurityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}

// CORS: daftar origin dipisah koma; "*" untuk semua. Kosong = tanpa CORS (aplikasi mobile tidak memerlukannya).
func CORS(origins string) func(http.Handler) http.Handler {
	allowed := map[string]bool{}
	all := false
	for _, o := range strings.Split(origins, ",") {
		if o = strings.TrimSpace(o); o == "*" {
			all = true
		} else if o != "" {
			allowed[o] = true
		}
	}
	return func(next http.Handler) http.Handler {
		if !all && len(allowed) == 0 {
			return next
		}
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if o := r.Header.Get("Origin"); o != "" && (all || allowed[o]) {
				w.Header().Set("Access-Control-Allow-Origin", o)
				w.Header().Set("Vary", "Origin")
				w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, Accept, Apollo-Require-Preflight")
				w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
			}
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// ---------------------------------------------------------------- batas laju (throttle)

type bucket struct {
	count int
	reset time.Time
}

// Limiter = pembatas laju jendela tetap dalam memori (cukup untuk satu instance).
type Limiter struct {
	mu      sync.Mutex
	max     int
	window  time.Duration
	buckets map[string]*bucket
}

func NewLimiter(max int, window time.Duration) *Limiter {
	l := &Limiter{max: max, window: window, buckets: map[string]*bucket{}}
	go func() { // bersihkan kunci kedaluwarsa
		for range time.Tick(5 * time.Minute) {
			l.mu.Lock()
			now := time.Now()
			for k, b := range l.buckets {
				if now.After(b.reset) {
					delete(l.buckets, k)
				}
			}
			l.mu.Unlock()
		}
	}()
	return l
}

// Allow mengembalikan false bila kunci sudah melewati batas pada jendela ini.
func (l *Limiter) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	b, ok := l.buckets[key]
	if !ok || now.After(b.reset) {
		l.buckets[key] = &bucket{count: 1, reset: now.Add(l.window)}
		return true
	}
	b.count++
	return b.count <= l.max
}

// ClientIP: alamat klien. X-Forwarded-For hanya dipercaya bila TRUST_PROXY=true di sisi pemasang.
func ClientIP(r *http.Request, trustProxy bool) string {
	if trustProxy {
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			return strings.TrimSpace(strings.Split(xff, ",")[0])
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// ---------------------------------------------------------------- batas laju bersama REST + GraphQL

// Limits menyatukan semua pembatas laju. Dipakai REST dan GraphQL sekaligus, sehingga
// mencoba login lewat GraphQL tidak bisa menghindari batas yang berlaku di REST.
type Limits struct {
	Login    *Limiter // 5x/menit per IP + identitas
	Register *Limiter // 10x/menit per IP
	OTP      *Limiter // 5x/menit per IP (lupa & reset sandi)
}

func NewLimits() *Limits {
	return &Limits{
		Login:    NewLimiter(5, time.Minute),
		Register: NewLimiter(10, time.Minute),
		OTP:      NewLimiter(5, time.Minute),
	}
}

// ErrTooMany = galat 429 yang dipahami klien (ApiException: "Terlalu banyak percobaan").
func ErrTooMany() error {
	return support.Business("Terlalu banyak percobaan. Tunggu sebentar lalu coba lagi.", http.StatusTooManyRequests)
}

// Check mengembalikan ErrTooMany bila kunci sudah melewati batas.
func (l *Limiter) Check(key string) error {
	if !l.Allow(key) {
		return ErrTooMany()
	}
	return nil
}
