package resources

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"bookinghub/pkg/storage"
)

type Handler struct {
	svc       *Service
	uploadDir string
}

func NewHandler(svc *Service, uploadDir string) *Handler {
	return &Handler{svc: svc, uploadDir: uploadDir}
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

// List godoc
//
//	@Summary		Список ресурсов (Родион)
//	@Tags			resources
//	@Produce		json
//	@Success		200	{array}		resources.Resource
//	@Router			/api/resources [get]
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, h.svc.List())
}

// Create godoc
//
//	@Summary		Создать ресурс (Родион)
//	@Tags			resources
//	@Accept			json
//	@Produce		json
//	@Security		Bearer
//	@Param			body	body		map[string]any	true	"{\"title\",\"capacity\",\"description\"}"
//	@Success		201		{object}	resources.Resource
//	@Router			/api/resources [post]
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Title       string `json:"title"`
		Capacity    int    `json:"capacity"`
		Description string `json:"description"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil || in.Title == "" {
		writeJSON(w, 400, map[string]string{"error": "нужен JSON {title, capacity}"})
		return
	}
	writeJSON(w, 201, h.svc.Create(in.Title, in.Capacity, in.Description))
}

// POST /api/resources/{id}/photo — файл
func (h *Handler) Photo(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(strings.TrimPrefix(r.URL.Path, "/api/resources/"), 10, 64)
	// путь вида /api/resources/1/photo — вытаскиваем id грубо
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/resources/"), "/")
	if len(parts) > 0 {
		id, _ = strconv.ParseInt(parts[0], 10, 64)
	}
	if err := r.ParseMultipartForm(5 << 20); err != nil {
		writeJSON(w, 400, map[string]string{"error": "multipart file"})
		return
	}
	f, hdr, err := r.FormFile("file")
	if err != nil {
		writeJSON(w, 400, map[string]string{"error": "приложите file"})
		return
	}
	defer f.Close()
	path, err := storage.SaveFile(h.uploadDir+"/resources", hdr.Filename, f)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	if err := h.svc.SetPhoto(id, path); err != nil {
		writeJSON(w, 404, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]string{"photo_path": path})
}
