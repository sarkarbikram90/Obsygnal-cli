# Obsygnal

Obsygnal is a modular, production-minded AI agent platform (MVP) scaffold.

This repository contains a multi-service full-stack system designed to run locally with Docker Compose.

Services included:

- `landing/` — Marketing site (Next.js, TypeScript)
- `web/` — Main app UI (Next.js, TypeScript)
- `backend/` — API + orchestration (Go + Gin)
- `agent/` — AI agent runtime (Python + FastAPI)
- `cli/` — Developer CLI (Go + Cobra)
- `db/` — Migrations (PostgreSQL)
- `shared/` — API contracts (OpenAPI)
- `infra/` — Docker Compose and observability configs

Quickstart (local, Docker required):

1. Copy env example:

```bash
cp .env.example .env
```

2. Build and start everything:

```bash
docker-compose up --build
```

3. Open services:

- Landing: http://localhost:3001
- Web app: http://localhost:3000
- Backend API: http://localhost:8080
- Agent: http://localhost:8000
- Prometheus: http://localhost:9090
- Grafana: http://localhost:3002

Project layout and where to start developing:

- See [landing](landing) for the marketing site.
- See [web](web) for the main UI showing tasks and agent activity.
- See [backend](backend) for the Go API. Start here for auth, tasks, and agent orchestration.
- See [agent](agent) for the Python AI runtime.
- See [cli](cli) for the developer CLI.
- See [db/migrations](db/migrations) for the DB schema and seed data.
- See [infra/prometheus](infra/prometheus) for observability config.

Architecture (high level):

```mermaid
flowchart LR
	subgraph Users
		U[User / CLI]
	end
	U -->|HTTP / WS| Web
	Web -->|API| Backend
	Backend -->|HTTP| Agent
	Backend -->|SQL| Postgres
	Backend -->|S3| MinIO
	Agent -->|metrics| Prometheus
```

For full developer instructions, run the services and inspect each service README in its folder.

