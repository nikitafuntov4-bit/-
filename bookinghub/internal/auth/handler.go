package auth

import (
	"encoding/json"
	"net/http"
	"os"

	"bookinghub/pkg/storage"
)

// Handler — REST для auth. JSON везде. Swagger-аннотации ниже для отчёта.
type Handler struct {
	svc       *Service
	secret    string
	uploadDir string
}

func NewHandler(svc *Service, secret, uploadDir string) *Handler {
	return &Handler{svc: svc, secret: secret, uploadDir: uploadDir}
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

// Register godoc
//
//	@Summary		Регистрация (Никита)
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			body	body		map[string]string	true	"{\"email\",\"password\"}"
//	@Success		201		{object}	map[string]any
//	@Failure		400		{object}	map[string]string
//	@Failure		409		{object}	map[string]string
//	@Router			/api/register [post]
func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.Email == "" || in.Password == "" {
		writeJSON(w, 400, map[string]string{"error": "нужны email и password в JSON"})
		return
	}
	u, err := h.svc.Register(in.Email, in.Password)
	if err != nil {
		writeJSON(w, 409, map[string]string{"error": err.Error()})
		return
	}
	storage.AppendLog(h.uploadDir+"/../app.log", "register "+u.Email)
	tok, _ := MakeToken(u, h.secret)
	writeJSON(w, 201, map[string]any{"user": u, "token": tok})
}

// Login godoc
//
//	@Summary		Логин (Никита)
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			body	body		map[string]string	true	"{\"email\",\"password\"}"
//	@Success		200		{object}	map[string]any
//	@Failure		401		{object}	map[string]string
//	@Router			/api/login [post]
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeJSON(w, 400, map[string]string{"error": "bad json"})
		return
	}
	u, err := h.svc.Login(in.Email, in.Password)
	if err != nil {
		writeJSON(w, 401, map[string]string{"error": err.Error()})
		return
	}
	storage.AppendLog(h.uploadDir+"/../app.log", "login "+u.Email)
	tok, _ := MakeToken(u, h.secret)
	writeJSON(w, 200, map[string]any{"user": u, "token": tok})
}

// Me godoc
//
//	@Summary		Мой профиль (Никита)
//	@Tags			auth
//	@Produce		json
//	@Security		Bearer
//	@Success		200	{object}	map[string]any
//	@Failure		401	{object}	map[string]string
//	@Router			/api/me [get]
func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	email := r.Header.Get("X-User-Email")
	u, ok := h.svc.GetByEmail(email)
	if !ok {
		writeJSON(w, 404, map[string]string{"error": "нет профиля"})
		return
	}
	writeJSON(w, 200, u)
}

// Avatar godoc
//
//	@Summary		Загрузка аватара, работа с файлами (Никита)
//	@Tags			auth
//	@Accept			multipart/form-data
//	@Produce		json
//	@Security		Bearer
//	@Param			file	formData	file	true	"картинка"
//	@Success		200		{object}	map[string]string
//	@Router			/api/me/avatar [post]
func (h *Handler) Avatar(w http.ResponseWriter, r *http.Request) {
	email := r.Header.Get("X-User-Email")
	if err := r.ParseMultipartForm(5 << 20); err != nil {
		writeJSON(w, 400, map[string]string{"error": "нужен multipart с полем file"})
		return
	}
	f, hdr, err := r.FormFile("file")
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": "приложите file"})
		return
	}
	defer f.Close()
	path, err := storage.SaveFile(h.uploadDir+"/avatars", hdr.Filename, f)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	h.svc.SetAvatar(email, path)
	writeJSON(w, 200, map[string]string{"avatar_path": path})
}

// GET /api/me/export — экспорт профиля в JSON (тема JSON)
func (h *Handler) Export(w http.ResponseWriter, r *http.Request) {
	h.Me(w, r)
}

// POST /api/me/import — импорт профиля из JSON
func (h *Handler) Import(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email string `json:"email"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.Email == "" {
		writeJSON(w, 400, map[string]string{"error": "нужен {\"email\": ...}"})
		return
	}
	// Демо: просто эхо. TODO(A): создать/обновить профиль из JSON.
	writeJSON(w, 200, map[string]string{"imported": in.Email, "mode": os.Getenv("PORT")})
}
