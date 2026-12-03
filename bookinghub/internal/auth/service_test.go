package auth_test

import (
	"context"
	"testing"

	"bookinghub/internal/auth"
	"bookinghub/internal/store/postgres"
)

func testService() *auth.Service {
	st := postgres.New("")
	st.Init(context.Background())
	return auth.NewService(st, 2)
}

func TestRegisterLogin(t *testing.T) {
	s := testService()
	u, err := s.Register("a@mail.ru", "secret123")
	if err != nil {
		t.Fatal(err)
	}
	if u.Email != "a@mail.ru" {
		t.Fatal("email mismatch")
	}
	if _, err := s.Login("a@mail.ru", "secret123"); err != nil {
		t.Fatal("login должен работать:", err)
	}
	if _, err := s.Login("a@mail.ru", "wrong"); err == nil {
		t.Fatal("неверный пароль должен отклоняться")
	}
	if _, err := s.Register("a@mail.ru", "x"); err == nil {
		t.Fatal("дубль email должен отклоняться")
	}
}
