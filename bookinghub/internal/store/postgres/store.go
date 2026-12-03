package postgres

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"bookinghub/internal/auth"
	"bookinghub/internal/bookings"
	"bookinghub/internal/resources"
)

// Store — единый слой хранения. Паттерн Repository.
// Пытается подключиться к Postgres (pgxpool). Если БД недоступна —
// работает in-memory, чтобы демо у преподавателя запустилось даже без docker.
type Store struct {
	mu sync.RWMutex

	pool  *pgxpool.Pool
	dsn   string
	usePG bool

	// in-memory fallback
	users     map[string]auth.User // by email
	resources map[int64]resources.Resource
	bookings  map[int64]bookings.Booking
	notes     []noteRow
	seqUser   int64
	seqRes    int64
	seqBook   int64
	seqNote   int64
}

type noteRow struct {
	Email string
	Text  string
	At    time.Time
}

func New(dsn string) *Store {
	return &Store{
		dsn:       dsn,
		users:     make(map[string]auth.User),
		resources: make(map[int64]resources.Resource),
		bookings:  make(map[int64]bookings.Booking),
	}
}

// Init пробует Postgres (таймаут 3с), накатывает миграции, иначе memory+seed.
func (s *Store) Init(ctx context.Context) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	pool, err := pgxpool.New(ctx, s.dsn)
	if err != nil {
		s.seedDemo()
		return
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		s.seedDemo()
		return
	}
	s.pool = pool
	s.usePG = true
	if err := s.migrate(ctx); err != nil {
		fmt.Println("migrate:", err)
	}
	s.seedPG(ctx)
}

func (s *Store) migrate(ctx context.Context) error {
	files, err := filepath.Glob("migrations/*.sql")
	if err != nil {
		return err
	}
	sort.Strings(files)
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		if _, err := s.pool.Exec(ctx, string(b)); err != nil {
			return fmt.Errorf("%s: %w", f, err)
		}
	}
	return nil
}

func (s *Store) seedDemo() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.resources[1] = resources.Resource{ID: 1, Title: "Аудитория 101", Capacity: 30, Description: "Проектор, доска"}
	s.resources[2] = resources.Resource{ID: 2, Title: "Переговорка A", Capacity: 6, Description: "ТВ-панель"}
	s.seqRes = 2
	// демо-пользователь: demo@mail.ru / demo (sha256)
	s.users["demo@mail.ru"] = auth.User{ID: 1, Email: "demo@mail.ru", PasswordHash: auth.Sha256Hex("demo"), CreatedAt: time.Now()}
	s.seqUser = 1
}

func (s *Store) seedPG(ctx context.Context) {
	var n int
	_ = s.pool.QueryRow(ctx, "SELECT COUNT(*) FROM resources").Scan(&n)
	if n == 0 {
		_, _ = s.pool.Exec(ctx, `INSERT INTO resources (title, capacity, description) VALUES
			('Аудитория 101', 30, 'Проектор, доска'),
			('Переговорка A', 6, 'ТВ-панель')`)
	}
}

func (s *Store) Close() {
	if s.pool != nil {
		s.pool.Close()
	}
}

func (s *Store) Mode() string {
	if s.usePG {
		return "postgres"
	}
	return "memory (демо-режим, в docker-compose — postgres)"
}

// ---------- Users (Человек А) ----------

func (s *Store) CreateUser(email, passHash string) (auth.User, error) {
	if s.usePG {
		var u auth.User
		err := s.pool.QueryRow(context.Background(),
			`INSERT INTO users (email, password_hash) VALUES ($1,$2) RETURNING id, email, password_hash, COALESCE(avatar_path,''), created_at`,
			email, passHash).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.AvatarPath, &u.CreatedAt)
		if err != nil {
			return auth.User{}, errors.New("email занят")
		}
		return u, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.users[email]; ok {
		return auth.User{}, errors.New("email занят")
	}
	s.seqUser++
	u := auth.User{ID: s.seqUser, Email: email, PasswordHash: passHash, CreatedAt: time.Now()}
	s.users[email] = u
	return u, nil
}

func (s *Store) GetUserByEmail(email string) (auth.User, bool) {
	if s.usePG {
		var u auth.User
		err := s.pool.QueryRow(context.Background(),
			`SELECT id, email, password_hash, COALESCE(avatar_path,''), created_at FROM users WHERE email=$1`,
			email).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.AvatarPath, &u.CreatedAt)
		if err != nil {
			return auth.User{}, false
		}
		return u, true
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	u, ok := s.users[email]
	return u, ok
}

func (s *Store) SetAvatar(email, path string) {
	if s.usePG {
		_, _ = s.pool.Exec(context.Background(), `UPDATE users SET avatar_path=$1 WHERE email=$2`, path, email)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if u, ok := s.users[email]; ok {
		u.AvatarPath = path
		s.users[email] = u
	}
}

// ---------- Resources (Человек B) ----------

func (s *Store) ListResources() []resources.Resource {
	if s.usePG {
		rows, err := s.pool.Query(context.Background(), `SELECT id, title, capacity, COALESCE(description,''), COALESCE(photo_path,'') FROM resources ORDER BY id`)
		if err != nil {
			return nil
		}
		defer rows.Close()
		var out []resources.Resource
		for rows.Next() {
			var r resources.Resource
			if err := rows.Scan(&r.ID, &r.Title, &r.Capacity, &r.Description, &r.PhotoPath); err == nil {
				out = append(out, r)
			}
		}
		return out
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]resources.Resource, 0, len(s.resources))
	for _, v := range s.resources {
		out = append(out, v)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (s *Store) CreateResource(title string, capacity int, desc string) resources.Resource {
	if s.usePG {
		var r resources.Resource
		err := s.pool.QueryRow(context.Background(),
			`INSERT INTO resources (title, capacity, description) VALUES ($1,$2,$3) RETURNING id, title, capacity, COALESCE(description,''), COALESCE(photo_path,'')`,
			title, capacity, desc).Scan(&r.ID, &r.Title, &r.Capacity, &r.Description, &r.PhotoPath)
		if err == nil {
			return r
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seqRes++
	r := resources.Resource{ID: s.seqRes, Title: title, Capacity: capacity, Description: desc}
	s.resources[r.ID] = r
	return r
}

func (s *Store) SetResourcePhoto(id int64, path string) error {
	if s.usePG {
		ct, err := s.pool.Exec(context.Background(), `UPDATE resources SET photo_path=$1 WHERE id=$2`, path, id)
		if err != nil || ct.RowsAffected() == 0 {
			return errors.New("ресурс не найден")
		}
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.resources[id]
	if !ok {
		return errors.New("ресурс не найден")
	}
	r.PhotoPath = path
	s.resources[id] = r
	return nil
}

// ---------- Bookings (Человек B) ----------

func (s *Store) CreateBooking(resourceID int64, email string, start, end time.Time) (bookings.Booking, error) {
	if !start.Before(end) {
		return bookings.Booking{}, errors.New("start должен быть раньше end")
	}
	if s.usePG {
		ctx := context.Background()
		var n int
		err := s.pool.QueryRow(ctx,
			`SELECT COUNT(*) FROM bookings WHERE resource_id=$1 AND status<>'cancelled' AND start_time < $3 AND $2 < end_time`,
			resourceID, start, end).Scan(&n)
		if err != nil {
			return bookings.Booking{}, err
		}
		if n > 0 {
			return bookings.Booking{}, errors.New("слот занят: пересечение с бронью")
		}
		var b bookings.Booking
		err = s.pool.QueryRow(ctx,
			`INSERT INTO bookings (resource_id, user_email, start_time, end_time) VALUES ($1,$2,$3,$4)
			 RETURNING id, resource_id, user_email, start_time, end_time, status`,
			resourceID, email, start, end).Scan(&b.ID, &b.ResourceID, &b.UserEmail, &b.Start, &b.End, &b.Status)
		if err != nil {
			return bookings.Booking{}, err
		}
		return b, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, b := range s.bookings {
		if b.ResourceID == resourceID && b.Status != "cancelled" &&
			start.Before(b.End) && b.Start.Before(end) {
			return bookings.Booking{}, errors.New("слот занят: пересечение с бронью")
		}
	}
	s.seqBook++
	b := bookings.Booking{ID: s.seqBook, ResourceID: resourceID, UserEmail: email, Start: start, End: end, Status: "confirmed"}
	s.bookings[b.ID] = b
	return b, nil
}

func (s *Store) ListBookings(email string) []bookings.Booking {
	if s.usePG {
		ctx := context.Background()
		q := `SELECT id, resource_id, user_email, start_time, end_time, status FROM bookings ORDER BY start_time`
		var out []bookings.Booking
		rws, err := s.pool.Query(ctx, q)
		if err != nil {
			return nil
		}
		defer rws.Close()
		for rws.Next() {
			var b bookings.Booking
			if err := rws.Scan(&b.ID, &b.ResourceID, &b.UserEmail, &b.Start, &b.End, &b.Status); err == nil {
				if email == "" || b.UserEmail == email {
					out = append(out, b)
				}
			}
		}
		return out
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []bookings.Booking
	for _, b := range s.bookings {
		if email == "" || b.UserEmail == email {
			out = append(out, b)
		}
	}
	return out
}

func (s *Store) CancelBooking(id int64) error {
	if s.usePG {
		ct, err := s.pool.Exec(context.Background(), `UPDATE bookings SET status='cancelled' WHERE id=$1`, id)
		if err != nil || ct.RowsAffected() == 0 {
			return errors.New("бронь не найдена")
		}
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	b, ok := s.bookings[id]
	if !ok {
		return errors.New("бронь не найдена")
	}
	b.Status = "cancelled"
	s.bookings[id] = b
	return nil
}

// ---------- Notifications (Человек C) ----------

func (s *Store) AddNotification(email, text string) {
	if s.usePG {
		_, _ = s.pool.Exec(context.Background(),
			`INSERT INTO notifications (user_email, text) VALUES ($1,$2)`, email, text)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seqNote++
	s.notes = append(s.notes, noteRow{Email: email, Text: text, At: time.Now()})
}

func (s *Store) ListNotifications() []map[string]any {
	if s.usePG {
		rows, err := s.pool.Query(context.Background(),
			`SELECT id, user_email, text, created_at FROM notifications ORDER BY id DESC LIMIT 100`)
		if err != nil {
			return nil
		}
		defer rows.Close()
		var out []map[string]any
		for rows.Next() {
			var id int64
			var email, text string
			var at time.Time
			if err := rows.Scan(&id, &email, &text, &at); err == nil {
				out = append(out, map[string]any{"id": id, "email": email, "text": text, "created_at": at})
			}
		}
		return out
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]map[string]any, 0, len(s.notes))
	for i := len(s.notes) - 1; i >= 0; i-- {
		n := s.notes[i]
		out = append(out, map[string]any{"id": i + 1, "email": n.Email, "text": n.Text, "created_at": n.At})
	}
	return out
}

// ListUpcomingBookings — брони, начинающиеся в ближайшие within.
// Нужно Захару для напоминаний за час. Работает и в Postgres, и в memory.
func (s *Store) ListUpcomingBookings(within time.Duration) []bookings.Booking {
	now := time.Now()
	until := now.Add(within)
	if s.usePG {
		rows, err := s.pool.Query(context.Background(),
			`SELECT id, resource_id, user_email, start_time, end_time, status FROM bookings
			 WHERE status='confirmed' AND start_time > $1 AND start_time <= $2 ORDER BY start_time`,
			now, until)
		if err != nil {
			return nil
		}
		defer rows.Close()
		var out []bookings.Booking
		for rows.Next() {
			var b bookings.Booking
			if err := rows.Scan(&b.ID, &b.ResourceID, &b.UserEmail, &b.Start, &b.End, &b.Status); err == nil {
				out = append(out, b)
			}
		}
		return out
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []bookings.Booking
	for _, b := range s.bookings {
		if b.Status == "confirmed" && b.Start.After(now) && !b.Start.After(until) {
			out = append(out, b)
		}
	}
	return out
}
