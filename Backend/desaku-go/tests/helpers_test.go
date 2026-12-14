package tests

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"desaku/app/enums"
	"desaku/app/models"
	"desaku/app/services"
	"desaku/app/support"
	"desaku/config"
	"desaku/database"
	"desaku/routes"

	"gorm.io/gorm"
)

// pngBytes = PNG 1x1 valid (lolos deteksi isi berkas).
var pngBytes = []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
	0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01, 0x08, 0x06, 0x00, 0x00, 0x00, 0x1f, 0x15, 0xc4, 0x89, 0x00, 0x00, 0x00,
	0x0d, 0x49, 0x44, 0x41, 0x54, 0x78, 0x9c, 0x63, 0xfc, 0xcf, 0xc0, 0xf0, 0x1f, 0x00, 0x05, 0x85, 0x01, 0x80, 0x84, 0xa9, 0x8c, 0x21, 0x00, 0x00, 0x00, 0x00, 0x49, 0x45, 0x4e, 0x44, 0xae, 0x42, 0x60, 0x82}

type env struct {
	t   *testing.T
	db  *gorm.DB
	svc *services.Services
	srv *httptest.Server
}

func newEnv(t *testing.T) *env { return newEnvWith(t, nil) }

// newEnvWith memungkinkan tes memasang pengirim palsu (email/WhatsApp) lewat tweak.
func newEnvWith(t *testing.T, tweak func(*services.Options)) *env {
	t.Helper()
	support.SetTimezone("Asia/Jakarta")
	support.SetKey("kunci-pengujian")
	services.BcryptCost = 4
	dir := t.TempDir()
	cfg := &config.Config{
		AppEnv: "testing", AppDebug: true, AppURL: "http://localhost:8000", DBDriver: "sqlite",
		DBSqlite: filepath.Join(dir, "t.db"), StoragePath: dir, GraphQLPlayground: true, MaxUploadMB: 30,
	}
	db, err := database.Open(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := database.Migrate(db); err != nil {
		t.Fatal(err)
	}
	opt := services.Options{StoragePath: dir, Debug: true,
		Meta: services.SystemMeta{Env: cfg.AppEnv, DBDriver: cfg.DBDriver, Debug: true, Playground: true}}
	if tweak != nil {
		tweak(&opt)
	}
	svc := services.New(db, opt)
	srv := httptest.NewServer(routes.Handler(cfg, svc))
	t.Cleanup(srv.Close)
	return &env{t: t, db: db, svc: svc, srv: srv}
}

// ---------------------------------------------------------------- data

func (e *env) resident(name, nik, phone string, status enums.VerificationStatus) *models.User {
	h, _ := services.HashPassword("demo1234")
	nh := support.HashNIK(nik)
	u := &models.User{Name: name, NIK: nik, NIKHash: &nh, KK: "3603019900000099", Phone: support.Ptr(phone), Password: h,
		Role: enums.RoleResident, VerificationStatus: status}
	if err := e.db.Create(u).Error; err != nil {
		e.t.Fatal(err)
	}
	return u
}

func (e *env) staff(email string, role enums.UserRole) *models.User {
	h, _ := services.HashPassword("rahasia123")
	u := &models.User{Name: "Staf " + email, Email: support.Ptr(email), Password: h, Role: role,
		VerificationStatus: enums.VerificationVerified}
	if err := e.db.Create(u).Error; err != nil {
		e.t.Fatal(err)
	}
	return u
}

func (e *env) token(u *models.User) string {
	tok, err := e.svc.Auth.IssueToken(u.ID, "test")
	if err != nil {
		e.t.Fatal(err)
	}
	return tok
}

func (e *env) activity(title string, startsIn time.Duration, quota int) *models.Activity {
	a := &models.Activity{Title: title, Description: "d", StartsAt: support.Now().Add(startsIn), Location: "Balai",
		Organizer: "Desa", Category: "Kesehatan", Quota: quota, Status: enums.ActivityPublished}
	if err := e.db.Create(a).Error; err != nil {
		e.t.Fatal(err)
	}
	return a
}

func (e *env) program(name string, open bool) *models.AidProgram {
	start, end := support.Now().AddDate(0, 0, -5), support.Now().AddDate(0, 0, 5)
	if !open {
		start, end = support.Now().AddDate(0, 0, -20), support.Now().AddDate(0, 0, -10)
	}
	d := func(t time.Time) time.Time {
		return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, support.Location)
	}
	p := &models.AidProgram{Name: name, Description: "d", Icon: "payments", Requirements: []string{"a"},
		FormFields: []models.FormField{
			{Key: "pekerjaan", Label: "Pekerjaan", Kind: enums.KindText},
			{Key: "tanggungan", Label: "Tanggungan", Kind: enums.KindNumber},
			{Key: "kondisi", Label: "Kondisi", Kind: enums.KindChoice, Options: []string{"Hamil", "Menyusui"}},
		},
		RequiredDocuments: []string{"Foto KTP", "Foto KK"}, PeriodStart: d(start), PeriodEnd: d(end), IsActive: true}
	if err := e.db.Create(p).Error; err != nil {
		e.t.Fatal(err)
	}
	return p
}

// ---------------------------------------------------------------- HTTP

type resp struct {
	Status int
	Body   map[string]any
	Raw    []byte
}

func (e *env) do(method, path, token string, body any) resp {
	e.t.Helper()
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, e.srv.URL+path, rd)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return e.send(req)
}

func (e *env) send(req *http.Request) resp {
	e.t.Helper()
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	out := resp{Status: res.StatusCode, Raw: raw}
	_ = json.Unmarshal(raw, &out.Body)
	return out
}

type part struct {
	name, filename string
	data           []byte
}

// multipartReq membangun permintaan multipart (field teks + berkas).
func (e *env) multipartReq(method, path, token string, fields map[string]string, files []part) *http.Request {
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for k, v := range fields {
		_ = mw.WriteField(k, v)
	}
	for _, f := range files {
		h := textproto.MIMEHeader{}
		h.Set("Content-Disposition", `form-data; name="`+f.name+`"; filename="`+f.filename+`"`)
		h.Set("Content-Type", "image/png")
		w, _ := mw.CreatePart(h)
		_, _ = w.Write(f.data)
	}
	_ = mw.Close()
	req, _ := http.NewRequest(method, e.srv.URL+path, &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Accept", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return req
}

// gql menjalankan query GraphQL dan mengembalikan (data, kode galat pertama, pesan galat pertama).
func (e *env) gql(token, query string, vars map[string]any) (map[string]any, string, string) {
	e.t.Helper()
	r := e.do("POST", "/graphql", token, map[string]any{"query": query, "variables": vars})
	data, _ := r.Body["data"].(map[string]any)
	if errs, ok := r.Body["errors"].([]any); ok && len(errs) > 0 {
		first := errs[0].(map[string]any)
		code, _ := first["extensions"].(map[string]any)["code"].(string)
		return data, code, first["message"].(string)
	}
	return data, "", ""
}

// path mengambil nilai bersarang: path(m, "a", "b").
func path(m map[string]any, keys ...string) any {
	var cur any = m
	for _, k := range keys {
		mm, ok := cur.(map[string]any)
		if !ok {
			return nil
		}
		cur = mm[k]
	}
	return cur
}

func has(s, sub string) bool { return strings.Contains(s, sub) }
