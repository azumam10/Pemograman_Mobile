// Package apiv1 = controller REST /api/v1 yang kompatibel dengan aplikasi Flutter lama.
// Semua aturan bisnis ada di app/services; controller hanya menerjemahkan HTTP ↔ service,
// persis seperti GraphQL, sehingga kedua pintu berperilaku sama.
package apiv1

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"mime"
	"mime/multipart"
	"net/http"
	"regexp"
	"strconv"

	"desaku/app/http/middleware"
	"desaku/app/models"
	"desaku/app/services"
	"desaku/app/support"
)

type Controller struct {
	S     *services.Services
	L     *middleware.Limits
	MaxMB int64
	Debug bool
}

type M = map[string]any

// ---------------------------------------------------------------- respons

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func data(w http.ResponseWriter, v any) { writeJSON(w, http.StatusOK, M{"data": v}) }

// writeError menerjemahkan galat service ke format Laravel:
// 422 validasi {"message","errors"}, galat bisnis {"message"}, 404, 401, 403, 500.
func writeError(w http.ResponseWriter, err error) {
	var verr *support.ValidationError
	var berr *support.BusinessError
	switch {
	case errors.As(err, &verr):
		writeJSON(w, http.StatusUnprocessableEntity, M{"message": verr.Error(), "errors": verr.Errors})
	case errors.As(err, &berr):
		writeJSON(w, berr.Status, M{"message": berr.Message})
	case errors.Is(err, services.ErrNotFound):
		writeJSON(w, http.StatusNotFound, M{"message": "Data tidak ditemukan."})
	case errors.Is(err, services.ErrUnauthenticated):
		writeJSON(w, http.StatusUnauthorized, M{"message": "Unauthenticated."})
	case errors.Is(err, services.ErrForbidden):
		writeJSON(w, http.StatusForbidden, M{"message": err.Error()})
	default:
		log.Printf("rest: galat internal: %v", err)
		writeJSON(w, http.StatusInternalServerError, M{"message": "Terjadi gangguan pada server. Coba lagi nanti."})
	}
}

// ---------------------------------------------------------------- guard (padanan middleware route)

func (c *Controller) Auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if middleware.UserFrom(r.Context()) == nil {
			writeError(w, services.ErrUnauthenticated)
			return
		}
		next(w, r)
	}
}

// Verified = hanya warga terverifikasi (BR-01).
func (c *Controller) Verified(next http.HandlerFunc) http.HandlerFunc {
	return c.Auth(func(w http.ResponseWriter, r *http.Request) {
		if !middleware.UserFrom(r.Context()).IsVerified() {
			writeJSON(w, http.StatusForbidden, M{"message": "Akun Anda belum diverifikasi admin desa."})
			return
		}
		next(w, r)
	})
}

func user(r *http.Request) *models.User { return middleware.UserFrom(r.Context()) }

// ---------------------------------------------------------------- input

const maxJSONBytes = 1 << 20

// input membaca body JSON atau form (urlencoded/multipart) menjadi map teks datar.
func (c *Controller) input(w http.ResponseWriter, r *http.Request) map[string]string {
	out := map[string]string{}
	ct, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	switch ct {
	case "application/json":
		var raw map[string]any
		body, _ := io.ReadAll(http.MaxBytesReader(w, r.Body, maxJSONBytes))
		_ = json.Unmarshal(body, &raw)
		for k, v := range raw {
			switch t := v.(type) {
			case string:
				out[k] = t
			case float64:
				out[k] = strconv.FormatFloat(t, 'f', -1, 64)
			case bool:
				out[k] = strconv.FormatBool(t)
			}
		}
	case "multipart/form-data":
		_ = r.ParseMultipartForm(32 << 20)
		for k, v := range r.MultipartForm.Value {
			if len(v) > 0 {
				out[k] = v[0]
			}
		}
	default:
		r.Body = http.MaxBytesReader(w, r.Body, maxJSONBytes)
		_ = r.ParseForm()
		for k, v := range r.PostForm {
			if len(v) > 0 {
				out[k] = v[0]
			}
		}
	}
	return out
}

func pathID(r *http.Request, name string) (int, bool) {
	id, err := strconv.Atoi(r.PathValue(name))
	return id, err == nil && id > 0
}

// pid = pathID yang langsung menulis 404 bila id bukan angka.
func pid(w http.ResponseWriter, r *http.Request, name string) (int, bool) {
	id, ok := pathID(r, name)
	if !ok {
		writeError(w, services.ErrNotFound)
	}
	return id, ok
}

var (
	dataKeyRe = regexp.MustCompile(`^data\[(.+)\]$`)
	docKeyRe  = regexp.MustCompile(`^documents\[(\d+)\]$`)
)

// multipart membaca permintaan pengajuan: data[key]=isian, documents[i]=berkas.
func (c *Controller) multipart(w http.ResponseWriter, r *http.Request) (map[string]string, map[int]*services.UploadedFile, error) {
	r.Body = http.MaxBytesReader(w, r.Body, c.MaxMB<<20)
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		v := support.NewValidator()
		v.Add("documents", "Permintaan tidak valid atau ukuran berkas terlalu besar.")
		return nil, nil, v.Err()
	}
	answers := map[string]string{}
	for k, vals := range r.MultipartForm.Value {
		if m := dataKeyRe.FindStringSubmatch(k); m != nil && len(vals) > 0 {
			answers[m[1]] = vals[0]
		}
	}
	files := map[int]*services.UploadedFile{}
	for k, hs := range r.MultipartForm.File {
		m := docKeyRe.FindStringSubmatch(k)
		if m == nil || len(hs) == 0 {
			continue
		}
		idx, _ := strconv.Atoi(m[1])
		f, err := readFile(hs[0], 10<<20)
		if err != nil {
			return nil, nil, err
		}
		files[idx] = f
	}
	return answers, files, nil
}

// readFile membaca satu berkas multipart ke memori (batas+1 byte agar kelebihan ukuran terdeteksi).
func readFile(fh *multipart.FileHeader, max int64) (*services.UploadedFile, error) {
	f, err := fh.Open()
	if err != nil {
		return nil, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, max+1))
	if err != nil {
		return nil, err
	}
	return &services.UploadedFile{Name: fh.Filename, Data: b}, nil
}
