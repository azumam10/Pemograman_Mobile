package tests

import (
	"desaku/app/support"
	"net/http"
	"strconv"
	"testing"
	"time"

	"desaku/app/enums"
	"desaku/app/models"
	"desaku/app/services"
)

func idv(id int) map[string]any { return map[string]any{"id": strconv.Itoa(id)} }

func TestAdminPenuhBukanSuperAdminTidakBisaKelolaPengguna(t *testing.T) {
	e := newEnv(t)
	admin := e.token(e.staff("a@x.id", enums.RoleAdmin))
	target := e.staff("t@x.id", enums.RoleContentAdmin)
	for name, q := range map[string]string{
		"users":      `{ users { pageInfo { total } } }`,
		"adminUsers": `{ adminUsers { id } }`,
		"systemInfo": `{ systemInfo { appEnv } }`,
		"update":     `mutation { updateUser(id: "` + strconv.Itoa(target.ID) + `", input:{name:"X",email:"x@x.id",role:ADMIN}) { id } }`,
		"disable":    `mutation { setUserDisabled(id: "` + strconv.Itoa(target.ID) + `", disabled:true) { id } }`,
		"reset":      `mutation { resetUserPassword(id: "` + strconv.Itoa(target.ID) + `", password:"rahasia999") { message } }`,
		"create":     `mutation { createAdminUser(input:{name:"X",email:"y@x.id",password:"rahasia123",role:SUPER_ADMIN}) { id } }`,
	} {
		if _, code, _ := e.gql(admin, q, nil); code != "FORBIDDEN" {
			t.Errorf("%s: admin biasa harus FORBIDDEN, dapat %q", name, code)
		}
	}
	// tetapi hak admin penuh lain tetap ada
	if _, code, _ := e.gql(admin, `{ residents { pageInfo { total } } }`, nil); code != "" {
		t.Errorf("admin penuh tetap boleh residents: %q", code)
	}
}

func TestSuperAdminMewarisiHakAdminPenuh(t *testing.T) {
	e := newEnv(t)
	sup := e.token(e.staff("s@x.id", enums.RoleSuperAdmin))
	d, code, _ := e.gql(sup, `{ residents { pageInfo { total } } adminApplications { pageInfo { total } } activityLogs { pageInfo { total } } adminDashboard { full } }`, nil)
	if code != "" || path(d, "adminDashboard", "full") != true {
		t.Fatalf("super admin harus punya semua hak admin penuh: %v %q", d, code)
	}
}

func TestUbahPeranMencabutSesiDanTidakBisaUbahDiriSendiri(t *testing.T) {
	e := newEnv(t)
	sup := e.staff("s@x.id", enums.RoleSuperAdmin)
	supTok := e.token(sup)
	target := e.staff("t@x.id", enums.RoleAdmin)
	targetTok := e.token(target)

	if _, code, _ := e.gql(targetTok, `{ residents { pageInfo { total } } }`, nil); code != "" {
		t.Fatalf("sebelum diubah admin boleh: %q", code)
	}
	d, code, msg := e.gql(supTok, `mutation($id:ID!){ updateUser(id:$id, input:{name:"Dewi", email:"dewi@x.id", role:CONTENT_ADMIN}) { name role email } }`, idv(target.ID))
	if code != "" || path(d, "updateUser", "role") != "CONTENT_ADMIN" {
		t.Fatalf("ubah peran: %v %s %s", d, code, msg)
	}
	// sesi lama dicabut: hak lama tidak terbawa
	if _, code, _ := e.gql(targetTok, `{ me { id } }`, nil); code != "UNAUTHENTICATED" {
		t.Fatalf("token lama harus dicabut setelah peran berubah, dapat %q", code)
	}
	// ubah diri sendiri ditolak
	if _, code, msg := e.gql(supTok, `mutation($id:ID!){ updateUser(id:$id, input:{name:"S", email:"s@x.id", role:ADMIN}) { id } }`, idv(sup.ID)); code != "BUSINESS_RULE" {
		t.Fatalf("ubah peran sendiri: %q %s", code, msg)
	}
	// email ganda ditolak
	if _, code, _ := e.gql(supTok, `mutation($id:ID!){ updateUser(id:$id, input:{name:"D", email:"s@x.id", role:ADMIN}) { id } }`, idv(target.ID)); code != "VALIDATION" {
		t.Fatalf("email ganda: %q", code)
	}
}

func TestNonaktifkanAkunMencabutSesiDanBlokirLogin(t *testing.T) {
	e := newEnv(t)
	sup := e.staff("s@x.id", enums.RoleSuperAdmin)
	supTok := e.token(sup)
	staff := e.staff("t@x.id", enums.RoleAdmin)
	tok := e.token(staff)

	if _, code, _ := e.gql(supTok, `mutation($id:ID!){ setUserDisabled(id:$id, disabled:true) { isDisabled } }`, idv(staff.ID)); code != "" {
		t.Fatal("nonaktifkan gagal")
	}
	if _, code, _ := e.gql(tok, `{ me { id } }`, nil); code != "UNAUTHENTICATED" {
		t.Fatalf("token akun nonaktif harus ditolak: %q", code)
	}
	if _, code, msg := e.gql("", `mutation { adminLogin(email:"t@x.id", password:"rahasia123") { token } }`, nil); code != "BUSINESS_RULE" || !has(msg, "dinonaktifkan") {
		t.Fatalf("login akun nonaktif: %q %s", code, msg)
	}
	// diri sendiri tidak boleh
	if _, code, _ := e.gql(supTok, `mutation($id:ID!){ setUserDisabled(id:$id, disabled:true) { id } }`, idv(sup.ID)); code != "BUSINESS_RULE" {
		t.Fatalf("nonaktifkan diri sendiri: %q", code)
	}
	// aktifkan kembali
	e.gql(supTok, `mutation($id:ID!){ setUserDisabled(id:$id, disabled:false) { id } }`, idv(staff.ID))
	if _, code, _ := e.gql("", `mutation { adminLogin(email:"t@x.id", password:"rahasia123") { token } }`, nil); code != "" {
		t.Fatalf("setelah diaktifkan harus bisa masuk: %q", code)
	}
}

func TestWargaDapatDinonaktifkanTetapTidakDihapusAtauDiubahPeran(t *testing.T) {
	e := newEnv(t)
	supTok := e.token(e.staff("s@x.id", enums.RoleSuperAdmin))
	w := e.resident("Siti", "3603010101900061", "81234567801", enums.VerificationVerified)
	wTok := e.token(w)

	if _, code, _ := e.gql(supTok, `mutation($id:ID!){ setUserDisabled(id:$id, disabled:true) { id } }`, idv(w.ID)); code != "" {
		t.Fatal("warga harus bisa dinonaktifkan")
	}
	r := e.do("GET", "/api/v1/me", wTok, nil)
	if r.Status != 401 {
		t.Fatalf("warga nonaktif harus 401 di REST, dapat %d", r.Status)
	}
	if _, code, _ := e.gql(supTok, `mutation($id:ID!){ updateUser(id:$id, input:{name:"S", email:"s@y.id", role:ADMIN}) { id } }`, idv(w.ID)); code != "BUSINESS_RULE" {
		t.Fatalf("warga tidak boleh dijadikan pegawai: %q", code)
	}
	if _, code, _ := e.gql(supTok, `mutation($id:ID!){ deleteAdminUser(id:$id) { message } }`, idv(w.ID)); code != "NOT_FOUND" {
		t.Fatalf("warga tidak boleh dihapus lewat jalur pegawai: %q", code)
	}
	// login warga nonaktif
	r = e.do("POST", "/api/v1/auth/login", "", map[string]any{"identifier": "3603010101900061", "password": "demo1234"})
	if r.Status != 403 {
		t.Fatalf("login warga nonaktif harus 403: %d %s", r.Status, r.Raw)
	}
}

func TestResetSandiMencabutSesi(t *testing.T) {
	e := newEnv(t)
	supTok := e.token(e.staff("s@x.id", enums.RoleSuperAdmin))
	staff := e.staff("t@x.id", enums.RoleContentAdmin)
	tok := e.token(staff)
	if _, code, _ := e.gql(supTok, `mutation($id:ID!){ resetUserPassword(id:$id, password:"pendek") { message } }`, idv(staff.ID)); code != "VALIDATION" {
		t.Fatalf("sandi pendek harus ditolak: %q", code)
	}
	if _, code, _ := e.gql(supTok, `mutation($id:ID!){ resetUserPassword(id:$id, password:"sandibaru123") { message } }`, idv(staff.ID)); code != "" {
		t.Fatal("reset gagal")
	}
	if _, code, _ := e.gql(tok, `{ me { id } }`, nil); code != "UNAUTHENTICATED" {
		t.Fatalf("sesi lama harus dicabut: %q", code)
	}
	if _, code, _ := e.gql("", `mutation { adminLogin(email:"t@x.id", password:"sandibaru123") { token } }`, nil); code != "" {
		t.Fatalf("sandi baru harus berlaku: %q", code)
	}
	if _, code, _ := e.gql("", `mutation { adminLogin(email:"t@x.id", password:"rahasia123") { token } }`, nil); code == "" {
		t.Fatal("sandi lama tidak boleh berlaku")
	}
}

func TestSelaluSisaSatuSuperAdminAktif(t *testing.T) {
	e := newEnv(t)
	only := e.staff("s@x.id", enums.RoleSuperAdmin)
	notSuper := &models.User{ID: 99999, Role: enums.RoleAdmin} // pelaku fiktif (pagar pengaman tingkat service)
	if _, err := e.svc.Admins.SetDisabled(notSuper, only.ID, true); err == nil {
		t.Fatal("tidak boleh menonaktifkan satu-satunya Super Admin")
	}
	if _, err := e.svc.Admins.Update(notSuper, only.ID, services.UserUpdate{Name: "S", Email: "s@x.id", Role: enums.RoleAdmin}); err == nil {
		t.Fatal("tidak boleh menurunkan satu-satunya Super Admin")
	}
	if err := e.svc.Admins.Delete(notSuper, only.ID); err == nil {
		t.Fatal("tidak boleh menghapus satu-satunya Super Admin")
	}
	// dengan Super Admin kedua, hal yang sama diperbolehkan
	second := e.staff("s2@x.id", enums.RoleSuperAdmin)
	if _, err := e.svc.Admins.SetDisabled(notSuper, second.ID, true); err != nil {
		t.Fatalf("ada Super Admin lain, harus boleh: %v", err)
	}
}

func TestDaftarPenggunaFilterDanSystemInfo(t *testing.T) {
	e := newEnv(t)
	supTok := e.token(e.staff("s@x.id", enums.RoleSuperAdmin))
	e.staff("k@x.id", enums.RoleContentAdmin)
	w := e.resident("Siti Aminah", "3603010101900071", "81234567802", enums.VerificationVerified)
	e.svc.Admins.SetDisabled(&models.User{ID: 99999, Role: enums.RoleSuperAdmin}, w.ID, true)

	d, code, _ := e.gql(supTok, `{ users(role: RESIDENT) { items { name isDisabled } pageInfo { total } } }`, nil)
	if code != "" || path(d, "users", "pageInfo", "total") != float64(1) {
		t.Fatalf("filter peran: %v %q", d, code)
	}
	d, _, _ = e.gql(supTok, `{ users(status: "disabled") { pageInfo { total } } }`, nil)
	if path(d, "users", "pageInfo", "total") != float64(1) {
		t.Fatalf("filter nonaktif: %v", d)
	}
	d, _, _ = e.gql(supTok, `{ users(query: "aminah") { items { name } } }`, nil)
	if raw := toJSON(d); !has(raw, "Siti Aminah") {
		t.Fatalf("pencarian nama: %s", raw)
	}
	d, code, _ = e.gql(supTok, `{ systemInfo { appEnv goVersion dbDriver uptimeSeconds counts { label value } deliveryStats { channel status count } } }`, nil)
	if code != "" || path(d, "systemInfo", "appEnv") != "testing" {
		t.Fatalf("systemInfo: %v %q", d, code)
	}
	if raw := toJSON(d); has(raw, "kunci") || has(raw, "password") {
		t.Fatalf("systemInfo tidak boleh memuat rahasia: %s", raw)
	}
}

// Bug yang ditemukan saat membuat panel: admin harus bisa membuka dokumen pemohon.
func TestAdminBisaMembukaDokumenPemohonTapiAdminKontenTidak(t *testing.T) {
	e := newEnv(t)
	w := e.resident("W", "3603010101900081", "81234567803", enums.VerificationVerified)
	p := e.program("BLT", true)
	r := e.send(e.multipartReq("POST", "/api/v1/aid-programs/"+strconv.Itoa(p.ID)+"/applications", e.token(w), submitFields(), twoDocs()))
	if r.Status != 201 {
		t.Fatalf("kirim: %d %s", r.Status, r.Raw)
	}
	app := r.Body["application"].(map[string]any)
	docID := int(app["documents"].([]any)[0].(map[string]any)["id"].(float64))
	dl := "/api/v1/applications/" + strconv.Itoa(int(app["id"].(float64))) + "/documents/" + strconv.Itoa(docID)

	for _, role := range []enums.UserRole{enums.RoleAdmin, enums.RoleSuperAdmin} {
		if r := e.do("GET", dl, e.token(e.staff(string(role)+"@x.id", role)), nil); r.Status != http.StatusOK {
			t.Errorf("%s harus bisa membuka dokumen: %d", role, r.Status)
		}
	}
	if r := e.do("GET", dl, e.token(e.staff("k@x.id", enums.RoleContentAdmin)), nil); r.Status != 404 {
		t.Errorf("admin konten tidak boleh membuka dokumen warga: %d", r.Status)
	}
	// dokumen harus cocok dengan pengajuan yang disebut (tidak bisa menebak id dokumen lintas pengajuan)
	if r := e.do("GET", "/api/v1/applications/9999/documents/"+strconv.Itoa(docID), e.token(e.staff("a2@x.id", enums.RoleAdmin)), nil); r.Status != 404 {
		t.Errorf("id pengajuan tidak cocok harus 404: %d", r.Status)
	}
}

func TestDaftarPenggunaMenaruhPegawaiDiAtasWarga(t *testing.T) {
	e := newEnv(t)
	sup := e.token(e.staff("s@x.id", enums.RoleSuperAdmin))
	for i := 0; i < 20; i++ { // banyak warga bernama berawalan "A" agar pegawai tergeser bila urutan hanya alfabet
		e.resident("Aaa Warga "+strconv.Itoa(i), "36030101019001"+strconv.Itoa(10+i), "8123400"+strconv.Itoa(1000+i), enums.VerificationVerified)
	}
	e.staff("k@x.id", enums.RoleContentAdmin)
	d, _, _ := e.gql(sup, `{ users(perPage: 2) { items { role } } }`, nil)
	raw := toJSON(d)
	if !has(raw, "SUPER_ADMIN") || !has(raw, "CONTENT_ADMIN") || has(raw, "RESIDENT") {
		t.Fatalf("2 pertama harus pegawai: %s", raw)
	}
}

func TestDashboardBeritaTerbaruTerisiUntukSemuaPeran(t *testing.T) {
	e := newEnv(t)
	admin := e.staff("a@x.id", enums.RoleAdmin)
	if _, err := e.svc.News.Create(admin, services.NewsInput{Title: "Kabar", Body: "isi", Category: enums.NewsBerita, PublishedAt: support.Now().Add(-time.Hour)}); err != nil {
		t.Fatal(err)
	}
	for _, role := range []enums.UserRole{enums.RoleSuperAdmin, enums.RoleAdmin, enums.RoleContentAdmin} {
		tok := e.token(e.staff(string(role)+"@y.id", role))
		d, code, _ := e.gql(tok, `{ adminDashboard { latestNews { title } } }`, nil)
		if code != "" || !has(toJSON(d), "Kabar") {
			t.Errorf("%s: berita terbaru harus terisi: %v %q", role, d, code)
		}
	}
}
