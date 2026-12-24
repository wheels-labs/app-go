package main

import (
	"html/template"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func get(t *testing.T, h http.Handler, method, path string) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(method, path, nil))
	return w
}

func TestPage(t *testing.T) {
	w := get(t, handler(greeting, "abc1234"), http.MethodGet, "/")
	if w.Code != http.StatusOK {
		t.Fatalf("GET /: %d, want 200", w.Code)
	}
	if got := w.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
		t.Errorf("Content-Type: %q", got)
	}
	for _, want := range []string{"<h1>" + template.HTMLEscapeString(greeting) + "</h1>", "<code>abc1234</code>"} {
		if !strings.Contains(w.Body.String(), want) {
			t.Errorf("the page doesn't have %q:\n%s", want, w.Body)
		}
	}
}

func TestGreetingIsNotEmpty(t *testing.T) {
	if strings.TrimSpace(greeting) == "" {
		t.Error("the greeting is empty")
	}
}

func TestPageEscapes(t *testing.T) {
	w := get(t, handler("<script>", "dev"), http.MethodGet, "/")
	if strings.Contains(w.Body.String(), "<script>") {
		t.Errorf("the greeting isn't escaped:\n%s", w.Body)
	}
}

func TestHealth(t *testing.T) {
	w := get(t, handler(greeting, version), http.MethodGet, "/healthz")
	if w.Code != http.StatusOK || w.Body.String() != "ok\n" {
		t.Errorf("GET /healthz: %d %q, want 200 ok", w.Code, w.Body)
	}
}

func TestRefused(t *testing.T) {
	for _, c := range []struct {
		method, path string
		want         int
	}{
		{http.MethodGet, "/nothing", http.StatusNotFound},
		{http.MethodPost, "/", http.StatusMethodNotAllowed},
	} {
		if w := get(t, handler(greeting, version), c.method, c.path); w.Code != c.want {
			t.Errorf("%s %s: %d, want %d", c.method, c.path, w.Code, c.want)
		}
	}
}
