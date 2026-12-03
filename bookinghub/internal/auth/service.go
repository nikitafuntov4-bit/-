// Человек А — Никита. Пользователи и Auth.
// Пакет, БД (через Store: postgres/memory), файлы (аватар), JSON, горутины, сеть.
package auth

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strconv"

	"github.com/golang-jwt/jwt/v5"
)

type User struct {
	ID           int64  `json:"id"`
	Email        string `json:"email"`
	PasswordHash string `json:"-"`
	AvatarPath   string `json:"avatar_path,omitempty"`
	CreatedAt    any    `json:"created_at"`
}

type Claims struct {
	UserID string `json:"uid"`
	Email  string `json:"email"`
	jwt.RegisteredClaims
}

func Sha256Hex(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

// StoreI — интерфейс к общему Store (реализован в internal/store/postgres).
// Позволяет auth работать и с Postgres, и с memory без изменений кода.
type StoreI interface {
	CreateUser(email, passHash string) (User, error)
	GetUserByEmail(email string) (User, bool)
	SetAvatar(email, path string)
}

// Service — worker pool для хеширования паролей (параллелизм: N горутин + каналы).
type Service struct {
	store StoreI
	jobs  chan hashJob
}

type hashJob struct {
	password string
	out      chan string
}

func NewService(store StoreI, workers int) *Service {
	s := &Service{store: store, jobs: make(chan hashJob, 64)}
	for i := 0; i < workers; i++ {
		go func() {
			for j := range s.jobs {
				j.out <- Sha256Hex(j.password)
			}
		}()
	}
	// демо-пользователь: demo@mail.ru / demo
	_, _ = store.CreateUser("demo@mail.ru", Sha256Hex("demo"))
	return s
}

func (s *Service) hashViaPool(pw string) string {
	out := make(chan string, 1)
	s.jobs <- hashJob{password: pw, out: out}
	return <-out
}

func (s *Service) Register(email, password string) (User, error) {
	if email == "" || password == "" {
		return User{}, errors.New("нужны email и пароль")
	}
	return s.store.CreateUser(email, s.hashViaPool(password))
}

func (s *Service) Login(email, password string) (User, error) {
	u, ok := s.store.GetUserByEmail(email)
	if !ok {
		return User{}, errors.New("нет такого пользователя")
	}
	if u.PasswordHash != s.hashViaPool(password) {
		return User{}, errors.New("неверный пароль")
	}
	return u, nil
}

func (s *Service) SetAvatar(email, path string) { s.store.SetAvatar(email, path) }

func (s *Service) GetByEmail(email string) (User, bool) { return s.store.GetUserByEmail(email) }

func MakeToken(u User, secret string) (string, error) {
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, Claims{
		UserID: strconv.FormatInt(u.ID, 10),
		Email:  u.Email,
	})
	return t.SignedString([]byte(secret))
}

func ParseToken(tok, secret string) (*Claims, error) {
	t, err := jwt.ParseWithClaims(tok, &Claims{}, func(t *jwt.Token) (any, error) {
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}
	if c, ok := t.Claims.(*Claims); ok && t.Valid {
		return c, nil
	}
	return nil, errors.New("invalid token")
}
