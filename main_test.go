package main

import (
	"encoding/json"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestLinkLifecycle(t *testing.T) {
	s := &Store{Links: map[string]Link{}, Path: filepath.Join(t.TempDir(), "links.json")}
	h := s.handler()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("POST", "/api/links", strings.NewReader(`{"url":"https://example.com"}`)))
	if w.Code != 201 {
		t.Fatal(w.Code)
	}
	var d map[string]string
	json.Unmarshal(w.Body.Bytes(), &d)
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", d["path"], nil))
	if w.Code != 302 || w.Header().Get("Location") != "https://example.com" {
		t.Fatal(w.Code)
	}
	w = httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/api/links/"+d["id"], nil))
	var l Link
	json.Unmarshal(w.Body.Bytes(), &l)
	if l.Clicks != 1 {
		t.Fatal(l)
	}
}
func TestRejectScheme(t *testing.T) {
	s := &Store{}
	w := httptest.NewRecorder()
	s.handler().ServeHTTP(w, httptest.NewRequest("POST", "/api/links", strings.NewReader(`{"url":"javascript:alert(1)"}`)))
	if w.Code != 400 {
		t.Fatal(w.Code)
	}
}

func TestAliasAndDelete(t *testing.T) {
	s := &Store{Links: map[string]Link{}, Path: filepath.Join(t.TempDir(), "links.json")}
	h := s.handler()
	request := func(method, path, body string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
		return w
	}
	body := `{"url":"https://example.com","alias":"demo"}`
	if w := request("POST", "/api/links", body); w.Code != 201 {
		t.Fatal(w.Code, w.Body.String())
	}
	if w := request("POST", "/api/links", body); w.Code != 409 {
		t.Fatal(w.Code)
	}
	if w := request("GET", "/r/demo", ""); w.Code != 302 {
		t.Fatal(w.Code)
	}
	if len(s.Links["demo"].Daily) != 1 {
		t.Fatal("daily metrics missing")
	}
	if w := request("GET", "/api/links", ""); w.Code != 200 || !strings.Contains(w.Body.String(), "demo") {
		t.Fatal(w.Code)
	}
	if w := request("DELETE", "/api/links/demo", ""); w.Code != 204 {
		t.Fatal(w.Code)
	}
	if w := request("GET", "/r/demo", ""); w.Code != 404 {
		t.Fatal(w.Code)
	}
}

func TestEmbeddedDashboardAssets(t *testing.T) {
	h := (&Store{}).handler()
	for _, path := range []string{"/", "/static/css/style.css", "/static/js/app.js"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 200 || w.Body.Len() == 0 {
			t.Fatalf("%s: %d", path, w.Code)
		}
	}
}
