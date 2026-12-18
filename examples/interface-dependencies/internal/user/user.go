package user

// User — данные, которые возвращает сервис пользователей.
type User struct {
	ID   int
	Name string
}

// Repository описывает операции с хранилищем, необходимые Service.
// Интерфейс объявлен рядом с кодом, который его использует.
type Repository interface {
	FindByID(id int) User
}

// Service содержит логику приложения, связанную с пользователями.
type Service struct {
	repository Repository
}

func NewService(repository Repository) *Service {
	return &Service{repository: repository}
}

func (s *Service) GetByID(id int) User {
	return s.repository.FindByID(id)
}
