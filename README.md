# Go Clean API

A production-ready Go API boilerplate using Clean Architecture with Fiber, GORM, and PostgreSQL. Includes JWT auth, bookmark management with tags, and structured logging.

## Stack

| Technology | Purpose |
|------------|---------|
| Go 1.22 | Runtime |
| [Fiber](https://gofiber.io/) | HTTP framework |
| [GORM](https://gorm.io/) | ORM |
| PostgreSQL | Database |
| JWT (golang-jwt) | Authentication |

## Features

| Feature | Status |
|---------|--------|
| Clean Architecture | ✅ |
| JWT Authentication | ✅ |
| Bookmark Management | ✅ |
| Tags with many-to-many | ✅ |
| GORM + PostgreSQL | ✅ |
| Input Validation (go-playground/validator) | ✅ |
| Structured Logging (logrus) | ✅ |
| Docker + Docker Compose | ✅ |
| Graceful Shutdown | ✅ |
| Unit Tests | ✅ |

## Quick Start

### Prerequisites

- Go 1.22+
- PostgreSQL (or Docker)

### Run Locally

```bash
# Configure
cp .env.example .env

# Start (uses make run)
make run
```

### Run with Docker

```bash
make docker-up
```

## API Endpoints

### Auth

| Method | Endpoint | Description | Auth |
|--------|----------|-------------|------|
| POST | `/api/auth/register` | Register new user | No |
| POST | `/api/auth/login` | Login | No |
| GET | `/api/profile` | Get profile | Yes |

### Bookmarks

| Method | Endpoint | Description | Auth |
|--------|----------|-------------|------|
| GET | `/api/bookmarks` | List bookmarks | Yes |
| POST | `/api/bookmarks` | Create bookmark | Yes |
| GET | `/api/bookmarks/:id` | Get bookmark | Yes |
| PUT | `/api/bookmarks/:id` | Update bookmark | Yes |
| DELETE | `/api/bookmarks/:id` | Delete bookmark | Yes |

### Tags

| Method | Endpoint | Description | Auth |
|--------|----------|-------------|------|
| GET | `/api/tags` | List all tags | Yes |
| POST | `/api/tags` | Create tag | Yes |
| PUT | `/api/tags/:id` | Update tag | Yes |
| DELETE | `/api/tags/:id` | Delete tag | Yes |

## Project Structure

```
.
├── cmd/
│   ├── web/                 # HTTP server entry point
│   └── worker/              # Background worker (Kafka stubs)
├── internal/
│   ├── config/              # Viper config + DB init + logger
│   ├── delivery/http/      # Fiber handlers + router + middleware
│   ├── entity/              # Domain models (User, Bookmark, Tag)
│   ├── model/               # Request/Response DTOs
│   ├── repository/         # Data access layer (GORM)
│   └── usecase/            # Business logic
├── pkg/
│   ├── errs/               # Custom error types with codes
│   └── response/           # API response helpers
└── .docs/
    └── feature-plan.md     # Feature planning doc
```

## Architecture

```
Request → Handler (delivery) → UseCase (business) → Repository (data) → Database
                            ↓
                      JWT Middleware
```

Layers follow Clean Architecture:
- **entity/** — Domain models, no external dependencies
- **repository/** — GORM data access, implements repository interfaces
- **usecase/** — Business logic, depends on repository interfaces
- **delivery/** — HTTP handlers, depends on use case interfaces

## Development

All commands use `make`:

```bash
make run              # Start server
make build           # Build binaries to ./bin/
make docker-up        # Docker Compose up
make docker-down      # Docker Compose down
make docker-logs      # View Docker logs
make lint             # golangci-lint
make lint-fix         # golangci-lint --fix
make fmt              # gofmt + goimports
make test             # Run tests
make test-coverage    # Tests with coverage HTML
make clean            # Remove build artifacts
```

## Environment Variables

```env
APP_HOST=0.0.0.0
APP_PORT=3000
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=go_clean
JWT_SECRET=your-secret-key-here
JWT_EXPIRES_IN=24h
```

## Response Format

All responses follow this structure:

```json
{
  "success": true,
  "data": { ... },
  "error": null
}
```

Error responses:

```json
{
  "success": false,
  "data": null,
  "error": {
    "code": "NOT_FOUND",
    "message": "bookmark not found"
  }
}
```

## License

MIT
