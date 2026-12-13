package gui

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"app-go/internal/config"
)

func TestPageIncludesLoginAndOperations(t *testing.T) {
	g := New(config.Config{AuthURL: "http://127.0.0.1:8000"})
	r := httptest.NewRequest(http.MethodGet, "/app", nil)
	w := httptest.NewRecorder()
	g.Handler().ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d", w.Code)
	}
	page := w.Body.String()
	for _, expected := range []string{`type="password"`, "Bandeja de entrada", "Enviar correo", "Correos enviados", "Cerrar sesión"} {
		if !strings.Contains(page, expected) {
			t.Errorf("la interfaz no contiene %q", expected)
		}
	}
}

func TestAuthProxiesToFastAPI(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/login" {
			t.Errorf("path = %s", r.URL.Path)
		}
		if r.Method != http.MethodPost {
			t.Errorf("method = %s", r.Method)
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"challenge_id":"test-challenge"}`)
	}))
	defer upstream.Close()
	g := New(config.Config{AuthURL: upstream.URL})
	r := httptest.NewRequest(http.MethodPost, "/ui/auth/login", strings.NewReader(`{"email":"test@example.com","password":"not-real"}`))
	w := httptest.NewRecorder()
	g.Handler().ServeHTTP(w, r)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "test-challenge") {
		t.Fatalf("unexpected response: %s", w.Body.String())
	}
}
