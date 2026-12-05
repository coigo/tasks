# AGENTS.md

## Project Overview

Task management system with Go backend (Gin + sqlc + PostgreSQL) and React frontend (Vite + Tailwind + React Router).

## Key Commands

### Backend
```bash
cd api
go run ./cmd/main           # Run API (migrations auto-apply on first run)
go build ./...              # Build
go test ./internal/architecture/  # Architecture fitness tests (run after ANY backend change)
go run github.com/sqlc-dev/sqlc/cmd/sqlc@latest generate  # Regenerate sqlc queries after .sql changes
```

### Frontend
```bash
cd web
npm install
npm run dev                 # Development server
npm run build               # Production build (tsc -b && vite build)
npm run lint                # Run oxlint
```

### Infrastructure
```bash
docker compose up -d       # Start PostgreSQL (port 5433) and MinIO (port 9000)
```

## Architecture Notes

### Backend Structure (by domain, layers inside each domain)
Code lives in `api/internal/domain/<dominio>/` with domains `auth`, `usuarios`, `projetos`, `tarefas` (situação, tipo, histórico, anexo, relatório), `fila` and `mcp`. Each domain has three Go packages:
- `handler/` — HTTP handlers (Gin), `*Handler.go`
- `service/` — Business logic, `*Service.go`
- `repository/` — `queries.sql`, the sqlc-generated code (`db.go`, `models.go`, `queries.sql.go`, `copyfrom.go`) and `ports.go` (hand-written interfaces the domain's services depend on, implemented by the generated `Queries`)
- Dependency direction: `handler` -> `service` -> `repository`. Handlers never touch the repository.
- A domain never uses another domain's repository. If it needs a lookup (e.g. `GetProjetoById`), it declares its own copy of the query in its `repository/queries.sql`. Types are intentionally duplicated per domain.
- A domain may import another domain's `service` (e.g. `fila` uses `tarefas/service`, everything uses `auth/service`). Cross-domain imports use aliases like `authservice`. Avoid import cycles.
- Shared: `models/` (GORM), `middleware/`, `utils/`, `llm/`, `storage/`, `config/`, `container/` (wiring)
- `database/migrations/` — Goose migrations (single schema shared by all sqlc blocks)

### Architecture Fitness Tests (mandatory)
`api/internal/architecture/architecture_test.go` enforces the structure above. It runs in milliseconds, needs no database, and only reads files and imports.
- Run `cd api && go test ./internal/architecture/` after any change under `api/` (moving/creating files, imports, `queries.sql`, `sqlc.yaml`) and before reporting the task as done.
- It checks: allowed folders in `internal/`; domain layout (only `handler/`, `service/`, `repository/`, no subfolders); file naming (`*Handler.go`, `*Service.go`, repository files); package name == layer; import direction (`handler -> service -> repository`, never another domain's repository/handler, no `container` imports from domains); no gin/net/http/middleware in service/repository; `sqlc.yaml` blocks match domains; generated sqlc files are in sync with `queries.sql`.
- If a test fails, fix the CODE to follow the structure. Do NOT edit, loosen or delete the rules to make it pass. If you think a rule is wrong or a new folder/file type is needed, stop and ask the user.

### Frontend Structure
- `pages/` — Route components
- `components/` — Reusable UI components
- `hooks/` — Custom React hooks
- `services/api.ts` — Axios API client
- `constants/` — App constants (e.g., `coresSituacao.ts` for situation colors)

### Generated Code
- `api/internal/domain/<dominio>/repository/{db,models,queries.sql,copyfrom}.go` — sqlc generates these from the domain's `repository/queries.sql` (config in `api/sqlc.yaml`, one block per domain)
- Do NOT edit generated files manually; edit the domain's `repository/queries.sql` and run `sqlc generate`
- New domain with queries: add a block to `api/sqlc.yaml`

## Critical Conventions

### Database
- All database field names use `snake_case` (e.g., `situacao_id`, `criado_em`)
- All Go struct fields use `camelCase` (e.g., `SituacaoID`, `CriadoEm`)
- JSON responses use `camelCase` for fields (set in struct tags)

### Naming
- All code, tables, and columns use Brazilian Portuguese names
- Examples: `Tarefa`, `Situacao`, `CriadoEm`, `ResponsavelID`

### Local Storage
- Use `hooks/useLocalStorage.ts` for app settings (key: `app-settings`)
- Settings interface is `AppSettings` — add new settings there to avoid duplication

## Common Issues

### Build Failures After DB Changes
If you modify a domain `queries.sql`, regenerate:
```bash
cd api && go run github.com/sqlc-dev/sqlc/cmd/sqlc@latest generate
```

### Frontend Type Errors
- Pre-existing errors in `TarefaDetail.tsx` (camelCase vs snake_case form field mismatch) are known issues, not from recent changes
- Run `npm run build` to verify; `npm run dev` may still work

### Drag-and-Drop (Kanban)
- Uses `@dnd-kit/core` and `@dnd-kit/sortable`
- Column droppable IDs use prefix `column-` (e.g., `column-1`)
- Card IDs are raw task IDs
- Activation distance: 20px to prevent accidental drags

## Environment

- API: `http://localhost:8080`
- Frontend: `http://localhost:5173`
- PostgreSQL: `localhost:5433` (DB: `tasks`, User: `tasks`, Pass: `tasks`)
- MinIO: `localhost:9000` (console at `localhost:9001`)
- Default admin: `admin` / `teste123`

## Testing Features
- Backend auto-creates admin user on first run
- Only test suite: architecture fitness tests (`go test ./internal/architecture/`); no functional tests
