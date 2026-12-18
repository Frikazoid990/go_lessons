package main

import (
	"fmt"

	"example.com/interface-dependencies/internal/memory"
	"example.com/interface-dependencies/internal/staticrepo"
	"example.com/interface-dependencies/internal/user"
)

func main() {
	// Это точка сборки приложения: main создаёт конкретную реализацию
	// и передаёт её сервису через интерфейс.
	const useStaticRepository = false

	var repository user.Repository
	if useStaticRepository {
		repository = staticrepo.NewRepository()
	} else {
		repository = memory.NewRepository()
	}

	userService := user.NewService(repository)
	result := userService.GetByID(1)

	fmt.Printf("ID: %d, name: %s\n", result.ID, result.Name)
}
