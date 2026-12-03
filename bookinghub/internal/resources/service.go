// Человек B — Родион. Ресурсы (делегирует в общий Store).
package resources

import (
	"time"
)

type Resource struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	Capacity    int    `json:"capacity"`
	Description string `json:"description"`
	PhotoPath   string `json:"photo_path,omitempty"`
}

type StoreI interface {
	ListResources() []Resource
	CreateResource(title string, capacity int, desc string) Resource
	SetResourcePhoto(id int64, path string) error
}

type Service struct {
	store StoreI
}

func NewService(store StoreI) *Service {
	_ = time.Now
	return &Service{store: store}
}

func (s *Service) List() []Resource { return s.store.ListResources() }

func (s *Service) Create(title string, capacity int, desc string) Resource {
	return s.store.CreateResource(title, capacity, desc)
}

func (s *Service) SetPhoto(id int64, path string) error {
	return s.store.SetResourcePhoto(id, path)
}
