package notifier

import (
	"fmt"
	"net/http"
	"sync"
)

// Hub — WebSocket-хаб (упрощённый, без внешних зависимостей):
// long-poll endpoint GET /ws? — клиент держит соединение, сервер
// периодически шлёт события через channel. Классика Go: горутина на клиента.
// TODO(C): заменить на nhooyr.io/websocket или gorilla/websocket для настоящего WS.
// Сейчас SSE-совместимый стрим — работает в браузере без JS-библиотек.
type Hub struct {
	mu      sync.RWMutex
	clients map[chan string]struct{}
}

func NewHub() *Hub {
	return &Hub{clients: map[chan string]struct{}{}}
}

func (h *Hub) Broadcast(msg string) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for ch := range h.clients {
		select {
		case ch <- msg:
		default:
		}
	}
}

// ServeHTTP — GET /ws : держит соединение и шлёт строки по мере Broadcast.
func (h *Hub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	fl, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming не поддерживается", 500)
		return
	}
	ch := make(chan string, 8)
	h.mu.Lock()
	h.clients[ch] = struct{}{}
	h.mu.Unlock()
	defer func() {
		h.mu.Lock()
		delete(h.clients, ch)
		h.mu.Unlock()
	}()
	fmt.Fprintf(w, "data: connected\n\n")
	fl.Flush()
	for {
		select {
		case <-r.Context().Done():
			return
		case msg := <-ch:
			fmt.Fprintf(w, "data: %s\n\n", msg)
			fl.Flush()
		}
	}
}
