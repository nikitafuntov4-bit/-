package bookings

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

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

// Create godoc
//
//	@Summary		Забронировать слот с проверкой пересечений (Родион)
//	@Tags			bookings
//	@Accept			json
//	@Produce		json
//	@Security		Bearer
//	@Param			body	body		map[string]any	true	"{\"resource_id\":1,\"start\":\"2026-12-10T10:00:00Z\",\"end\":\"2026-12-10T11:00:00Z\"}"
//	@Success		201		{object}	map[string]any
//	@Failure		409		{object}	map[string]string
//	@Router			/api/bookings [post]
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ResourceID int64  `json:"resource_id"`
		Start      string `json:"start"`
		End        string `json:"end"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeJSON(w, 400, map[string]string{"error": "нужен JSON {resource_id,start,end}"})
		return
	}
	st, err1 := time.Parse(time.RFC3339, in.Start)
	en, err2 := time.Parse(time.RFC3339, in.End)
	if err1 != nil || err2 != nil {
		writeJSON(w, 400, map[string]string{"error": "даты в формате RFC3339, напр. 2026-12-10T10:00:00Z"})
		return
	}
	bk, err := h.svc.Create(in.ResourceID, r.Header.Get("X-User-Email"), st, en)
	if err != nil {
		writeJSON(w, 409, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 201, bk)
}

// List godoc
//
//	@Summary		Список броней (?mine=1 — свои) (Родион)
//	@Tags			bookings
//	@Produce		json
//	@Security		Bearer
//	@Success		200	{array}		map[string]any
//	@Router			/api/bookings [get]
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	email := r.Header.Get("X-User-Email")
	// ?mine=1 — только свои
	if r.URL.Query().Get("mine") != "1" {
		email = ""
	}
	writeJSON(w, 200, h.svc.List(email))
}

func (h *Handler) Cancel(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.ParseInt(strings.TrimPrefix(r.URL.Path, "/api/bookings/"), 10, 64)
	if err := h.svc.Cancel(id); err != nil {
		writeJSON(w, 404, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]string{"status": "cancelled"})
}

// GET /api/schedule/export?date=2026-12-10 — экспорт в txt/md (файлы)
func (h *Handler) ExportDay(w http.ResponseWriter, r *http.Request) {
	date := r.URL.Query().Get("date")
	if date == "" {
		date = time.Now().Format("2006-01-02")
	}
	var sb strings.Builder
	sb.WriteString("# Расписание " + date + "\n\n")
	for _, b := range h.svc.List("") {
		if b.Start.Format("2006-01-02") == date {
			fmt.Fprintf(&sb, "- %s–%s ресурс %d (%s) [%s]\n",
				b.Start.Format("15:04"), b.End.Format("15:04"), b.ResourceID, b.UserEmail, b.Status)
		}
	}
	content := sb.String()
	path := h.uploadDir + "/schedule-" + date + ".md"
	_ = storage.WriteText(path, content)
	w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
	w.Write([]byte(content))
}

// GET /api/schedule/export.json — JSON-экспорт; POST /api/schedule/import — JSON-импорт
func (h *Handler) ExportJSON(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, h.svc.List(""))
}

func (h *Handler) ImportJSON(w http.ResponseWriter, r *http.Request) {
	var in []struct {
		ResourceID int64  `json:"resource_id"`
		Start      string `json:"start"`
		End        string `json:"end"`
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeJSON(w, 400, map[string]string{"error": "нужен массив [{resource_id,start,end}]"})
		return
	}
	created := 0
	for _, it := range in {
		st, e1 := time.Parse(time.RFC3339, it.Start)
		en, e2 := time.Parse(time.RFC3339, it.End)
		if e1 != nil || e2 != nil {
			continue
		}
		if _, err := h.svc.Create(it.ResourceID, r.Header.Get("X-User-Email"), st, en); err == nil {
			created++
		}
	}
	writeJSON(w, 201, map[string]int{"created": created})
}
