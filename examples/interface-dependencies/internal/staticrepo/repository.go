package staticrepo

import "example.com/interface-dependencies/internal/user"

// Repository — ещё одна конкретная реализация user.Repository.
type Repository struct{}

func NewRepository() *Repository {
	return &Repository{}
}

func (r *Repository) FindByID(id int) user.User {
	return user.User{ID: id, Name: "Пользователь из другой реализации"}
}

var _ user.Repository = (*Repository)(nil)
