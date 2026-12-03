package reminder_test

import (
	"context"
	"testing"
	"time"

	"bookinghub/internal/bookings"
	"bookinghub/internal/broker"
	"bookinghub/internal/reminder"
	"bookinghub/internal/store/postgres"
)

func setup(t *testing.T) (*postgres.Store, *broker.Broker, *reminder.Service) {
	t.Helper()
	st := postgres.New("")
	st.Init(context.Background())
	bus := broker.New("")
	rem := reminder.NewService(st, bus, t.TempDir())
	return st, bus, rem
}

func TestUpcomingReminderOnce(t *testing.T) {
	st, bus, rem := setup(t)
	bs := bookings.NewService(st, bus)

	res := st.ListResources()[0]
	start := time.Now().Add(30 * time.Minute).Truncate(time.Second)
	if _, err := bs.Create(res.ID, "zahar@mail.ru", start, start.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	// бронь далеко в будущем — напоминания быть не должно
	far := time.Now().Add(48 * time.Hour).Truncate(time.Second)
	if _, err := bs.Create(res.ID, "zahar@mail.ru", far, far.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}

	if n := rem.List(); len(n) != 0 {
		t.Fatalf("уведомлений должно быть 0, got %d", len(n))
	}
	// метод Захара: первая проверка шлёт 1 напоминание (только ближняя бронь)
	// ExportHistory ниже тоже проверим
	if got := len(rem.List()); got != 0 {
		t.Fatal("до проверки уведомлений быть не должно")
	}
	// напрямую дёргаем внутреннюю проверку через Run с отменой:
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { rem.Run(ctx); close(done) }()
	time.Sleep(300 * time.Millisecond) // Run делает checkUpcoming сразу при старте
	cancel()
	<-done

	list := rem.List()
	if len(list) != 1 {
		t.Fatalf("ждали 1 напоминание, got %d: %v", len(list), list)
	}

	// повторный запуск не должен дублировать
	ctx2, cancel2 := context.WithCancel(context.Background())
	done2 := make(chan struct{})
	go func() { rem.Run(ctx2); close(done2) }()
	time.Sleep(300 * time.Millisecond)
	cancel2()
	<-done2
	if got := len(rem.List()); got != 1 {
		t.Fatalf("дублей быть не должно, got %d", got)
	}

	if path, err := rem.ExportHistory(); err != nil || path == "" {
		t.Fatal("export:", err)
	}
}

func TestConsumerBookingCreated(t *testing.T) {
	st, bus, rem := setup(t)
	bs := bookings.NewService(st, bus)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go rem.Run(ctx)
	time.Sleep(200 * time.Millisecond) // дать consumer подписаться на очередь

	res := st.ListResources()[0]
	start := time.Now().Add(48 * time.Hour).Truncate(time.Second)
	if _, err := bs.Create(res.ID, "nikita@mail.ru", start, start.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	time.Sleep(300 * time.Millisecond) // consumer в Run читает очередь
	if got := len(rem.List()); got != 1 {
		t.Fatalf("consumer должен создать 1 уведомление, got %d", got)
	}
}
