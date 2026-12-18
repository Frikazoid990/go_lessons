package memory

import "example.com/interface-dependencies/internal/user"

// Repository — одна из конкретных реализаций user.Repository.
type Repository struct {
	users map[int]user.User
}

func NewRepository() *Repository {
	return &Repository{
		users: map[int]user.User{
			1: {ID: 1, Name: "Анна из памяти"},
		},
	}
}

func (r *Repository) FindByID(id int) user.User {
	return r.users[id]
}

// Это присваивание просит компилятор проверить реализацию интерфейса.
var _ user.Repository = (*Repository)(nil)
