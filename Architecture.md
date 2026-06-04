# Project Architecture

This project follows a **Hexagonal Architecture** (also known as **Ports & Adapters**). This architecture isolates the core business logic from external concerns (HTTP frameworks, databases, etc.) by defining explicit boundaries through interfaces called **Ports**.

## Key Concepts

| Concept      | Location                                           | Responsibility                                   |
| ------------ | -------------------------------------------------- | ------------------------------------------------ |
| **Domain**   | `internal/core/domain/`                            | Pure business structs, rules, validation, errors  |
| **Port**     | `internal/core/port/`                              | Interfaces defining how the core communicates     |
| **Service**  | `internal/core/service/`                           | Use-case implementations (business orchestration) |
| **Entity**   | `internal/adapter/repository/postgres/entity/`     | DB-mapped structs for SQL row scanning            |
| **Handler**  | `internal/adapter/handler/http/`                   | HTTP handlers, DTOs, routing (Gin)                |
| **Infra**    | `infrastructure/`                                  | Config, DB connection, migrations                 |

## Dependency Rule

The most important rule: **dependencies always point inward**.

```
Adapters → Core ← Infrastructure
               ↑
           cmd/api (Composition Root)
```

- **Core** (`domain/`, `port/`, `service/`) imports **nothing** from `adapter/` or `infrastructure/`.
- **Adapters** implement or consume Core's port interfaces.
- **`cmd/api/main.go`** is the **Composition Root** that wires everything together.

## Directory Structure & Responsibilities

### 1. Core — Domain (`internal/core/domain/`)
Pure business data structures and rules. No JSON, DB, or framework tags. This is the "lingua franca" that all layers communicate through.

### 2. Core — Ports (`internal/core/port/`)
Go interfaces that define how the application communicates:
- **Input Ports** (`input.go`): Service interfaces called by driving adapters (HTTP handlers).
- **Output Ports** (`output.go`): Repository interfaces implemented by driven adapters (PostgreSQL).

### 3. Core — Service (`internal/core/service/`)
Use-case implementations. Orchestrate business logic by consuming output ports and being consumed through input ports. No framework dependencies.

### 4. Adapter — HTTP Handler (`internal/adapter/handler/`)
Driving (primary) adapter. Receives HTTP requests, converts them into service calls, and formats responses:
- **`http/`**: Gin handlers, router setup.
- **`http/dto/`**: Request/Response DTOs with JSON tags and domain↔DTO mappers.
- **`middleware/`**: HTTP middleware (Logger, CORS, Recovery).

### 5. Adapter — Repository (`internal/adapter/repository/postgres/`)
Driven (secondary) adapter. Implements output port interfaces using PostgreSQL:
- **`entity/`**: DB-mapped structs for SQL scanning.
- **`mapper.go`**: Converts between `entity.Example` ↔ `domain.Example`.
- **`example.go`**: Repository implementation + health checker.

### 6. Infrastructure (`infrastructure/`)
Cross-cutting concerns:
- **`config/`**: Environment variable loading.
- **`database/`**: PostgreSQL connection management and migrations.

### 7. Entry Point (`cmd/api/main.go`)
The Composition Root. Wires all dependencies:
```
Config → DB → Repository (adapter) → Service (core) → Handler (adapter) → Router
```

## Request Flow

```
Client → HTTP Handler → [Input Port] → Service → [Output Port] → Repository → DB
                ↓                                       ↓               ↓
           Request DTO                            domain.Example    entity.Example
                                                       ↑               ↑
                                                   (mapper)        (SQL scan)
           Response DTO ← domain.Example ← Service ← domain.Example ← (mapper)
```

1. **Client** sends an HTTP request.
2. **Handler** binds the JSON body to a Request DTO and calls the Service via an **Input Port** using primitive types.
3. **Service** applies business rules (from `domain/`) and calls the Repository via an **Output Port**.
4. **Repository** executes SQL, scans into `entity.Example`, maps to `domain.Example`, and returns.
5. **Service** returns `domain.Example` to the Handler.
6. **Handler** maps `domain.Example` to a Response DTO and sends JSON back to the Client.

## Advantages
- **Framework Independence**: Core business logic has zero dependency on Gin, SQL, or any framework.
- **Testability**: Mock any port interface to unit test services without a real database or HTTP server.
- **Flexibility**: Swap PostgreSQL for another DB, or Gin for another framework, by writing a new adapter — core logic stays untouched.
- **Clear Boundaries**: The dependency rule prevents accidental coupling between layers.
