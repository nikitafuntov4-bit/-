# BookingHub — бронирование аудиторий (Go, команда 3 чел.)

Команда: **Никита** (auth), **Родион** (ресурсы + брони), **Захар** (уведомления + realtime).
Репозиторий: https://github.com/nikitafuntov4-bit/-

Локальный запуск для преподавателя — одна команда.

## Быстрый старт (без Docker, демо-режим)

Postgres/RabbitMQ подключаются автоматически, если доступны.
Если их нет — сервер работает в memory-режиме, демо не падает.

```bash
cd bookinghub
go mod tidy
go run ./cmd/server
```

Открой:
- API: http://localhost:8080/health
- **Swagger UI: http://localhost:8080/swagger/index.html** (полный, сгенерирован `swag init`)
- Realtime-стрим: http://localhost:8080/ws

Демо-пользователь: `demo@mail.ru / demo`.

Демо-сценарий:
```bash
# регистрация (выдаёт JWT)
curl -X POST localhost:8080/api/register -H "Content-Type: application/json" -d "{\"email\":\"a@mail.ru\",\"password\":\"123456\"}"
# ресурсы
curl localhost:8080/api/resources
# бронь (подставь TOKEN)
curl -X POST localhost:8080/api/bookings -H "Authorization: Bearer TOKEN" -H "Content-Type: application/json" -d "{\"resource_id\":1,\"start\":\"2026-12-10T10:00:00Z\",\"end\":\"2026-12-10T11:00:00Z\"}"
# та же бронь ещё раз -> 409 «слот занят» (проверка пересечений, Родион)
# экспорт дня в md
curl -H "Authorization: Bearer TOKEN" "localhost:8080/api/schedule/export?date=2026-12-10"
```

## Полный старт (Docker, как на защите)

```bash
docker compose up --build
```

- API: http://localhost:8080, Swagger: http://localhost:8080/swagger/index.html
- RabbitMQ UI: http://localhost:15672 (guest/guest)
- Postgres: localhost:5432 (логин `postgres/postgres`, база `bookinghub`)

## Кто что делает (каждый закрывает все 6 тем в своём модуле)

- **Никита (А, auth):** `internal/auth/*` — register/login/me, аватар `POST /api/me/avatar`, export/import JSON профиля, worker pool хеширования (4 горутины), таблица `users` (migrations/001).
- **Родион (B, ядро):** `internal/resources/*`, `internal/bookings/*` — CRUD ресурсов, брони с проверкой пересечений (SQL `OVERLAPS` в Postgres / цикл в memory), фото ресурса, `export.md` + `export/import.json`, publisher `booking.created`, таблицы `resources, bookings` (migrations/002).
- **Захар (C, realtime):** `internal/reminder/*`, `internal/notifier/*` — consumer очереди, ticker-планировщик напоминаний, `GET /api/notifications`, `GET /ws` стрим, `notifications.txt`, таблица `notifications` (migrations/003).
- **Вместе:** `config, store/postgres (pgx + fallback), broker (amqp + fallback), middleware JWT, Dockerfile, compose, CI, Swagger`.

## Проверка учебных тем

- Модули/пакеты: `internal/auth, resources, bookings, reminder, notifier, broker, config`
- Файлы: `uploads/*`, `schedule-*.md`, `notifications.txt`, `app.log`
- JSON: весь REST + `/schedule/export.json`, `/schedule/import`
- Параллелизм: worker pool (Никита), ticker + consumer (Захар), fan-out broadcast (hub+broker)
- БД: `migrations/*.sql` + `internal/store/postgres` (pgxpool, накат миграций в `Init`)
- Сеть: REST + `/ws` event-stream
- Брокер: fanout exchange `bookinghub` (amqp091-go), fallback — memory

## Тесты и Swagger

```bash
go test ./... -cover
swag init -g cmd/server/main.go -o docs --parseInternal  # перегенерировать Swagger
```

## Первый push в GitHub

```bash
cd bookinghub
git init -b main
git add .
git commit -m "feat: bookinghub skeleton (auth, bookings, ws, docker, ci, swagger)"
git remote add origin https://github.com/nikitafuntov4-bit/-.git
git push -u origin main
```

Дальше — через ветки (правило для отчёта):
`git checkout -b dev`, затем `feature/auth-nikita`, `feature/bookings-rodion`, `feature/notify-zahar`,
merge в `dev` только через Pull Request + approve двух других. CI (`go vet + go test + docker build`) срабатывает на каждый push.

## TODO до защиты (осталось только организационное)

1. Втроём: `docker compose up` на чистой машине, скрин зелёного Actions для слайдов.
2. Презентация 10–12 слайдов + отчёт по ГОСТу (глава на человека по шаблону из Общий_план.docx).
