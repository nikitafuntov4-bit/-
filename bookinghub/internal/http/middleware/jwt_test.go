package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"bookinghub/internal/auth"
	"bookinghub/internal/http/middleware"
)

func ok() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
	})
}

func TestJWT(t *testing.T) {
	open := map[string]bool{"/api/register": true}
	h := middleware.JWT("test-secret", open)

	// открытая ручка без токена — 200
	r := httptest.NewRequest("POST", "/api/register", nil)
	w := httptest.NewRecorder()
	h(ok()).ServeHTTP(w, r)
	if w.Code != 200 {
		t.Fatal("open route:", w.Code)
	}

	// закрытая без токена — 401
	r = httptest.NewRequest("POST", "/api/bookings", nil)
	w = httptest.NewRecorder()
	h(ok()).ServeHTTP(w, r)
	if w.Code != 401 {
		t.Fatal("want 401, got", w.Code)
	}

	// закрытая с валидным токеном — 200
	tok, _ := auth.MakeToken(auth.User{ID: 7, Email: "m@mail.ru"}, "test-secret")
	r = httptest.NewRequest("POST", "/api/bookings", nil)
	r.Header.Set("Authorization", "Bearer "+tok)
	w = httptest.NewRecorder()
	h(ok()).ServeHTTP(w, r)
	if w.Code != 200 {
		t.Fatal("valid token:", w.Code)
	}
	if got := r.Header.Get("X-User-Email"); got != "m@mail.ru" {
		t.Fatal("email не прокинут:", got)
	}
}
