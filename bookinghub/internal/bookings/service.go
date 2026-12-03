// Человек B — Родион. Бронирование: проверка пересечений (в Store: SQL OVERLAPS / memory)
// + publisher событий в брокер для Человека C.
package bookings

import (
	"time"

	"bookinghub/internal/broker"
)

type Booking = struct {
	ID         int64     `json:"id"`
	ResourceID int64     `json:"resource_id"`
	UserEmail  string    `json:"user_email"`
	Start      time.Time `json:"start"`
	End        time.Time `json:"end"`
	Status     string    `json:"status"`
}

type StoreI interface {
	CreateBooking(resourceID int64, email string, start, end time.Time) (Booking, error)
	ListBookings(email string) []Booking
	CancelBooking(id int64) error
}

type Service struct {
	store StoreI
	bus   *broker.Broker
}

func NewService(store StoreI, b *broker.Broker) *Service {
	return &Service{store: store, bus: b}
}

func (s *Service) Create(resourceID int64, email string, start, end time.Time) (Booking, error) {
	bk, err := s.store.CreateBooking(resourceID, email, start, end)
	if err != nil {
		return Booking{}, err
	}
	s.bus.Publish(broker.Event{Type: "booking.created", Payload: map[string]any{
		"id": bk.ID, "resource_id": resourceID, "email": email,
		"start": start.Format(time.RFC3339),
	}})
	return bk, nil
}

func (s *Service) List(email string) []Booking { return s.store.ListBookings(email) }

func (s *Service) Cancel(id int64) error {
	if err := s.store.CancelBooking(id); err != nil {
		return err
	}
	s.bus.Publish(broker.Event{Type: "booking.cancelled", Payload: map[string]any{"id": id}})
	return nil
}
