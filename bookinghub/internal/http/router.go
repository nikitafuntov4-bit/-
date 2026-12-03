package http

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	httpSwagger "github.com/swaggo/http-swagger"

	_ "bookinghub/docs" // сгенерировано swag init — полный Swagger UI

	"bookinghub/internal/auth"
	"bookinghub/internal/bookings"
	"bookinghub/internal/notifier"
	"bookinghub/internal/reminder"
	"bookinghub/internal/resources"
	"bookinghub/internal/http/middleware"
)

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func NewRouter(
	secret, uploadDir string,
	authH *auth.Handler,
	resH *resources.Handler,
	bookH *bookings.Handler,
	rem *reminder.Service,
	hub *notifier.Hub,
) http.Handler {
	r := chi.NewRouter()

	open := map[string]bool{
		"/api/register": true, "/api/login": true,
		"/api/schedule/export": true, "/api/schedule/export.json": true,
	}
	r.Use(middleware.JWT(secret, open))

	r.Get("/", func(w http.ResponseWriter, req *http.Request) {
		writeJSON(w, 200, map[string]string{"service": "bookinghub", "swagger": "/swagger/"})
	})
	r.Get("/health", func(w http.ResponseWriter, req *http.Request) {
		writeJSON(w, 200, map[string]string{"status": "ok"})
	})

	r.Post("/api/register", authH.Register)
	r.Post("/api/login", authH.Login)
	r.Get("/api/me", authH.Me)
	r.Post("/api/me/avatar", authH.Avatar)
	r.Get("/api/me/export", authH.Export)
	r.Post("/api/me/import", authH.Import)

	r.Get("/api/resources", resH.List)
	r.Post("/api/resources", resH.Create)
	r.Post("/api/resources/{id}/photo", resH.Photo)

	r.Post("/api/bookings", bookH.Create)
	r.Get("/api/bookings", bookH.List)
	r.Post("/api/bookings/{id}/cancel", bookH.Cancel)
	r.Get("/api/schedule/export", bookH.ExportDay)
	r.Get("/api/schedule/export.json", bookH.ExportJSON)
	r.Post("/api/schedule/import", bookH.ImportJSON)

	r.Get("/api/notifications", func(w http.ResponseWriter, req *http.Request) {
		writeJSON(w, 200, rem.List())
	})
	r.Get("/api/notifications/export.txt", func(w http.ResponseWriter, req *http.Request) {
		path, err := rem.ExportHistory()
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]string{"file": path})
	})

	// Полный Swagger UI (сгенерирован swag init). Захар показывает на защите.
	r.Get("/swagger/*", httpSwagger.WrapHandler)
	r.Get("/swagger.yaml", func(w http.ResponseWriter, req *http.Request) {
		http.ServeFile(w, req, "docs/swagger.yaml")
	})

	return r
}
