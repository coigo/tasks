# AGENTS.md

## Project Overview

Task management system with Go backend (Gin + pgx + PostgreSQL) and React frontend (Vite + Tailwind + React Router).

## Key Commands

### Backend
```bash
cd api
go run ./cmd/main           # Run API (migrations auto-apply on first run)
go build ./...              # Build
go test ./internal/architecture/  # Architecture fitness tests (run after ANY backend change)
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
Code lives in `api/internal/domain/<dominio>/` with domains `auth`, `usuarios`, `projetos`, `tarefas` (situação, tipo, histórico, anexo, relatório), `fila` and `mcp`. Domains use these Go packages:
- `handler/` — HTTP handlers (Gin), `*Handler.go`
- `service/` — Business logic, `*Service.go`
- `repository/` — `queries.sql` and `*Repository.go` implementations using sqlx (over the pgx pool)
- `model/` — domain-owned inputs, results, repository interfaces, and errors. These packages are independent of the app's internal packages and database driver. Structs carry `db:"snake_case"` tags for sqlx.
- Each table the domain uses has a base struct in `model/<Entidade>.go` mirroring all of its columns (e.g. `Tarefa`, `TarefaSituacao`, `Usuario`). Results that return a table row use the base struct; results with joined columns embed it (e.g. `TarefaDetalhada`). Secrets and internal columns (`senha`, `pesquisa`) use `json:"-"`. Only create a separate result struct when the shape really differs.
- Handlers call services. Services depend on interfaces in `model/`, and the container injects their repository implementations.
- A domain never uses another domain's repository. If it needs a lookup (e.g. `GetProjetoById`), it declares its own copy of the query in its `repository/queries.sql`. Types are intentionally duplicated per domain.
- Handlers and services can use another domain's services and their contracts. Cross-domain imports use aliases like `authservice`. Avoid import cycles.
- Shared: `middleware/`, `utils/`, `llm/`, `storage/`, `config/`, `container/` (wiring)
- `database/` — shared pgx query execution. Goose migrations live in `database/migrations/`.

### Architecture Fitness Tests (mandatory)
`api/internal/architecture/architecture_test.go` enforces the structure above. It runs in milliseconds, needs no database, and only reads files and imports.
- Run `cd api && go test ./internal/architecture/` after any change under `api/` and before reporting the task as done.
- It checks: allowed folders in `internal/`; domain layout (`handler/`, `service/`, `repository/`, `model/`, no subfolders); file naming and package names; import direction and contract independence; HTTP imports stay in handlers; named queries match their repository calls.
- If a test fails, fix the CODE to follow the structure. Do NOT edit, loosen or delete the rules to make it pass. If you think a rule is wrong or a new folder/file type is needed, stop and ask the user.

### Frontend Structure
- `pages/` — Route components
- `components/` — Reusable UI components
- `hooks/` — Custom React hooks
- `services/api.ts` — Axios API client
- `constants/` — App constants (e.g., `coresSituacao.ts` for situation colors)

### SQL Queries
- Keep all queries for a domain in `repository/queries.sql` with a `-- consulta: Nome` header before each statement.
- Repositories embed the SQL file and call the query by its declared name (`database.Buscar[T]`, `database.Listar[T]`, `r.consultas.Executar`). Parameters can be positional (`$1`) or bound to a single input struct with sqlx named parameters (`:nome_do_campo`, matching its `db` tag).
- Result columns are mapped to struct fields by name (`db` tag). Every selected column needs a matching field.
- sqlx rules: never use the Postgres `::` cast (write `CAST(:param AS tipo)`), and never put `:` in SQL comments. `go test ./internal/database/` enforces this.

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
- Run `go test ./...` from `api/` to check architecture and backend behavior.
