package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"sort"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder(); handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"agente":"ara1732"`) { t.Fatal(rec.Body.String()) }
}
func TestDemoAPI(t *testing.T) {
	rec := httptest.NewRecorder(); handler().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	var v map[string]any; if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil { t.Fatal(err) }
	if v["score"] == nil || v["chips"] == nil { t.Fatal(v) }
}
func TestPostAPI(t *testing.T) {
	req := httptest.NewRequest("POST", "/api/plan", strings.NewReader(`{}`))
	rec := httptest.NewRecorder(); handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK { t.Fatal(rec.Code) }
}
func keysOf(seg string) []string {
	re := regexp.MustCompile(`"([a-z0-9_]+)":`)
	seen := map[string]bool{}; out := []string{}
	for _, m := range re.FindAllStringSubmatch(seg, -1) { if !seen[m[1]] { seen[m[1]] = true; out = append(out, m[1]) } }
	sort.Strings(out); return out
}
func TestPageTrilingual(t *testing.T) {
	if !strings.Contains(paginaHTML, "localStorage") || !strings.Contains(paginaHTML, "ara1732-lang") { t.Fatal("selector") }
	en := strings.Split(strings.Split(paginaHTML, `"en": {`)[1], `}, "pt"`)[0]
	pt := strings.Split(strings.Split(paginaHTML, `"pt": {`)[1], `}, "es"`)[0]
	es := strings.Split(strings.Split(paginaHTML, `"es": {`)[1], `}};`)[0]
	if strings.Join(keysOf(en), ",") != strings.Join(keysOf(pt), ",") { t.Fatal("en/pt keys") }
	if strings.Join(keysOf(en), ",") != strings.Join(keysOf(es), ",") { t.Fatal("en/es keys") }
	if len(keysOf(en)) < 20 { t.Fatal("too few keys") }
}
func TestReadmes(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		b, err := os.ReadFile(f); if err != nil { t.Fatal(err) }
		if !strings.Contains(string(b), "README.pt-BR.md") || !strings.Contains(string(b), "assets/demo.gif") { t.Fatal(f) }
	}
}
