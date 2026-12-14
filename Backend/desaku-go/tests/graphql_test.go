package tests

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"strconv"
	"testing"
	"time"

	"desaku/app/enums"
	"desaku/app/models"
)

func TestGraphQLRequiresAuthAndReturnsErrorCodes(t *testing.T) {
	e := newEnv(t)
	if _, code, _ := e.gql("", `{ me { id } }`, nil); code != "UNAUTHENTICATED" {
		t.Fatalf("tanpa token: %q", code)
	}
	if _, code, _ := e.gql("token-ngawur", `{ aidPrograms { id } }`, nil); code != "UNAUTHENTICATED" {
		t.Fatalf("token salah: %q", code)
	}
	u := e.resident("W", "3603010101900001", "81234567890", enums.VerificationVerified)
	data, code, msg := e.gql(e.token(u), `{ me { name nikMasked role verificationStatus } }`, nil)
	if code != "" {
		t.Fatalf("me: %s %s", code, msg)
	}
	if path(data, "me", "role") != "RESIDENT" || path(data, "me", "verificationStatus") != "VERIFIED" || path(data, "me", "nikMasked") != "3603 •••• •••• 0001" {
		t.Fatalf("me: %v", data)
	}
	// NIK mentah tidak pernah bisa diminta
	if _, code, _ := e.gql(e.token(u), `{ me { nik } }`, nil); code == "" {
		t.Fatal("field nik tidak boleh ada di skema")
	}
}

func TestGraphQLRegisterLoginAndSharedRateLimit(t *testing.T) {
	e := newEnv(t)
	data, code, msg := e.gql("", `mutation($i: RegisterInput!) { register(input: $i) { token user { verificationStatus phone } } }`,
		map[string]any{"i": map[string]any{"name": "Ani", "nik": "3603010101900042", "kk": "3603010101900043", "phone": "0812 3456 7000", "password": "rahasia123"}})
	if code != "" || path(data, "register", "user", "verificationStatus") != "PENDING" {
		t.Fatalf("register: %s %s %v", code, msg, data)
	}
	// duplikat → VALIDATION dengan fields
	r := e.do("POST", "/graphql", "", map[string]any{"query": `mutation($i: RegisterInput!) { register(input: $i) { token } }`,
		"variables": map[string]any{"i": map[string]any{"name": "Ani", "nik": "3603010101900042", "kk": "3603010101900043", "phone": "81299990000", "password": "rahasia123"}}})
	ext := r.Body["errors"].([]any)[0].(map[string]any)["extensions"].(map[string]any)
	if ext["code"] != "VALIDATION" || path(ext, "fields", "nik") == nil {
		t.Fatalf("duplikat: %s", r.Raw)
	}

	// login lewat GraphQL dan REST berbagi satu pembatas: 3 lewat REST + 2 lewat GraphQL = 5, ke-6 ditolak
	for i := 0; i < 3; i++ {
		e.do("POST", "/api/v1/auth/login", "", map[string]any{"identifier": "81200000000", "password": "x"})
	}
	for i := 0; i < 2; i++ {
		e.gql("", `mutation { login(identifier: "81200000000", password: "x") { token } }`, nil)
	}
	_, code, _ = e.gql("", `mutation { login(identifier: "81200000000", password: "x") { token } }`, nil)
	if code != "RATE_LIMITED" {
		t.Fatalf("percobaan ke-6 harus RATE_LIMITED, dapat %q", code)
	}
	// alias berulang dalam satu permintaan tidak lolos dari pembatas
	e2 := newEnv(t)
	q := ""
	for i := 0; i < 8; i++ {
		q += "a" + strconv.Itoa(i) + `: login(identifier: "81200000001", password: "x") { token } `
	}
	r = e2.do("POST", "/graphql", "", map[string]any{"query": "mutation { " + q + "}"})
	limited := 0
	for _, er := range r.Body["errors"].([]any) {
		if er.(map[string]any)["extensions"].(map[string]any)["code"] == "RATE_LIMITED" {
			limited++
		}
	}
	if limited != 3 {
		t.Fatalf("8 alias → 5 lolos, 3 dibatasi; dapat %d dibatasi", limited)
	}
}

func TestGraphQLRoleGuards(t *testing.T) {
	e := newEnv(t)
	resident := e.token(e.resident("W", "3603010101900001", "81234567890", enums.VerificationVerified))
	pending := e.token(e.resident("P", "3603010101900002", "81234567891", enums.VerificationPending))
	content := e.token(e.staff("konten@desaku.test", enums.RoleContentAdmin))
	admin := e.token(e.staff("admin@desaku.test", enums.RoleAdmin))

	// warga tidak boleh memakai API admin
	if _, code, _ := e.gql(resident, `{ adminDashboard { days } }`, nil); code != "FORBIDDEN" {
		t.Fatalf("warga → adminDashboard: %q", code)
	}
	if _, code, _ := e.gql(resident, `{ residents { items { id } } }`, nil); code != "FORBIDDEN" {
		t.Fatalf("warga → residents: %q", code)
	}
	// admin konten: kegiatan/berita boleh, verifikasi warga & pengajuan tidak
	if _, code, _ := e.gql(content, `{ adminActivities { items { id } } }`, nil); code != "" {
		t.Fatalf("konten → adminActivities: %q", code)
	}
	for _, q := range []string{`{ residents { items { id } } }`, `{ adminApplications { items { id } } }`, `{ activityLogs { items { id } } }`, `{ adminUsers { id } }`} {
		if _, code, _ := e.gql(content, q, nil); code != "FORBIDDEN" {
			t.Fatalf("konten → %s: %q", q, code)
		}
	}
	// warga belum terverifikasi tidak boleh daftar kegiatan / ajukan bantuan (BR-01)
	a := e.activity("Posyandu", 72*time.Hour, 5)
	if _, code, msg := e.gql(pending, `mutation($id: ID!) { registerForActivity(activityId: $id) { id } }`, map[string]any{"id": strconv.Itoa(a.ID)}); code != "FORBIDDEN" {
		t.Fatalf("pending: %q %s", code, msg)
	}
	// admin penuh boleh
	if _, code, msg := e.gql(admin, `{ residents { items { id } pageInfo { total } } }`, nil); code != "" {
		t.Fatalf("admin → residents: %q %s", code, msg)
	}
	// admin tidak bisa mendaftar kegiatan sebagai warga
	if _, code, _ := e.gql(admin, `mutation($id: ID!) { registerForActivity(activityId: $id) { id } }`, map[string]any{"id": strconv.Itoa(a.ID)}); code != "FORBIDDEN" {
		t.Fatalf("admin → registerForActivity: %q", code)
	}
}

func TestGraphQLAdminLoginOnlyForStaff(t *testing.T) {
	e := newEnv(t)
	e.staff("admin@desaku.test", enums.RoleAdmin)
	e.resident("W", "3603010101900001", "81234567890", enums.VerificationVerified)

	data, code, _ := e.gql("", `mutation { adminLogin(email: "ADMIN@desaku.test", password: "rahasia123") { token user { role } } }`, nil)
	if code != "" || path(data, "adminLogin", "user", "role") != "ADMIN" {
		t.Fatalf("adminLogin: %s %v", code, data)
	}
	if _, code, _ := e.gql("", `mutation { adminLogin(email: "admin@desaku.test", password: "salah") { token } }`, nil); code != "UNAUTHENTICATED" {
		t.Fatalf("sandi salah: %q", code)
	}
	// warga tidak bisa login lewat adminLogin (tidak punya email)
	if _, code, _ := e.gql("", `mutation { adminLogin(email: "w@x.test", password: "demo1234") { token } }`, nil); code == "" {
		t.Fatal("warga tidak boleh lolos adminLogin")
	}
	// admin tidak bisa memakai login warga
	if _, code, _ := e.gql("", `mutation { login(identifier: "admin@desaku.test", password: "rahasia123") { token } }`, nil); code != "UNAUTHENTICATED" {
		t.Fatalf("admin di login warga: %q", code)
	}
}

func TestGraphQLApproveRejectResidentNotifiesAndLogs(t *testing.T) {
	e := newEnv(t)
	admin := e.token(e.staff("admin@desaku.test", enums.RoleAdmin))
	p1 := e.resident("Budi", "3603010303920003", "81298765432", enums.VerificationPending)
	p2 := e.resident("Cici", "3603010303920004", "81298765433", enums.VerificationPending)

	// alasan wajib saat menolak
	if _, code, _ := e.gql(admin, `mutation($id: ID!) { rejectResident(id: $id, reason: "  ") { id } }`, map[string]any{"id": strconv.Itoa(p2.ID)}); code != "VALIDATION" {
		t.Fatalf("alasan kosong: %q", code)
	}
	d, code, msg := e.gql(admin, `mutation($id: ID!) { approveResident(id: $id) { verificationStatus } }`, map[string]any{"id": strconv.Itoa(p1.ID)})
	if code != "" || path(d, "approveResident", "verificationStatus") != "VERIFIED" {
		t.Fatalf("approve: %s %s", code, msg)
	}
	d, _, _ = e.gql(admin, `mutation($id: ID!) { rejectResident(id: $id, reason: "KK tidak sesuai") { verificationStatus rejectReason } }`, map[string]any{"id": strconv.Itoa(p2.ID)})
	if path(d, "rejectResident", "rejectReason") != "KK tidak sesuai" {
		t.Fatalf("reject: %v", d)
	}
	var n int64
	e.db.Model(&models.Notification{}).Where("user_id = ?", p1.ID).Count(&n)
	if n != 1 {
		t.Fatalf("notifikasi akun harus 1, dapat %d", n)
	}
	var logs int64
	e.db.Model(&models.ActivityLog{}).Count(&logs)
	if logs != 2 {
		t.Fatalf("log admin harus 2, dapat %d", logs)
	}
	// setelah disetujui, warga boleh memakai layanan
	a := e.activity("Posyandu", 72*time.Hour, 5)
	if _, code, msg := e.gql(e.token(p1), `mutation($id: ID!) { registerForActivity(activityId: $id) { isRegistered registered } }`, map[string]any{"id": strconv.Itoa(a.ID)}); code != "" {
		t.Fatalf("daftar setelah verifikasi: %s %s", code, msg)
	}
}

func TestGraphQLApplicationStatusWorkflow(t *testing.T) {
	e := newEnv(t)
	admin := e.token(e.staff("admin@desaku.test", enums.RoleAdmin))
	u := e.resident("W", "3603010101900001", "81234567890", enums.VerificationVerified)
	tok := e.token(u)
	p := e.program("BLT", true)
	r := e.send(e.multipartReq("POST", "/api/v1/aid-programs/"+strconv.Itoa(p.ID)+"/applications", tok, submitFields(), twoDocs()))
	id := strconv.Itoa(int(r.Body["application"].(map[string]any)["id"].(float64)))

	change := `mutation($id: ID!, $s: ApplicationStatus!, $r: String) { changeApplicationStatus(applicationId: $id, status: $s, reason: $r) { status statusLabel reason history { status } } }`
	// perlu perbaikan tanpa alasan → ditolak
	if _, code, msg := e.gql(admin, change, map[string]any{"id": id, "s": "NEEDS_FIX"}); code != "BUSINESS_RULE" || !has(msg, "Alasan wajib") {
		t.Fatalf("tanpa alasan: %q %s", code, msg)
	}
	d, code, msg := e.gql(admin, change, map[string]any{"id": id, "s": "NEEDS_FIX", "r": "KK buram"})
	if code != "" || path(d, "changeApplicationStatus", "statusLabel") != "Perlu Perbaikan" {
		t.Fatalf("needs_fix: %s %s %v", code, msg, d)
	}
	// warga melihat alasan lewat REST (Flutter) & diberi notifikasi
	app := e.do("GET", "/api/v1/applications/"+id, tok, nil)
	if path(app.Body, "data", "reason") != "KK buram" || path(app.Body, "data", "status") != "needs_fix" {
		t.Fatalf("REST melihat perubahan GraphQL: %s", app.Raw)
	}
	var n int64
	e.db.Model(&models.Notification{}).Where("user_id = ? AND title = ?", u.ID, "Status pengajuan berubah").Count(&n)
	if n != 1 {
		t.Fatalf("notifikasi status: %d", n)
	}
	// status tidak dikenal (SENT tidak boleh dipilih admin)
	if _, code, _ := e.gql(admin, change, map[string]any{"id": id, "s": "SENT"}); code != "BUSINESS_RULE" {
		t.Fatalf("SENT: %q", code)
	}
	// setujui → final, tidak bisa diubah lagi
	e.gql(admin, change, map[string]any{"id": id, "s": "APPROVED"})
	if _, code, msg := e.gql(admin, change, map[string]any{"id": id, "s": "REJECTED", "r": "x"}); code != "BUSINESS_RULE" || !has(msg, "tidak dapat diubah") {
		t.Fatalf("final: %q %s", code, msg)
	}
	// riwayat lengkap: sent, needs_fix, approved
	d, _, _ = e.gql(admin, `query($id: ID!) { adminApplication(id: $id) { history { status } user { name } program { name } } }`, map[string]any{"id": id})
	if h := path(d, "adminApplication", "history").([]any); len(h) != 3 {
		t.Fatalf("riwayat: %v", h)
	}
}

func TestGraphQLMultipartUploadSubmitApplication(t *testing.T) {
	e := newEnv(t)
	u := e.resident("W", "3603010101900001", "81234567890", enums.VerificationVerified)
	tok := e.token(u)
	p := e.program("BLT", true)

	ops, _ := json.Marshal(map[string]any{
		"query": `mutation($pid: ID!, $a: [AnswerInput!]!, $d: [DocumentInput!]!) {
			submitApplication(programId: $pid, answers: $a, documents: $d) { id status answers { key label value } documents { label fileName sizeBytes downloadUrl } }
		}`,
		"variables": map[string]any{"pid": strconv.Itoa(p.ID),
			"a": []map[string]string{{"key": "pekerjaan", "value": "Buruh tani"}, {"key": "tanggungan", "value": "4"}, {"key": "kondisi", "value": "Hamil"}},
			"d": []map[string]any{{"index": 0, "file": nil}, {"index": 1, "file": nil}}},
	})
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	_ = mw.WriteField("operations", string(ops))
	_ = mw.WriteField("map", `{"0":["variables.d.0.file"],"1":["variables.d.1.file"]}`)
	for i, name := range []string{"ktp.png", "kk.png"} {
		h := textproto.MIMEHeader{}
		h.Set("Content-Disposition", `form-data; name="`+strconv.Itoa(i)+`"; filename="`+name+`"`)
		h.Set("Content-Type", "image/png")
		w, _ := mw.CreatePart(h)
		_, _ = w.Write(pngBytes)
	}
	_ = mw.Close()
	req, _ := http.NewRequest("POST", e.srv.URL+"/graphql", &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+tok)
	r := e.send(req)
	if r.Body["errors"] != nil {
		t.Fatalf("upload: %s", r.Raw)
	}
	app := path(r.Body, "data", "submitApplication").(map[string]any)
	if app["status"] != "SENT" || len(app["documents"].([]any)) != 2 {
		t.Fatalf("hasil: %v", app)
	}
	if a := app["answers"].([]any); a[0].(map[string]any)["label"] != "Pekerjaan" {
		t.Fatalf("answers harus berurutan sesuai form & berlabel: %v", a)
	}
	// URL unduhan mengarah ke REST dan benar-benar bisa diunduh pemilik
	dl := app["documents"].([]any)[0].(map[string]any)["downloadUrl"].(string)
	if res := e.do("GET", dl[len(e.srv.URL):], tok, nil); res.Status != 200 {
		t.Fatalf("unduh %s: %d", dl, res.Status)
	}
}

func TestGraphQLNewActivityNotifiesVerifiedResidentsOnly(t *testing.T) {
	e := newEnv(t)
	content := e.token(e.staff("konten@desaku.test", enums.RoleContentAdmin))
	v := e.resident("V", "3603010101900001", "81234567890", enums.VerificationVerified)
	p := e.resident("P", "3603010101900002", "81234567891", enums.VerificationPending)

	q := `mutation($i: ActivityInput!) { createActivity(input: $i) { id title quota registered } }`
	// waktu mulai harus di masa depan
	if _, code, _ := e.gql(content, q, map[string]any{"i": map[string]any{"title": "Lalu", "description": "d", "startsAt": time.Now().Add(-time.Hour).Format(time.RFC3339),
		"location": "L", "organizer": "O", "category": "K", "quota": 10}}); code != "VALIDATION" {
		t.Fatalf("waktu lampau: %q", code)
	}
	d, code, msg := e.gql(content, q, map[string]any{"i": map[string]any{"title": "Posyandu", "description": "d", "startsAt": time.Now().Add(72 * time.Hour).Format(time.RFC3339),
		"location": "L", "organizer": "O", "category": "K", "quota": 10}})
	if code != "" {
		t.Fatalf("createActivity: %s %s", code, msg)
	}
	var nv, np int64
	e.db.Model(&models.Notification{}).Where("user_id = ?", v.ID).Count(&nv)
	e.db.Model(&models.Notification{}).Where("user_id = ?", p.ID).Count(&np)
	if nv != 1 || np != 0 {
		t.Fatalf("notifikasi: terverifikasi=%d pending=%d", nv, np)
	}

	// kuota tidak boleh di bawah jumlah pendaftar; kegiatan berpendaftar tidak boleh dihapus
	id := path(d, "createActivity", "id").(string)
	e.gql(e.token(v), `mutation($id: ID!) { registerForActivity(activityId: $id) { id } }`, map[string]any{"id": id})
	upd := `mutation($id: ID!, $i: ActivityInput!) { updateActivity(id: $id, input: $i) { quota } }`
	in := map[string]any{"title": "Posyandu", "description": "d", "startsAt": time.Now().Add(72 * time.Hour).Format(time.RFC3339), "location": "L", "organizer": "O", "category": "K", "quota": 0}
	if _, code, _ := e.gql(content, upd, map[string]any{"id": id, "i": in}); code != "VALIDATION" {
		t.Fatalf("kuota 0: %q", code)
	}
	if _, code, msg := e.gql(content, `mutation($id: ID!) { deleteActivity(id: $id) { message } }`, map[string]any{"id": id}); code != "BUSINESS_RULE" || !has(msg, "Batalkan kegiatan") {
		t.Fatalf("hapus berpendaftar: %q %s", code, msg)
	}
	// batalkan → peserta diberi tahu
	if _, code, _ := e.gql(content, `mutation($id: ID!) { cancelActivity(id: $id) { isCancelled status } }`, map[string]any{"id": id}); code != "" {
		t.Fatalf("cancel: %q", code)
	}
	e.db.Model(&models.Notification{}).Where("user_id = ? AND title = ?", v.ID, "Kegiatan dibatalkan").Count(&nv)
	if nv != 1 {
		t.Fatalf("peserta harus diberi tahu: %d", nv)
	}
}

func TestGraphQLAnnouncementBroadcastsButNewsDoesNot(t *testing.T) {
	e := newEnv(t)
	content := e.token(e.staff("konten@desaku.test", enums.RoleContentAdmin))
	v := e.resident("V", "3603010101900001", "81234567890", enums.VerificationVerified)
	q := `mutation($i: NewsInput!) { createNews(input: $i) { id category author } }`
	now := time.Now().Format(time.RFC3339)

	e.gql(content, q, map[string]any{"i": map[string]any{"title": "Berita biasa", "body": "isi", "category": "BERITA", "publishedAt": now}})
	var n int64
	e.db.Model(&models.Notification{}).Where("user_id = ?", v.ID).Count(&n)
	if n != 0 {
		t.Fatalf("berita biasa tidak boleh broadcast: %d", n)
	}
	e.gql(content, q, map[string]any{"i": map[string]any{"title": "Pengumuman", "body": "baris satu\n\nbaris dua", "category": "PENGUMUMAN", "publishedAt": now}})
	e.db.Model(&models.Notification{}).Where("user_id = ?", v.ID).Count(&n)
	if n != 1 {
		t.Fatalf("pengumuman harus broadcast: %d", n)
	}
	// berita terjadwal belum tampil di daftar warga
	e.gql(content, q, map[string]any{"i": map[string]any{"title": "Nanti", "body": "x", "category": "BERITA", "publishedAt": time.Now().Add(48 * time.Hour).Format(time.RFC3339)}})
	list := e.do("GET", "/api/v1/news", e.token(v), nil)
	if items := list.Body["data"].([]any); len(items) != 2 {
		t.Fatalf("daftar warga harus 2 (tanpa terjadwal): %s", list.Raw)
	}
	if items := list.Body["data"].([]any); items[0].(map[string]any)["excerpt"] == nil {
		t.Fatalf("excerpt harus ada")
	}
}

func TestGraphQLProgramInputValidationAndDelete(t *testing.T) {
	e := newEnv(t)
	admin := e.token(e.staff("admin@desaku.test", enums.RoleAdmin))
	create := `mutation($i: AidProgramInput!) { createAidProgram(input: $i) { id name isOpen formFields { key kind options } } }`
	base := func() map[string]any {
		return map[string]any{"name": "Program Baru", "description": "d", "icon": "payments", "requirements": []string{"a"},
			"requiredDocuments": []string{"KTP"}, "periodStart": time.Now().AddDate(0, 0, -1).Format("2006-01-02"),
			"periodEnd": time.Now().AddDate(0, 0, 10).Format("2006-01-02"), "isActive": true,
			"formFields": []map[string]any{{"key": "alasan", "label": "Alasan", "kind": "MULTILINE"}}}
	}
	d, code, msg := e.gql(admin, create, map[string]any{"i": base()})
	if code != "" || path(d, "createAidProgram", "isOpen") != true {
		t.Fatalf("buat: %s %s", code, msg)
	}
	bad := base()
	bad["formFields"] = []map[string]any{{"key": "Alasan Salah", "label": "A", "kind": "CHOICE"}}
	if _, code, _ := e.gql(admin, create, map[string]any{"i": bad}); code != "VALIDATION" {
		t.Fatalf("key tidak valid / choice tanpa options: %q", code)
	}
	bad = base()
	bad["periodEnd"] = time.Now().AddDate(0, 0, -5).Format("2006-01-02")
	if _, code, _ := e.gql(admin, create, map[string]any{"i": bad}); code != "VALIDATION" {
		t.Fatalf("akhir sebelum mulai: %q", code)
	}
	// program yang sudah punya pengajuan tidak boleh dihapus
	p := e.program("Ada pengajuan", true)
	u := e.resident("W", "3603010101900001", "81234567890", enums.VerificationVerified)
	e.send(e.multipartReq("POST", "/api/v1/aid-programs/"+strconv.Itoa(p.ID)+"/applications", e.token(u), submitFields(), twoDocs()))
	if _, code, msg := e.gql(admin, `mutation($id: ID!) { deleteAidProgram(id: $id) { message } }`, map[string]any{"id": strconv.Itoa(p.ID)}); code != "BUSINESS_RULE" || !has(msg, "Nonaktifkan") {
		t.Fatalf("hapus berpengajuan: %q %s", code, msg)
	}
}

func TestGraphQLDashboardForFullAndContentAdmin(t *testing.T) {
	e := newEnv(t)
	admin := e.token(e.staff("admin@desaku.test", enums.RoleAdmin))
	content := e.token(e.staff("konten@desaku.test", enums.RoleContentAdmin))
	e.resident("P", "3603010101900002", "81234567891", enums.VerificationPending)
	e.activity("Posyandu", 72*time.Hour, 10)

	q := `query($r: Int) { adminDashboard(range: $r) { days full kpi { pending upcoming residentsTotal newResidents } newResidentsSeries { value } statusParts { label value } activities { name state } } }`
	d, code, msg := e.gql(admin, q, map[string]any{"r": 7})
	if code != "" {
		t.Fatalf("dashboard: %s %s", code, msg)
	}
	if path(d, "adminDashboard", "days") != float64(7) || path(d, "adminDashboard", "full") != true || path(d, "adminDashboard", "kpi", "pending") != float64(1) {
		t.Fatalf("dashboard penuh: %v", d)
	}
	if s := path(d, "adminDashboard", "newResidentsSeries").([]any); len(s) != 7 {
		t.Fatalf("deret harus terisi nol untuk seluruh rentang (7), dapat %d", len(s))
	}
	if p := path(d, "adminDashboard", "statusParts").([]any); len(p) != 5 || p[0].(map[string]any)["label"] != "Disetujui" {
		t.Fatalf("urutan status tetap: %v", p)
	}
	// rentang tak dikenal → 30
	d, _, _ = e.gql(admin, q, map[string]any{"r": 12})
	if path(d, "adminDashboard", "days") != float64(30) {
		t.Fatalf("rentang tak dikenal harus jadi 30: %v", path(d, "adminDashboard", "days"))
	}
	// admin konten hanya mendapat bagian konten
	d, _, _ = e.gql(content, q, map[string]any{"r": 30})
	if path(d, "adminDashboard", "full") != false || path(d, "adminDashboard", "kpi", "residentsTotal") != float64(0) {
		t.Fatalf("admin konten tidak boleh melihat statistik warga: %v", d)
	}
	if path(d, "adminDashboard", "kpi", "upcoming") != float64(1) {
		t.Fatalf("admin konten tetap melihat kegiatan: %v", d)
	}
}

func TestGraphQLAdminUsersCannotDeleteSelf(t *testing.T) {
	e := newEnv(t)
	me := e.staff("admin@desaku.test", enums.RoleSuperAdmin)
	tok := e.token(me)
	if _, code, msg := e.gql(tok, `mutation($id: ID!) { deleteAdminUser(id: $id) { message } }`, map[string]any{"id": strconv.Itoa(me.ID)}); code != "BUSINESS_RULE" || !has(msg, "sendiri") {
		t.Fatalf("hapus diri sendiri: %q %s", code, msg)
	}
	d, code, msg := e.gql(tok, `mutation { createAdminUser(input: {name: "Rizki", email: "rizki@desaku.test", password: "rahasia123", role: CONTENT_ADMIN}) { id role email } }`, nil)
	if code != "" || path(d, "createAdminUser", "role") != "CONTENT_ADMIN" {
		t.Fatalf("buat admin: %s %s", code, msg)
	}
	// peran RESIDENT tidak boleh dibuat lewat jalur ini
	if _, code, _ := e.gql(tok, `mutation { createAdminUser(input: {name: "X", email: "x@desaku.test", password: "rahasia123", role: RESIDENT}) { id } }`, nil); code != "VALIDATION" {
		t.Fatalf("role RESIDENT: %q", code)
	}
	// error internal tidak membocorkan detail & introspeksi aktif di mode non-produksi
	if _, code, _ := e.gql(tok, `{ __schema { queryType { name } } }`, nil); code != "" {
		t.Fatalf("introspeksi: %q", code)
	}
}
