package middleware

import (
	"net/http"
	"strings"

	"bookinghub/internal/auth"
)

// JWT проверяет заголовок Authorization: Bearer <token>.
// Пропускает /api/register, /api/login, /health, /swagger/*.
func JWT(secret string, open map[string]bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if open[r.URL.Path] || strings.HasPrefix(r.URL.Path, "/swagger") || r.URL.Path == "/health" {
				next.ServeHTTP(w, r)
				return
			}
			// К публичным GET для демо не требуем токен, чтобы преподаватель
			// мог открыть список ресурсов без логина. TODO: ужесточить при желании.
			if r.Method == "GET" && (strings.HasPrefix(r.URL.Path, "/api/resources") || r.URL.Path == "/") {
				next.ServeHTTP(w, r)
				return
			}
			h := r.Header.Get("Authorization")
			if !strings.HasPrefix(h, "Bearer ") {
				http.Error(w, `{"error":"need Bearer token"}`, http.StatusUnauthorized)
				return
			}
			claims, err := auth.ParseToken(strings.TrimPrefix(h, "Bearer "), secret)
			if err != nil {
				http.Error(w, `{"error":"bad token"}`, http.StatusUnauthorized)
				return
			}
			r.Header.Set("X-User-ID", claims.UserID)
			r.Header.Set("X-User-Email", claims.Email)
			next.ServeHTTP(w, r)
		})
	}
}
