package bookings_test

import (
	"context"
	"testing"
	"time"

	"bookinghub/internal/bookings"
	"bookinghub/internal/broker"
	"bookinghub/internal/store/postgres"
)

func TestNoOverlap(t *testing.T) {
	st := postgres.New("")
	st.Init(context.Background())
	b := broker.New("")
	s := bookings.NewService(st, b)
	st.CreateResource("Тестовая", 5, "")
	res := st.ListResources()
	if len(res) == 0 {
		t.Fatal("нет ресурсов")
	}
	id := res[0].ID
	stt := time.Now().Add(time.Hour).Truncate(time.Second)
	en := stt.Add(time.Hour)
	if _, err := s.Create(id, "a@mail.ru", stt, en); err != nil {
		t.Fatal(err)
	}
	// пересечение — должно отклониться
	if _, err := s.Create(id, "b@mail.ru", stt.Add(30*time.Minute), en.Add(30*time.Minute)); err == nil {
		t.Fatal("пересечение должно отклоняться")
	}
}
