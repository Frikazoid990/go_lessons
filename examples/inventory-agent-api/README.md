# Inventory Agent API

Пример показывает крупнее организованный Go-сервис по именам слоёв из архитектурного предложения: `controller`, `application`, `domain`, `infrastructure`, `app`. HTTP DTO вынесены в отдельный пакет внутри `controller`.

## Project Layout

```text
inventory-agent-api/
├── main.go
└── internal/
    ├── app/
    │   ├── run.go
    │   └── wiring.go
    ├── controller/
    │   ├── inventory_controller.go
    │   ├── routes.go
    │   └── dto/
    │       └── inventory/
    │           ├── receive_request.go
    │           └── receive_response.go
    ├── application/
    │   └── inventory/
    │       ├── errors.go
    │       ├── interfaces/
    │       │   ├── inventory_receiver.go
    │       │   ├── receive_command.go
    │       │   └── snapshot_repository.go
    │       └── services/
    │           └── receive_service.go
    ├── domain/
    │   ├── agent/id.go
    │   └── inventory/
    │       ├── category.go
    │       └── snapshot.go
    └── infrastructure/
        ├── memory/inventory_repository.go
        └── postgres/inventory_repository.go
```

## Package Rules

| Package | Owns | Depends on |
| --- | --- | --- |
| `domain` | Agent ID, inventory category, snapshot and business validation | Standard library and other domain types |
| `application/inventory/services` | Inventory receive use case | `application/inventory`, `application/inventory/interfaces`, `domain` |
| `application/inventory/interfaces` | Input/output contracts and command shape for the inventory use case | `domain` |
| `application/inventory` | Application errors shared with the controller and service | Standard library |
| `controller` | HTTP routes, decoding, status mapping and response writing | `application/inventory`, `controller/dto` |
| `controller/dto/inventory` | HTTP request/response shapes | Standard library only |
| `infrastructure/*` | Concrete persistence adapters | `application/inventory`, `domain` |
| `app` | Dependency wiring and server lifecycle | Controller, application, infrastructure |
| `main` | Process entry point calling `app.Run()` | `app` |

Interfaces are grouped by feature in `application/inventory/interfaces`, one per file. `InventoryReceiver` is the input port used by controllers, and `SnapshotRepository` is the output port used by the receive service. The service implements the first; memory and PostgreSQL adapters implement the second. `controller` contains no interface declarations.

DTOs are kept in their own package under `controller` because they describe the HTTP contract. They do not become domain entities and are mapped to an application command by the controller.

## Dependency and Request Flow

```mermaid
flowchart LR
    Main[main.go] --> App[app.Run and wiring]
    App --> Controller[controller]
    App --> UseCase[application.inventory]
    App --> Adapter[memory or postgres adapter]
    Controller -->|InventoryReceiver| Ports[application.inventory.interfaces]
    Ports --> UseCase[application.inventory.services]
    UseCase -->|SnapshotRepository| Ports
    Ports --> Adapter[memory or postgres adapter]
    UseCase --> Domain[domain]
    Adapter --> Domain
    Controller --> DTO[controller.dto.inventory]
```

At startup, `app.Run` selects one repository and `app.NewHTTPHandler` connects it to the receive service and controller. For a request, execution flows:

```text
POST /agent/v1/inventory
  → controller.InventoryController.Receive
  → application.interfaces.InventoryReceiver.Receive
  → application.services.ReceiveService.Receive
  → application.interfaces.SnapshotRepository.Save
  → memory.InventoryRepository.Save
```

The arrows in the diagram show package dependencies; the sequence above shows runtime calls. The infrastructure package knows the application port so it can implement it. The application package never imports infrastructure.

## Run Locally

From `go_lessons/examples/inventory-agent-api`:

```powershell
go run .
```

Submit an inventory snapshot:

```powershell
curl.exe -X POST http://localhost:8080/agent/v1/inventory `
  -H "Content-Type: application/json" `
  -d '{"agent_id":"agent-42","category":"software","payload":{"items":["Go"]}}'
```

The response is HTTP 202 with `{"status":"accepted"}`. The memory adapter stores snapshots until the process exits. Press Ctrl+C to stop the server.

## Use PostgreSQL

`internal/infrastructure/postgres` contains the SQL adapter and transaction. To use it, open `*sql.DB` with a registered PostgreSQL driver and pass `postgres.NewInventoryRepository(db)` to `app.NewHTTPHandler` in the composition root. The example does not include driver configuration or migrations; the database must have `inventory.snapshots(agent_id, category, payload)`.
