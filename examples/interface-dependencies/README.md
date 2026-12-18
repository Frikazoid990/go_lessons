# Interface Dependencies in Go

Небольшой проект показывает, как сервис зависит от интерфейса, как конкретная структура неявно реализует этот интерфейс и как `main` связывает всё вместе.

## Project layout

```text
interface-dependencies/
├── go.mod
├── cmd/
│   └── demo/
│       └── main.go                 # создаёт реализации и соединяет компоненты
└── internal/
    ├── user/
    │   └── user.go                 # User, интерфейс Repository и Service
    ├── memory/
    │   └── repository.go           # реализация с данными в памяти
    └── staticrepo/
        └── repository.go           # альтернативная реализация
```

Запуск из папки проекта:

```powershell
go run ./cmd/demo
```

## Who depends on whom

```mermaid
flowchart LR
    Main[cmd/demo main] -->|creates and passes| Service[user.Service]
    Main -->|chooses one| Memory[memory.Repository]
    Main -->|or chooses| Static[staticrepo.Repository]
    Service -->|stores and calls| Contract[user.Repository interface]
    Memory -.->|implements implicitly| Contract
    Static -.->|implements implicitly| Contract
```

Стрелка от `Service` к `Repository` означает, что сервис обращается к контракту интерфейса. Пунктир от реализации означает, что у структуры есть нужный метод; отдельного объявления вроде `implements` в Go нет.

## Follow one call

1. `main` создаёт `*memory.Repository` и кладёт его в переменную типа `user.Repository`.
2. `main` передаёт эту переменную в `user.NewService`.
3. `NewService` сохраняет значение в поле `Service.repository`, объявленном как `Repository`.
4. `GetByID` вызывает `s.repository.FindByID(id)`.
5. Поскольку внутри интерфейса лежит `*memory.Repository`, выполняется `(*memory.Repository).FindByID`.

Таким образом, интерфейс не содержит реализацию метода. Он задаёт требуемую форму, а при вызове Go использует метод конкретного значения, которое было передано.

## Switch implementation

В `cmd/demo/main.go` поменяй значение константы:

```go
const useStaticRepository = false
```

с `false` на `true`. Код выберет `staticrepo.NewRepository()` вместо `memory.NewRepository()`:

```go
if useStaticRepository {
	repository = staticrepo.NewRepository()
} else {
	repository = memory.NewRepository()
}
```

После этого сервис останется тем же, но вызов `FindByID` попадёт в `staticrepo.Repository`. Обе структуры реализуют интерфейс неявно. Строка `var _ user.Repository = (*Repository)(nil)` просит компилятор проверить это соответствие.

## Package dependency direction

```text
cmd/demo ──imports──> user, memory, staticrepo
memory ────imports──> user
staticrepo ─imports─> user
user ──────imports──> (ничего из этих реализаций)
```

`user` задаёт нужный ему интерфейс. Реализации импортируют `user`, чтобы использовать тип `User` и проверить контракт. Поэтому `user` не зависит от `memory` или `staticrepo`, и цикла импортов нет.
