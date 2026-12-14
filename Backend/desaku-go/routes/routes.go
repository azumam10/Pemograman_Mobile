// Package routes menyatukan semua pintu masuk HTTP (padanan routes/*.php di Laravel):
//
//	/graphql    GraphQL (utama; juga dipakai panel admin)
//	/admin/     panel pegawai desa
//	/api/v1/*   REST kompatibel dengan aplikasi Flutter lama
//	/storage/*  berkas publik (foto profil, gambar berita)
//	/healthz    pemeriksaan kesehatan
package routes

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"desaku/app/graphql"
	"desaku/app/http/controllers/apiv1"
	"desaku/app/http/middleware"
	"desaku/app/services"
	"desaku/config"
	"desaku/web"

	"github.com/99designs/gqlgen/graphql/playground"
)

// Handler membangun seluruh aplikasi HTTP.
func Handler(cfg *config.Config, svc *services.Services) http.Handler {
	limits := middleware.NewLimits()
	mux := http.NewServeMux()

	// ---- GraphQL
	gql := graphql.NewHandler(svc, graphql.Options{
		Limits: limits, Introspection: cfg.GraphQLPlayground, MaxUploadMB: cfg.MaxUploadMB,
	})
	// panel pegawai desa (HTML/JS statis; semua data lewat GraphQL di atas)
	mux.Handle("GET /admin/", web.AdminHandler())
	mux.HandleFunc("GET /admin", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/admin/", http.StatusMovedPermanently)
	})
	mux.Handle("POST /graphql", gql)
	mux.Handle("OPTIONS /graphql", gql)
	if cfg.GraphQLPlayground {
		mux.Handle("GET /graphql", playground.Handler("DesaKu GraphQL", "/graphql"))
	}

	// ---- REST /api/v1 (kompatibel dengan Flutter)
	c := &apiv1.Controller{S: svc, L: limits, MaxMB: cfg.MaxUploadMB, Debug: cfg.AppDebug}
	rest := func(pattern string, h http.HandlerFunc) { mux.HandleFunc(pattern, h) }

	// publik
	rest("POST /api/v1/auth/register", c.Register)
	rest("POST /api/v1/auth/login", c.Login)
	rest("POST /api/v1/auth/forgot-password", c.ForgotPassword)
	rest("POST /api/v1/auth/reset-password", c.ResetPassword)

	// wajib login
	rest("POST /api/v1/auth/logout", c.Auth(c.Logout))
	rest("GET /api/v1/me", c.Auth(c.Me))
	rest("PATCH /api/v1/me", c.Auth(c.UpdateMe))
	rest("POST /api/v1/me/photo", c.Auth(c.Photo))
	rest("POST /api/v1/me/device-token", c.Auth(c.SaveDeviceToken))
	rest("DELETE /api/v1/me/device-token", c.Auth(c.RemoveDeviceToken))

	rest("GET /api/v1/news", c.Auth(c.NewsIndex))
	rest("GET /api/v1/news/{id}", c.Auth(c.NewsShow))

	rest("GET /api/v1/activities", c.Auth(c.ActivitiesIndex))
	rest("GET /api/v1/activities/{id}", c.Auth(c.ActivityShow))
	rest("GET /api/v1/me/activities", c.Auth(c.ActivitiesMine))

	rest("GET /api/v1/aid-programs", c.Auth(c.ProgramsIndex))
	rest("GET /api/v1/aid-programs/{id}", c.Auth(c.ProgramShow))
	rest("GET /api/v1/me/applications", c.Auth(c.ApplicationsIndex))
	rest("GET /api/v1/applications/{id}", c.Auth(c.ApplicationShow))
	rest("GET /api/v1/applications/{id}/documents/{doc}", c.Auth(c.ApplicationDocument))

	rest("GET /api/v1/notifications", c.Auth(c.NotificationsIndex))
	rest("GET /api/v1/notifications/unread-count", c.Auth(c.UnreadCount))
	rest("POST /api/v1/notifications/read-all", c.Auth(c.NotificationsReadAll))
	rest("POST /api/v1/notifications/{id}/read", c.Auth(c.NotificationRead))

	// hanya warga terverifikasi (BR-01)
	rest("POST /api/v1/activities/{id}/register", c.Verified(c.ActivityRegister))
	rest("DELETE /api/v1/activities/{id}/register", c.Verified(c.ActivityCancel))
	rest("POST /api/v1/aid-programs/{id}/applications", c.Verified(c.ApplicationStore))
	rest("POST /api/v1/applications/{id}/resubmit", c.Verified(c.ApplicationResubmit))

	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusNotFound, map[string]any{"message": "Endpoint tidak ditemukan."})
	})

	// ---- berkas publik
	mux.Handle("GET /storage/", http.StripPrefix("/storage/", http.FileServer(noListing{http.Dir(svc.Storage.PublicDir())})))

	// ---- kesehatan & info
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		sqlDB, err := svc.DB.DB()
		if err == nil {
			err = sqlDB.PingContext(r.Context())
		}
		if err != nil {
			writeJSON(w, http.StatusServiceUnavailable, map[string]any{"status": "db_down"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"status": "ok"})
	})
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"name": "DesaKu API", "graphql": "/graphql", "rest": "/api/v1", "health": "/healthz",
		})
	})

	var h http.Handler = mux
	h = middleware.Authenticate(svc, cfg.AppURL, cfg.TrustProxy)(h)
	h = middleware.CORS(cfg.CORSOrigins)(h)
	h = middleware.SecurityHeaders(h)
	h = recoverer(h)
	return accessLog(h)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// noListing mencegah daftar isi folder /storage/ ditampilkan.
type noListing struct{ fs http.FileSystem }

func (n noListing) Open(name string) (http.File, error) {
	f, err := n.fs.Open(name)
	if err != nil {
		return nil, err
	}
	if st, err := f.Stat(); err != nil || st.IsDir() {
		f.Close()
		return nil, os.ErrNotExist
	}
	return f, nil
}

func recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if p := recover(); p != nil {
				log.Printf("panic: %v (%s %s)", p, r.Method, r.URL.Path)
				writeJSON(w, http.StatusInternalServerError, map[string]any{"message": "Terjadi gangguan pada server. Coba lagi nanti."})
			}
		}()
		next.ServeHTTP(w, r)
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (s *statusWriter) WriteHeader(c int) { s.status = c; s.ResponseWriter.WriteHeader(c) }

// accessLog mencatat satu baris per permintaan. Query string tidak dicatat (bisa memuat data pribadi).
func accessLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/healthz" {
			next.ServeHTTP(w, r)
			return
		}
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: 200}
		next.ServeHTTP(sw, r)
		log.Printf("%s %s %d %s", r.Method, strings.SplitN(r.URL.Path, "?", 2)[0], sw.status, time.Since(start).Round(time.Millisecond))
	})
}
