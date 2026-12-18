package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestHealthAndDemo(t *testing.T) {
	for path, want := range map[string]string{
		"/api/health": `"agente":"ara1828"`,
		"/api/demo":   `"total":53.4`,
	} {
		rec := httptest.NewRecorder()
		handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != 200 || !strings.Contains(rec.Body.String(), want) {
			t.Fatalf("%s -> %d %s", path, rec.Code, rec.Body.String())
		}
	}
	rec := httptest.NewRecorder()
	handler().ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/plan",
		strings.NewReader(`{"people":6,"mode":"bus"}`)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"umbrellas":2`) {
		t.Fatalf("post -> %d %s", rec.Code, rec.Body.String())
	}
}

func TestTrilingual(t *testing.T) {
	var dicts map[string]map[string]string
	if err := json.Unmarshal([]byte(i18nJSON), &dicts); err != nil {
		t.Fatal(err)
	}
	en := dicts["en"]
	for _, lang := range []string{"pt", "es"} {
		if len(dicts[lang]) != len(en) {
			t.Fatalf("%s has %d keys, en %d", lang, len(dicts[lang]), len(en))
		}
		for k := range en {
			if _, ok := dicts[lang][k]; !ok {
				t.Fatalf("%s missing %s", lang, k)
			}
		}
	}
	page := paginaHTML()
	for _, marker := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`,
		"localStorage", "umb", "hours"} {
		if !strings.Contains(page, marker) {
			t.Fatalf("page missing %s", marker)
		}
	}
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		data, err := os.ReadFile(f)
		if err != nil || !strings.Contains(string(data), "README.pt-BR.md") ||
			!strings.Contains(string(data), "README.es.md") {
			t.Fatalf("readme %s: %v", f, err)
		}
	}
}
