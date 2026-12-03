package resources_test

import (
	"context"
	"testing"

	"bookinghub/internal/resources"
	"bookinghub/internal/store/postgres"
)

func TestCreateListPhoto(t *testing.T) {
	st := postgres.New("")
	st.Init(context.Background())
	s := resources.NewService(st)

	r := s.Create("Лаборатория 5", 20, "ПК и проектор")
	if r.ID == 0 || r.Title != "Лаборатория 5" {
		t.Fatal("create вернул пустой ресурс")
	}
	list := s.List()
	if len(list) < 3 { // 2 seed + 1 новый
		t.Fatalf("list вернул %d, ждали >=3", len(list))
	}
	if err := s.SetPhoto(r.ID, "uploads/resources/x.png"); err != nil {
		t.Fatal("setphoto:", err)
	}
	if err := s.SetPhoto(999999, "x"); err == nil {
		t.Fatal("фото несуществующего ресурса должно отклоняться")
	}
}
