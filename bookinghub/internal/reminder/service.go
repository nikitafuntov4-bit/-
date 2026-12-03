// Человек C — Захар. Напоминания + уведомления.
// Consumer брокера, ticker-планировщик, хранение в общем Store.
// Параллелизм: select по каналу брокера и ticker в отдельной горутине.
package reminder

import (
	"context"
	"fmt"
	"sync"
	"time"

	"bookinghub/internal/bookings"
	"bookinghub/internal/broker"
	"bookinghub/pkg/storage"
)

type StoreI interface {
	AddNotification(email, text string)
	ListNotifications() []map[string]any
	ListUpcomingBookings(within time.Duration) []bookings.Booking
}

type Service struct {
	mu       sync.Mutex
	store    StoreI
	bus      *broker.Broker
	upload   string
	reminded map[int64]bool // id броней, о которых уже напомнили (без дублей)
}

func NewService(store StoreI, b *broker.Broker, uploadDir string) *Service {
	return &Service{store: store, bus: b, upload: uploadDir, reminded: map[int64]bool{}}
}

func (s *Service) List() []map[string]any { return s.store.ListNotifications() }

// checkUpcoming — напоминания за час: выбирает брони со стартом в ближайший час
// и шлёт уведомление один раз по каждой (дедупликация по reminded).
func (s *Service) checkUpcoming() int {
	n := 0
	for _, b := range s.store.ListUpcomingBookings(time.Hour) {
		s.mu.Lock()
		seen := s.reminded[b.ID]
		if !seen {
			s.reminded[b.ID] = true
		}
		s.mu.Unlock()
		if seen {
			continue
		}
		s.store.AddNotification(b.UserEmail,
			fmt.Sprintf("Напоминание: бронь %d (ресурс %d) начинается в %s",
				b.ID, b.ResourceID, b.Start.Format("15:04")))
		n++
	}
	return n
}

// Run — consumer + планировщик. Запускать горутиной из main.
func (s *Service) Run(ctx context.Context) {
	// первая проверка сразу при старте, дальше — каждую минуту
	s.checkUpcoming()
	ch := s.bus.Subscribe(64)
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case ev := <-ch:
			switch ev.Type {
			case "booking.created":
				email, _ := ev.Payload["email"].(string)
				s.store.AddNotification(email, fmt.Sprintf("Новая бронь: ресурс %v, начало %v",
					ev.Payload["resource_id"], ev.Payload["start"]))
			case "booking.cancelled":
				s.store.AddNotification("", fmt.Sprintf("Бронь %v отменена", ev.Payload["id"]))
			}
		case <-ticker.C:
			s.checkUpcoming()
		}
	}
}

// ExportHistory — выгрузка уведомлений в txt (тема «файлы»).
func (s *Service) ExportHistory() (string, error) {
	out := ""
	for _, n := range s.store.ListNotifications() {
		out += fmt.Sprintf("[%v] %v: %v\n", n["created_at"], n["email"], n["text"])
	}
	path := s.upload + "/notifications.txt"
	if err := storage.WriteText(path, out); err != nil {
		return "", err
	}
	return path, nil
}
