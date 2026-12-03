// BookingHub — бронирование аудиторий.
//
//	@title			BookingHub API
//	@version		1.0
//	@description	Учебный проект по Go: бронирование ресурсов. Команда: Никита (auth), Родион (ресурсы+брони), Захар (уведомления+realtime).
//	@host			localhost:8080
//	@BasePath		/
//
//	@securityDefinitions.apikey	Bearer
//	@in							header
//	@name						Authorization
//	@description				JWT вида "Bearer <token>". Токен выдаёт POST /api/register и POST /api/login.
package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"bookinghub/internal/auth"
	"bookinghub/internal/bookings"
	"bookinghub/internal/broker"
	ijson "bookinghub/internal/http"
	"bookinghub/internal/notifier"
	"bookinghub/internal/reminder"
	"bookinghub/internal/resources"
	"bookinghub/internal/store/postgres"
	"bookinghub/internal/config"
	"bookinghub/pkg/logger"
)

func main() {
	cfg := config.Load()
	_ = os.MkdirAll(cfg.UploadDir, 0755)
	_ = os.MkdirAll(cfg.UploadDir+"/avatars", 0755)
	_ = os.MkdirAll(cfg.UploadDir+"/resources", 0755)

	log, err := logger.New("app.log")
	if err != nil {
		fmt.Println("логгер:", err)
		os.Exit(1)
	}
	defer log.Close()

	store := postgres.New(cfg.DatabaseURL)
	store.Init(context.Background())
	defer store.Close()
	log.Info("store mode: " + store.Mode())

	bus := broker.New(cfg.RabbitURL)
	defer bus.Close()
	log.Info("broker mode: " + bus.Mode())

	// Никита (А): worker pool из 4 горутин для хеширования паролей.
	authSvc := auth.NewService(store, 4)
	// Родион (B): ядро.
	resSvc := resources.NewService(store)
	bookSvc := bookings.NewService(store, bus)
	// Захар (C): уведомления + realtime.
	remSvc := reminder.NewService(store, bus, cfg.UploadDir)
	hub := notifier.NewHub()

	// Consumer + планировщик напоминаний — отдельная горутина.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	go remSvc.Run(ctx)

	// Проброс событий брокера в realtime-хаб.
	go func() {
		ch := bus.Subscribe(64)
		for {
			select {
			case <-ctx.Done():
				return
			case ev := <-ch:
				hub.Broadcast(ev.Type)
			}
		}
	}()

	authH := auth.NewHandler(authSvc, cfg.JWTSecret, cfg.UploadDir)
	resH := resources.NewHandler(resSvc, cfg.UploadDir)
	bookH := bookings.NewHandler(bookSvc, cfg.UploadDir)
	router := ijson.NewRouter(cfg.JWTSecret, cfg.UploadDir, authH, resH, bookH, remSvc, hub)

	addr := ":" + cfg.Port
	log.Info("BookingHub слушает " + addr + " store=" + store.Mode() + " broker=" + bus.Mode())
	if err := http.ListenAndServe(addr, router); err != nil {
		log.Error(err.Error())
	}
}
