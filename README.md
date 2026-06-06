# Go Clean Architecture

Base project for **Go** with **Clean Architecture** and configurable database support (MySQL, PostgreSQL, MongoDB).

## Architecture
```
cmd/server/           # Entry point
internal/
├── config/           # Configuration from .env
├── domain/           # Entities, Repository interfaces
├── application/      # Use cases
├── infrastructure/   # Database (GORM), Repository implementations
└── presentation/     # Handlers, Router, Middleware
```

## Quick Start
```bash
git clone https://github.com/faizalardhi16/go-clean-arch.git
cd go-clean-arch
cp .env.example .env
go mod tidy
make run
```

## Docker
```bash
make docker
# API: http://localhost:8080
```

## Database
Edit `.env`: `DATABASE_TYPE=mysql|postgresql`

## Commands
| Command | Description |
|---------|-------------|
| `make run` | Run server |
| `make build` | Build binary |
| `make test` | Run tests |
| `make docker` | Docker up |

## License: MIT
