package tests

import (
	"strconv"
	"testing"
	"time"

	"desaku/app/enums"
	"desaku/app/models"
)

func TestRegisterCreatesPendingResidentWithEncryptedNIK(t *testing.T) {
	e := newEnv(t)
	r := e.do("POST", "/api/v1/auth/register", "", map[string]any{
		"name": "Ani", "nik": "3603010101900042", "kk": "3603010101900043", "phone": "0812-3456-7000", "password": "rahasia123"})
	if r.Status != 201 {
		t.Fatalf("status %d: %s", r.Status, r.Raw)
	}
	if path(r.Body, "user", "verification_status") != "pending" {
		t.Fatalf("harus pending: %s", r.Raw)
	}
	if path(r.Body, "user", "nik_masked") != "3603 •••• •••• 0042" {
		t.Fatalf("NIK harus tersamar: %v", path(r.Body, "user", "nik_masked"))
	}
	if path(r.Body, "user", "phone") != "81234567000" {
		t.Fatalf("HP harus dinormalisasi: %v", path(r.Body, "user", "phone"))
	}
	// NIK di database harus terenkripsi, bukan teks asli
	var raw string
	e.db.Raw("SELECT nik FROM users WHERE name = 'Ani'").Scan(&raw)
	if raw == "" || raw == "3603010101900042" {
		t.Fatalf("NIK tersimpan sebagai teks biasa: %q", raw)
	}
	// ...tetapi terbaca kembali lewat model
	var u models.User
	e.db.Where("name = ?", "Ani").First(&u)
	if u.NIK != "3603010101900042" {
		t.Fatalf("dekripsi gagal: %q", u.NIK)
	}
}

func TestDuplicateNikAndPhoneAreRejected(t *testing.T) {
	e := newEnv(t)
	e.resident("Lama", "3603010101900001", "81234567890", enums.VerificationVerified)
	r := e.do("POST", "/api/v1/auth/register", "", map[string]any{
		"name": "Baru", "nik": "3603010101900001", "kk": "3603010101900002", "phone": "81299990000", "password": "rahasia123"})
	if r.Status != 422 || path(r.Body, "errors", "nik") == nil {
		t.Fatalf("NIK ganda harus 422 dengan errors.nik: %d %s", r.Status, r.Raw)
	}
	r = e.do("POST", "/api/v1/auth/register", "", map[string]any{
		"name": "Baru", "nik": "3603010101900009", "kk": "3603010101900002", "phone": "081234567890", "password": "rahasia123"})
	if r.Status != 422 || path(r.Body, "errors", "phone") == nil {
		t.Fatalf("HP ganda harus 422: %d %s", r.Status, r.Raw)
	}
}

func TestLoginByNikOrPhoneAndRejectWrongPasswordAndAdmin(t *testing.T) {
	e := newEnv(t)
	e.resident("Warga", "3603010101900001", "81234567890", enums.VerificationVerified)
	e.staff("a@desaku.test", enums.RoleAdmin)

	for _, id := range []string{"3603010101900001", "0812-3456-7890", "+6281234567890"} {
		if r := e.do("POST", "/api/v1/auth/login", "", map[string]any{"identifier": id, "password": "demo1234"}); r.Status != 200 || r.Body["token"] == nil {
			t.Fatalf("login %q gagal: %d %s", id, r.Status, r.Raw)
		}
	}
	if r := e.do("POST", "/api/v1/auth/login", "", map[string]any{"identifier": "81234567890", "password": "salah"}); r.Status != 401 {
		t.Fatalf("sandi salah harus 401, dapat %d", r.Status)
	}
	// admin tidak boleh memakai login mobile
	if r := e.do("POST", "/api/v1/auth/login", "", map[string]any{"identifier": "a@desaku.test", "password": "rahasia123"}); r.Status != 401 {
		t.Fatalf("admin di login mobile harus 401, dapat %d", r.Status)
	}
}

func TestEndpointsRequireTokenAndLogoutRevokes(t *testing.T) {
	e := newEnv(t)
	if r := e.do("GET", "/api/v1/me", "", nil); r.Status != 401 {
		t.Fatalf("tanpa token harus 401, dapat %d", r.Status)
	}
	u := e.resident("W", "3603010101900001", "81234567890", enums.VerificationVerified)
	tok := e.token(u)
	r := e.do("GET", "/api/v1/me", tok, nil)
	if r.Status != 200 || path(r.Body, "data", "name") != "W" {
		t.Fatalf("/me harus terbungkus data: %d %s", r.Status, r.Raw)
	}
	if r := e.do("POST", "/api/v1/auth/logout", tok, nil); r.Status != 200 {
		t.Fatalf("logout %d", r.Status)
	}
	if r := e.do("GET", "/api/v1/me", tok, nil); r.Status != 401 {
		t.Fatalf("token yang sudah logout harus ditolak, dapat %d", r.Status)
	}
}

func TestLoginIsRateLimited(t *testing.T) {
	e := newEnv(t)
	for i := 0; i < 5; i++ {
		e.do("POST", "/api/v1/auth/login", "", map[string]any{"identifier": "81200000000", "password": "x"})
	}
	if r := e.do("POST", "/api/v1/auth/login", "", map[string]any{"identifier": "81200000000", "password": "x"}); r.Status != 429 {
		t.Fatalf("percobaan ke-6 harus 429, dapat %d", r.Status)
	}
}

func TestForgotAndResetPassword(t *testing.T) {
	e := newEnv(t)
	u := e.resident("W", "3603010101900001", "81234567890", enums.VerificationVerified)
	old := e.token(u)

	// nomor tak terdaftar: respons sama, tanpa kode
	r := e.do("POST", "/api/v1/auth/forgot-password", "", map[string]any{"phone": "81200001111"})
	if r.Status != 200 || r.Body["debug_code"] != nil {
		t.Fatalf("nomor tak terdaftar: %d %s", r.Status, r.Raw)
	}
	r = e.do("POST", "/api/v1/auth/forgot-password", "", map[string]any{"phone": "0812-3456-7890"})
	code, _ := r.Body["debug_code"].(string)
	if r.Status != 200 || len(code) != 6 {
		t.Fatalf("harus mengembalikan debug_code saat debug: %s", r.Raw)
	}
	if r := e.do("POST", "/api/v1/auth/reset-password", "", map[string]any{"phone": "81234567890", "code": "000000", "password": "sandibaru1"}); r.Status != 422 {
		t.Fatalf("kode salah harus 422, dapat %d", r.Status)
	}
	if r := e.do("POST", "/api/v1/auth/reset-password", "", map[string]any{"phone": "81234567890", "code": code, "password": "sandibaru1"}); r.Status != 200 {
		t.Fatalf("reset gagal: %d %s", r.Status, r.Raw)
	}
	if r := e.do("GET", "/api/v1/me", old, nil); r.Status != 401 {
		t.Fatalf("token lama harus dicabut, dapat %d", r.Status)
	}
	if r := e.do("POST", "/api/v1/auth/login", "", map[string]any{"identifier": "81234567890", "password": "sandibaru1"}); r.Status != 200 {
		t.Fatalf("login dengan sandi baru gagal: %d", r.Status)
	}
	// kode sekali pakai
	if r := e.do("POST", "/api/v1/auth/reset-password", "", map[string]any{"phone": "81234567890", "code": code, "password": "sandilain12"}); r.Status != 422 {
		t.Fatalf("kode bekas harus ditolak, dapat %d", r.Status)
	}
}

// ---------------------------------------------------------------- kegiatan

func TestUnverifiedResidentCannotRegisterForActivity(t *testing.T) {
	e := newEnv(t)
	u := e.resident("Budi", "3603010303920003", "81298765432", enums.VerificationPending)
	a := e.activity("Posyandu", 48*time.Hour, 10)
	r := e.do("POST", "/api/v1/activities/"+strconv.Itoa(a.ID)+"/register", e.token(u), nil)
	if r.Status != 403 {
		t.Fatalf("harus 403, dapat %d %s", r.Status, r.Raw)
	}
}

func TestActivityRegistrationRules(t *testing.T) {
	e := newEnv(t)
	u := e.resident("W", "3603010101900001", "81234567890", enums.VerificationVerified)
	tok := e.token(u)
	a := e.activity("Posyandu", 72*time.Hour, 1)
	url := "/api/v1/activities/" + strconv.Itoa(a.ID) + "/register"

	r := e.do("POST", url, tok, nil)
	if r.Status != 201 || path(r.Body, "activity", "is_registered") != true || path(r.Body, "activity", "registered") != float64(1) {
		t.Fatalf("daftar: %d %s", r.Status, r.Raw)
	}
	if r := e.do("POST", url, tok, nil); r.Status != 422 || !has(r.Body["message"].(string), "sudah terdaftar") {
		t.Fatalf("daftar ganda: %d %s", r.Status, r.Raw)
	}
	// kuota penuh untuk warga lain
	u2 := e.resident("W2", "3603010101900002", "81234567891", enums.VerificationVerified)
	if r := e.do("POST", url, e.token(u2), nil); r.Status != 422 || !has(r.Body["message"].(string), "Kuota") {
		t.Fatalf("kuota penuh: %d %s", r.Status, r.Raw)
	}
	// kegiatan lampau & dibatalkan
	past := e.activity("Lalu", -2*time.Hour, 5)
	if r := e.do("POST", "/api/v1/activities/"+strconv.Itoa(past.ID)+"/register", tok, nil); r.Status != 422 || !has(r.Body["message"].(string), "sudah lewat") {
		t.Fatalf("lampau: %d %s", r.Status, r.Raw)
	}
	cancelled := e.activity("Batal", 72*time.Hour, 5)
	e.db.Model(cancelled).Update("status", enums.ActivityCancelled)
	if r := e.do("POST", "/api/v1/activities/"+strconv.Itoa(cancelled.ID)+"/register", tok, nil); r.Status != 422 || !has(r.Body["message"].(string), "dibatalkan") {
		t.Fatalf("dibatalkan: %d %s", r.Status, r.Raw)
	}
	// daftar tidak menampilkan yang dibatalkan, dan "me/activities" hanya milik saya
	list := e.do("GET", "/api/v1/activities", tok, nil)
	if items, _ := list.Body["data"].([]any); len(items) != 2 {
		t.Fatalf("daftar kegiatan harus 2 (tanpa dibatalkan): %s", list.Raw)
	}
	mine := e.do("GET", "/api/v1/me/activities", tok, nil)
	if items, _ := mine.Body["data"].([]any); len(items) != 1 {
		t.Fatalf("me/activities harus 1: %s", mine.Raw)
	}
}

func TestCancelOnlyUntil24HoursBeforeStartAndCanReRegister(t *testing.T) {
	e := newEnv(t)
	u := e.resident("W", "3603010101900001", "81234567890", enums.VerificationVerified)
	tok := e.token(u)

	soon := e.activity("Besok pagi", 5*time.Hour, 10)
	e.do("POST", "/api/v1/activities/"+strconv.Itoa(soon.ID)+"/register", tok, nil)
	if r := e.do("DELETE", "/api/v1/activities/"+strconv.Itoa(soon.ID)+"/register", tok, nil); r.Status != 422 || !has(r.Body["message"].(string), "Batas waktu") {
		t.Fatalf("batal < 24 jam harus ditolak: %d %s", r.Status, r.Raw)
	}

	far := e.activity("Pekan depan", 7*24*time.Hour, 10)
	url := "/api/v1/activities/" + strconv.Itoa(far.ID) + "/register"
	e.do("POST", url, tok, nil)
	if r := e.do("DELETE", url, tok, nil); r.Status != 200 || path(r.Body, "activity", "is_registered") != false {
		t.Fatalf("batal harus berhasil: %d %s", r.Status, r.Raw)
	}
	if r := e.do("POST", url, tok, nil); r.Status != 201 {
		t.Fatalf("daftar ulang setelah batal harus berhasil: %d %s", r.Status, r.Raw)
	}
}

func TestConcurrentRegistrationNeverExceedsQuota(t *testing.T) {
	e := newEnv(t)
	a := e.activity("Rebutan", 72*time.Hour, 3)
	toks := make([]string, 8)
	for i := range toks {
		u := e.resident("W", "36030101019001"+strconv.Itoa(10+i), "8123456780"+strconv.Itoa(i), enums.VerificationVerified)
		toks[i] = e.token(u)
	}
	done := make(chan int, len(toks))
	for _, tk := range toks {
		go func(tk string) {
			done <- e.do("POST", "/api/v1/activities/"+strconv.Itoa(a.ID)+"/register", tk, nil).Status
		}(tk)
	}
	ok := 0
	for range toks {
		if <-done == 201 {
			ok++
		}
	}
	var n int64
	e.db.Model(&models.ActivityRegistration{}).Where("activity_id = ?", a.ID).Count(&n)
	if ok != 3 || n != 3 {
		t.Fatalf("kuota 3: sukses=%d tersimpan=%d", ok, n)
	}
}

// ---------------------------------------------------------------- bantuan

func submitFields() map[string]string {
	return map[string]string{"data[pekerjaan]": "Buruh tani", "data[tanggungan]": "4", "data[kondisi]": "Hamil"}
}

func twoDocs() []part {
	return []part{{"documents[0]", "ktp.png", pngBytes}, {"documents[1]", "kk.png", pngBytes}}
}

func TestSubmitStoresApplicationDocumentsAndHistory(t *testing.T) {
	e := newEnv(t)
	u := e.resident("W", "3603010101900001", "81234567890", enums.VerificationVerified)
	tok := e.token(u)
	p := e.program("BLT", true)
	url := "/api/v1/aid-programs/" + strconv.Itoa(p.ID) + "/applications"

	r := e.send(e.multipartReq("POST", url, tok, submitFields(), twoDocs()))
	if r.Status != 201 {
		t.Fatalf("kirim: %d %s", r.Status, r.Raw)
	}
	app := r.Body["application"].(map[string]any)
	if app["status"] != "sent" || app["status_label"] != "Dikirim" {
		t.Fatalf("status awal: %v", app["status"])
	}
	if docs, _ := app["documents"].([]any); len(docs) != 2 {
		t.Fatalf("harus 2 dokumen: %v", app["documents"])
	}
	if h, _ := app["history"].([]any); len(h) != 1 {
		t.Fatalf("riwayat harus 1: %v", app["history"])
	}
	if path(app, "answers", "pekerjaan") != "Buruh tani" {
		t.Fatalf("answers: %v", app["answers"])
	}

	// detail program menunjukkan my_application_id
	pr := e.do("GET", "/api/v1/aid-programs/"+strconv.Itoa(p.ID), tok, nil)
	if path(pr.Body, "data", "my_application_id") != app["id"] {
		t.Fatalf("my_application_id: %s", pr.Raw)
	}

	// unduh dokumen oleh pemilik; warga lain tidak bisa melihat/mengunduh
	docID := int(app["documents"].([]any)[0].(map[string]any)["id"].(float64))
	dl := "/api/v1/applications/" + strconv.Itoa(int(app["id"].(float64))) + "/documents/" + strconv.Itoa(docID)
	if r := e.do("GET", dl, tok, nil); r.Status != 200 {
		t.Fatalf("unduh pemilik: %d", r.Status)
	}
	other := e.token(e.resident("X", "3603010101900002", "81234567891", enums.VerificationVerified))
	if r := e.do("GET", dl, other, nil); r.Status != 404 {
		t.Fatalf("warga lain harus 404, dapat %d", r.Status)
	}
	if r := e.do("GET", "/api/v1/applications/"+strconv.Itoa(int(app["id"].(float64))), other, nil); r.Status != 404 {
		t.Fatalf("detail warga lain harus 404, dapat %d", r.Status)
	}
}

func TestSubmitValidationDoubleAndClosedPeriod(t *testing.T) {
	e := newEnv(t)
	u := e.resident("W", "3603010101900001", "81234567890", enums.VerificationVerified)
	tok := e.token(u)
	p := e.program("BLT", true)
	url := "/api/v1/aid-programs/" + strconv.Itoa(p.ID) + "/applications"

	// isian & dokumen kurang
	r := e.send(e.multipartReq("POST", url, tok, map[string]string{"data[pekerjaan]": "Tani", "data[tanggungan]": "abc", "data[kondisi]": "Lain"}, []part{{"documents[0]", "x.txt", []byte("bukan gambar")}}))
	if r.Status != 422 {
		t.Fatalf("harus 422: %d %s", r.Status, r.Raw)
	}
	errs := r.Body["errors"].(map[string]any)
	for _, k := range []string{"data.tanggungan", "data.kondisi", "documents.0", "documents.1"} {
		if errs[k] == nil {
			t.Fatalf("errors.%s harus ada: %s", k, r.Raw)
		}
	}

	if r := e.send(e.multipartReq("POST", url, tok, submitFields(), twoDocs())); r.Status != 201 {
		t.Fatalf("kirim pertama: %d %s", r.Status, r.Raw)
	}
	if r := e.send(e.multipartReq("POST", url, tok, submitFields(), twoDocs())); r.Status != 422 || !has(r.Body["message"].(string), "Pengajuan ganda") {
		t.Fatalf("pengajuan ganda: %d %s", r.Status, r.Raw)
	}

	closed := e.program("Lama", false)
	url2 := "/api/v1/aid-programs/" + strconv.Itoa(closed.ID) + "/applications"
	if r := e.send(e.multipartReq("POST", url2, tok, submitFields(), twoDocs())); r.Status != 422 || !has(r.Body["message"].(string), "ditutup") {
		t.Fatalf("periode tutup: %d %s", r.Status, r.Raw)
	}
}

func TestResubmitAllowedOnlyWhenNeedsFixAndKeepsOldDocuments(t *testing.T) {
	e := newEnv(t)
	u := e.resident("W", "3603010101900001", "81234567890", enums.VerificationVerified)
	tok := e.token(u)
	p := e.program("BLT", true)
	r := e.send(e.multipartReq("POST", "/api/v1/aid-programs/"+strconv.Itoa(p.ID)+"/applications", tok, submitFields(), twoDocs()))
	id := strconv.Itoa(int(r.Body["application"].(map[string]any)["id"].(float64)))
	url := "/api/v1/applications/" + id + "/resubmit"

	if r := e.send(e.multipartReq("POST", url, tok, submitFields(), nil)); r.Status != 422 || !has(r.Body["message"].(string), "tidak dapat diperbaiki") {
		t.Fatalf("status sent tidak boleh diperbaiki: %d %s", r.Status, r.Raw)
	}

	e.db.Model(&models.AidApplication{}).Where("id = ?", id).Updates(map[string]any{"status": enums.AppNeedsFix, "status_reason": "KK buram"})
	// kirim ulang hanya dokumen KK; KTP lama tetap
	f := submitFields()
	f["data[pekerjaan]"] = "Pedagang"
	r = e.send(e.multipartReq("POST", url, tok, f, []part{{"documents[1]", "kk2.png", pngBytes}}))
	if r.Status != 200 {
		t.Fatalf("resubmit: %d %s", r.Status, r.Raw)
	}
	app := r.Body["application"].(map[string]any)
	if app["status"] != "sent" || app["reason"] != nil || path(app, "answers", "pekerjaan") != "Pedagang" {
		t.Fatalf("setelah resubmit: %v", app)
	}
	docs := app["documents"].([]any)
	if len(docs) != 2 {
		t.Fatalf("harus tetap 2 dokumen: %v", docs)
	}
	names := map[string]string{}
	for _, d := range docs {
		m := d.(map[string]any)
		names[m["label"].(string)] = m["file_name"].(string)
	}
	if names["Foto KTP"] != "ktp.png" || names["Foto KK"] != "kk2.png" {
		t.Fatalf("dokumen: %v", names)
	}
	if h := app["history"].([]any); len(h) != 2 || h[1].(map[string]any)["reason"] != "Warga mengirim ulang perbaikan." {
		t.Fatalf("riwayat: %v", h)
	}
}

func TestNotificationsFlow(t *testing.T) {
	e := newEnv(t)
	u := e.resident("W", "3603010101900001", "81234567890", enums.VerificationVerified)
	tok := e.token(u)
	a := e.activity("Posyandu", 72*time.Hour, 5)
	e.do("POST", "/api/v1/activities/"+strconv.Itoa(a.ID)+"/register", tok, nil)

	if r := e.do("GET", "/api/v1/notifications/unread-count", tok, nil); r.Body["count"] != float64(1) {
		t.Fatalf("unread: %s", r.Raw)
	}
	list := e.do("GET", "/api/v1/notifications", tok, nil)
	items := list.Body["data"].([]any)
	n := items[0].(map[string]any)
	if n["type"] != "activity" || n["target_id"] != strconv.Itoa(a.ID) || n["read"] != false {
		t.Fatalf("notif: %v", n)
	}
	if r := e.do("POST", "/api/v1/notifications/"+n["id"].(string)+"/read", tok, nil); r.Status != 200 || r.Body["read"] != true {
		t.Fatalf("read: %s", r.Raw)
	}
	if r := e.do("GET", "/api/v1/notifications/unread-count", tok, nil); r.Body["count"] != float64(0) {
		t.Fatalf("unread setelah read: %s", r.Raw)
	}
	// notifikasi milik orang lain tidak bisa dibaca
	other := e.token(e.resident("X", "3603010101900002", "81234567891", enums.VerificationVerified))
	if r := e.do("POST", "/api/v1/notifications/"+n["id"].(string)+"/read", other, nil); r.Status != 404 {
		t.Fatalf("notif orang lain harus 404, dapat %d", r.Status)
	}
}

func TestProfilePhotoAndPhoneUpdate(t *testing.T) {
	e := newEnv(t)
	u := e.resident("W", "3603010101900001", "81234567890", enums.VerificationVerified)
	e.resident("X", "3603010101900002", "81299990000", enums.VerificationVerified)
	tok := e.token(u)

	if r := e.do("PATCH", "/api/v1/me", tok, map[string]any{"phone": "081299990000"}); r.Status != 422 {
		t.Fatalf("HP milik orang lain harus 422, dapat %d %s", r.Status, r.Raw)
	}
	if r := e.do("PATCH", "/api/v1/me", tok, map[string]any{"phone": "0811 2222 333"}); r.Status != 200 || path(r.Body, "data", "phone") != "8112222333" {
		t.Fatalf("ubah HP: %d %s", r.Status, r.Raw)
	}
	r := e.send(e.multipartReq("POST", "/api/v1/me/photo", tok, nil, []part{{"photo", "me.png", pngBytes}}))
	url, _ := path(r.Body, "data", "photo_url").(string)
	if r.Status != 200 || url == "" {
		t.Fatalf("foto: %d %s", r.Status, r.Raw)
	}
	// berkas publik bisa diakses lewat /storage
	res := e.do("GET", url[len(e.srv.URL):], "", nil)
	if res.Status != 200 {
		t.Fatalf("foto publik %s: %d", url, res.Status)
	}
	// file bukan gambar ditolak
	bad := e.send(e.multipartReq("POST", "/api/v1/me/photo", tok, nil, []part{{"photo", "x.png", []byte("<?php echo 1;")}}))
	if bad.Status != 422 {
		t.Fatalf("bukan gambar harus 422, dapat %d", bad.Status)
	}
	// daftar isi /storage tidak boleh terbuka
	if r := e.do("GET", "/storage/", "", nil); r.Status == 200 {
		t.Fatalf("listing /storage/ harus ditolak")
	}
}
