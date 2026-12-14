package tests

import (
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"testing"

	"desaku/app/enums"
	"desaku/app/graphql/generated"

	"github.com/vektah/gqlparser/v2"
	"github.com/vektah/gqlparser/v2/ast"
)

func TestPanelAdminDilayaniDenganCSPKetat(t *testing.T) {
	e := newEnv(t)
	res, err := http.Get(e.srv.URL + "/admin/")
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	if res.StatusCode != 200 || !strings.Contains(string(body), "app.js") {
		t.Fatalf("panel tidak tampil: %d", res.StatusCode)
	}
	csp := res.Header.Get("Content-Security-Policy")
	if !strings.Contains(csp, "script-src 'self'") || strings.Contains(csp, "unsafe-inline") || strings.Contains(csp, "unsafe-eval") {
		t.Fatalf("CSP harus melarang skrip inline/eval: %q", csp)
	}
	js, _ := http.Get(e.srv.URL + "/admin/app.js")
	if js.StatusCode != 200 {
		t.Fatalf("app.js: %d", js.StatusCode)
	}
	noRedirect := http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	r2, _ := noRedirect.Get(e.srv.URL + "/admin")
	if r2.StatusCode != 301 || r2.Header.Get("Location") != "/admin/" {
		t.Fatalf("/admin harus dialihkan ke /admin/: %d", r2.StatusCode)
	}
}

// Setiap query/mutasi yang ditulis di app.js harus valid terhadap skema GraphQL sungguhan.
// Mencegah panel rusak diam-diam ketika skema berubah.
func TestSemuaQueryPanelValidTerhadapSkema(t *testing.T) {
	src, err := os.ReadFile("../web/admin/app.js")
	if err != nil {
		t.Fatal(err)
	}
	schema := generated.NewExecutableSchema(generated.Config{}).Schema()
	re := regexp.MustCompile("(?s)(?:gql\\(\\s*|const (?:q|upd|crt) = )(?:'([^']*)'|`([^`]*)`)")
	matches := re.FindAllStringSubmatch(string(src), -1)
	if len(matches) < 30 {
		t.Fatalf("hanya %d query ditemukan; pola ekstraksi mungkin rusak", len(matches))
	}
	for _, m := range matches {
		q := m[1] + m[2]
		if _, errs := gqlparser.LoadQuery(schema, q); len(errs) > 0 {
			t.Errorf("query panel tidak valid: %v\n%s", errs, q)
		}
	}
	_ = ast.Query
}

// Admin konten (FR-27) tidak boleh mengakses fitur khusus admin penuh lewat API yang dipakai panel.
func TestAdminKontenTidakBisaMembukaFiturAdminPenuh(t *testing.T) {
	e := newEnv(t)
	tok := e.token(e.staff("k@x.id", enums.RoleContentAdmin))
	for _, q := range []string{`{ residents { pageInfo { total } } }`, `{ adminApplications { pageInfo { total } } }`, `{ activityLogs { pageInfo { total } } }`, `{ adminUsers { id } }`} {
		if _, code, _ := e.gql(tok, q, nil); code != "FORBIDDEN" {
			t.Errorf("%s harus FORBIDDEN untuk admin konten, dapat %q", q, code)
		}
	}
	if _, code, _ := e.gql(tok, `{ adminActivities { pageInfo { total } } adminNews { pageInfo { total } } }`, nil); code != "" {
		t.Errorf("admin konten harus bisa kegiatan & berita: %q", code)
	}
}
