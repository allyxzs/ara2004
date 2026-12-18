package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestHealthAndDemo(t *testing.T) {
	for _, path := range []string{"/api/health", "/api/demo", "/"} {
		rec := httptest.NewRecorder()
		handler().ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		if rec.Code != 200 {
			t.Fatalf("%s -> %d", path, rec.Code)
		}
		if path == "/api/health" && !strings.Contains(rec.Body.String(), `"agente":"ara2004"`) {
			t.Fatalf("health body %s", rec.Body.String())
		}
	}
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest("POST", "/api/board", strings.NewReader(`{}`)))
	if rec.Code != 200 {
		t.Fatalf("POST /api/board -> %d", rec.Code)
	}
}

func TestTrilingual(t *testing.T) {
	for _, want := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "localStorage"} {
		if !strings.Contains(pageHTML, want) {
			t.Fatalf("page missing %s", want)
		}
	}
	re := regexp.MustCompile(`(?s)const I18N = (\{.*\});\nconst FIELDS`)
	m := re.FindStringSubmatch(pageHTML)
	if m == nil {
		t.Fatal("I18N not found")
	}
	var dict map[string]map[string]string
	if err := json.Unmarshal([]byte(m[1]), &dict); err != nil {
		t.Fatal(err)
	}
	for _, lang := range []string{"pt", "es"} {
		if len(dict[lang]) != len(dict["en"]) {
			t.Fatalf("%s has %d keys, en has %d", lang, len(dict[lang]), len(dict["en"]))
		}
		for k := range dict["en"] {
			if _, ok := dict[lang][k]; !ok {
				t.Fatalf("%s missing key %s", lang, k)
			}
		}
	}
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, link := range []string{"README.pt-BR.md", "README.es.md"} {
			if !strings.Contains(string(b), link) {
				t.Fatalf("%s does not link %s", f, link)
			}
		}
	}
	_ = http.MethodGet
}
