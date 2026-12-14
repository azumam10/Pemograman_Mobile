package apiv1

import (
	"mime"
	"net/http"
	"strconv"
	"strings"

	"desaku/app/http/middleware"
	"desaku/app/http/resources"
	"desaku/app/models"
	"desaku/app/services"
	"desaku/app/support"
)

// ================================================================ Auth

func (c *Controller) Register(w http.ResponseWriter, r *http.Request) {
	if err := c.L.Register.Check(middleware.ClientIPFrom(r.Context())); err != nil {
		writeError(w, err)
		return
	}
	in := c.input(w, r)
	u, tok, err := c.S.Auth.Register(services.RegisterInput{
		Name: in["name"], NIK: in["nik"], KK: in["kk"], Phone: in["phone"], Password: in["password"],
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, M{"token": tok, "user": resources.User(r.Context(), u)})
}

func (c *Controller) Login(w http.ResponseWriter, r *http.Request) {
	in := c.input(w, r)
	if err := c.L.Login.Check(middleware.ClientIPFrom(r.Context()) + "|" + lower(in["identifier"])); err != nil {
		writeError(w, err)
		return
	}
	u, tok, err := c.S.Auth.Login(in["identifier"], in["password"])
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, M{"token": tok, "user": resources.User(r.Context(), u)})
}

func (c *Controller) Logout(w http.ResponseWriter, r *http.Request) {
	if err := c.S.Auth.Logout(middleware.TokenIDFrom(r.Context())); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, M{"message": "Berhasil keluar."})
}

func (c *Controller) ForgotPassword(w http.ResponseWriter, r *http.Request) {
	if err := c.L.OTP.Check("forgot|" + middleware.ClientIPFrom(r.Context())); err != nil {
		writeError(w, err)
		return
	}
	in := c.input(w, r)
	code, err := c.S.Auth.ForgotPassword(in["phone"])
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, M{"message": "Jika nomor terdaftar, kode OTP telah dikirim.", "debug_code": code})
}

func (c *Controller) ResetPassword(w http.ResponseWriter, r *http.Request) {
	if err := c.L.OTP.Check("reset|" + middleware.ClientIPFrom(r.Context())); err != nil {
		writeError(w, err)
		return
	}
	in := c.input(w, r)
	if err := c.S.Auth.ResetPassword(in["phone"], in["code"], in["password"]); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, M{"message": "Kata sandi berhasil diubah. Silakan masuk kembali."})
}

// ================================================================ Profil

func (c *Controller) Me(w http.ResponseWriter, r *http.Request) {
	data(w, resources.User(r.Context(), user(r)))
}

func (c *Controller) UpdateMe(w http.ResponseWriter, r *http.Request) {
	in := c.input(w, r)
	u, err := c.S.Profile.UpdatePhone(user(r), in["phone"])
	if err != nil {
		writeError(w, err)
		return
	}
	data(w, resources.User(r.Context(), u))
}

func (c *Controller) Photo(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 8<<20)
	if err := r.ParseMultipartForm(8 << 20); err != nil {
		v := support.NewValidator()
		v.Add("photo", "Foto wajib diisi dan berukuran maksimal 5 MB.")
		writeError(w, v.Err())
		return
	}
	var f *services.UploadedFile
	if hs := r.MultipartForm.File["photo"]; len(hs) > 0 {
		var err error
		if f, err = readFile(hs[0], 5<<20); err != nil {
			writeError(w, err)
			return
		}
	}
	u, err := c.S.Profile.SetPhoto(user(r), f)
	if err != nil {
		writeError(w, err)
		return
	}
	data(w, resources.User(r.Context(), u))
}

func (c *Controller) SaveDeviceToken(w http.ResponseWriter, r *http.Request) {
	in := c.input(w, r)
	if err := c.S.Profile.SaveDeviceToken(user(r).ID, in["token"], in["platform"]); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, M{"message": "Token perangkat disimpan."})
}

func (c *Controller) RemoveDeviceToken(w http.ResponseWriter, r *http.Request) {
	in := c.input(w, r)
	if err := c.S.Profile.RemoveDeviceToken(user(r).ID, in["token"]); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, M{"message": "Token perangkat dihapus."})
}

// ================================================================ Berita

func (c *Controller) NewsIndex(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	items, p, err := c.S.News.List(q.Get("category"), page, 20)
	if err != nil {
		writeError(w, err)
		return
	}
	out := make([]resources.M, 0, len(items))
	for i := range items {
		out = append(out, resources.News(r.Context(), &items[i]))
	}
	writeJSON(w, http.StatusOK, M{"data": out, "meta": resources.Meta(p)})
}

func (c *Controller) NewsShow(w http.ResponseWriter, r *http.Request) {
	id, ok := pid(w, r, "id")
	if !ok {
		return
	}
	n, err := c.S.News.Get(id)
	if err != nil {
		writeError(w, err)
		return
	}
	data(w, resources.News(r.Context(), n))
}

// ================================================================ Kegiatan

func (c *Controller) ActivitiesIndex(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	up, _ := strconv.ParseBool(q.Get("upcoming"))
	items, err := c.S.Activities.List(user(r).ID, q.Get("category"), up)
	if err != nil {
		writeError(w, err)
		return
	}
	activitiesJSON(w, items)
}

func (c *Controller) ActivitiesMine(w http.ResponseWriter, r *http.Request) {
	items, err := c.S.Activities.Mine(user(r).ID)
	if err != nil {
		writeError(w, err)
		return
	}
	activitiesJSON(w, items)
}

func (c *Controller) ActivityShow(w http.ResponseWriter, r *http.Request) {
	id, ok := pid(w, r, "id")
	if !ok {
		return
	}
	a, err := c.S.Activities.Get(user(r).ID, id)
	if err != nil {
		writeError(w, err)
		return
	}
	data(w, resources.Activity(a))
}

func (c *Controller) ActivityRegister(w http.ResponseWriter, r *http.Request) {
	id, ok := pid(w, r, "id")
	if !ok {
		return
	}
	a, err := c.S.Activities.Register(user(r), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, M{"message": "Pendaftaran berhasil.", "activity": resources.Activity(a)})
}

func (c *Controller) ActivityCancel(w http.ResponseWriter, r *http.Request) {
	id, ok := pid(w, r, "id")
	if !ok {
		return
	}
	a, err := c.S.Activities.Cancel(user(r), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, M{"message": "Pendaftaran dibatalkan.", "activity": resources.Activity(a)})
}

// ================================================================ Bantuan

func (c *Controller) ProgramsIndex(w http.ResponseWriter, r *http.Request) {
	items, err := c.S.Aid.ListPrograms(user(r).ID)
	if err != nil {
		writeError(w, err)
		return
	}
	out := make([]resources.M, 0, len(items))
	for i := range items {
		out = append(out, resources.Program(&items[i]))
	}
	data(w, out)
}

func (c *Controller) ProgramShow(w http.ResponseWriter, r *http.Request) {
	id, ok := pid(w, r, "id")
	if !ok {
		return
	}
	p, err := c.S.Aid.GetProgram(user(r).ID, id)
	if err != nil {
		writeError(w, err)
		return
	}
	data(w, resources.Program(p))
}

func (c *Controller) ApplicationsIndex(w http.ResponseWriter, r *http.Request) {
	items, err := c.S.Aid.MyApplications(user(r).ID)
	if err != nil {
		writeError(w, err)
		return
	}
	out := make([]resources.M, 0, len(items))
	for i := range items {
		out = append(out, resources.Application(r.Context(), &items[i]))
	}
	data(w, out)
}

func (c *Controller) ApplicationShow(w http.ResponseWriter, r *http.Request) {
	id, ok := pid(w, r, "id")
	if !ok {
		return
	}
	a, err := c.S.Aid.GetApplication(user(r).ID, id)
	if err != nil {
		writeError(w, err)
		return
	}
	data(w, resources.Application(r.Context(), a))
}

// ApplicationStore: multipart/form-data → data[<key>] dan documents[0], documents[1], …
func (c *Controller) ApplicationStore(w http.ResponseWriter, r *http.Request) {
	id, ok := pid(w, r, "id")
	if !ok {
		return
	}
	answers, files, err := c.multipart(w, r)
	if err != nil {
		writeError(w, err)
		return
	}
	a, err := c.S.Aid.Submit(user(r), id, answers, files)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, M{"message": "Pengajuan terkirim.", "application": resources.Application(r.Context(), a)})
}

func (c *Controller) ApplicationResubmit(w http.ResponseWriter, r *http.Request) {
	id, ok := pid(w, r, "id")
	if !ok {
		return
	}
	answers, files, err := c.multipart(w, r)
	if err != nil {
		writeError(w, err)
		return
	}
	a, err := c.S.Aid.Resubmit(user(r), id, answers, files)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, M{"message": "Perbaikan terkirim.", "application": resources.Application(r.Context(), a)})
}

// ApplicationDocument NFR-03: berkas hanya bisa dibuka pemiliknya (header Bearer wajib).
func (c *Controller) ApplicationDocument(w http.ResponseWriter, r *http.Request) {
	appID, ok1 := pid(w, r, "id")
	docID, ok2 := pathID(r, "doc")
	if !ok1 {
		return
	}
	if !ok2 {
		writeError(w, services.ErrNotFound)
		return
	}
	var d *models.ApplicationDocument
	var path string
	var err error
	if user(r).HasFullAccess() { // panel admin membuka berkas pemohon
		d, path, err = c.S.Aid.AdminDocumentFileFor(appID, docID)
	} else {
		d, path, err = c.S.Aid.DocumentFile(user(r).ID, appID, docID)
	}
	if err != nil {
		writeError(w, err)
		return
	}
	w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": d.OriginalName}))
	w.Header().Set("Content-Type", d.Mime)
	w.Header().Set("Cache-Control", "private, no-store")
	http.ServeFile(w, r, path)
}

// ================================================================ Notifikasi

func (c *Controller) NotificationsIndex(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	items, p, err := c.S.Notifications.List(user(r).ID, page, 30)
	if err != nil {
		writeError(w, err)
		return
	}
	out := make([]resources.M, 0, len(items))
	for i := range items {
		out = append(out, resources.Notification(&items[i]))
	}
	writeJSON(w, http.StatusOK, M{"data": out, "meta": M{"current_page": p.Page, "last_page": p.LastPage(), "total": p.Total}})
}

func (c *Controller) UnreadCount(w http.ResponseWriter, r *http.Request) {
	n, err := c.S.Notifications.UnreadCount(user(r).ID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, M{"count": n})
}

func (c *Controller) NotificationRead(w http.ResponseWriter, r *http.Request) {
	n, err := c.S.Notifications.MarkRead(user(r).ID, r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, resources.Notification(n))
}

func (c *Controller) NotificationsReadAll(w http.ResponseWriter, r *http.Request) {
	if err := c.S.Notifications.MarkAllRead(user(r).ID); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, M{"message": "Semua notifikasi ditandai sudah dibaca."})
}

// ----------------------------------------------------------------

func activitiesJSON(w http.ResponseWriter, items []models.Activity) {
	out := make([]resources.M, 0, len(items))
	for i := range items {
		out = append(out, resources.Activity(&items[i]))
	}
	data(w, out)
}

func lower(s string) string { return strings.ToLower(strings.TrimSpace(s)) }
