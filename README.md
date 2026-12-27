# Full-Stack Starter Template

A clean, minimal, reusable full-stack starter repository scaffold with a **Go + Fiber v3** `backend/` layout and a **React + TypeScript + Vite** `frontend/` layout.

## Folder Structure

```text
.
├── .github/
│   └── workflows/
│       └── ci.yml
├── .gitignore
├── Makefile
├── README.md
├── docker-compose.yml
├── render.yaml
├── backend/
│   ├── .env.example
│   ├── .gitignore
│   ├── .mockery.yaml
│   ├── Dockerfile
│   ├── go.mod
│   ├── cmd/
│   │   └── api/
│   ├── docs/
│   │   └── openapi.yaml
│   └── internal/
│       ├── app/
│       ├── auth/
│       ├── config/
│       ├── database/
│       ├── handler/
│       ├── middleware/
│       ├── mocks/
│       ├── models/
│       ├── repository/
│       ├── routes/
│       ├── service/
│       └── validator/
└── frontend/
    ├── .env.example
    ├── .gitignore
    ├── Dockerfile
    ├── index.html
    ├── nginx.conf
    ├── package.json
    ├── package-lock.json
    ├── tsconfig.json
    ├── vercel.json
    ├── vite.config.ts
    └── src/
        ├── App.tsx
        ├── index.css
        ├── main.tsx
        ├── api/
        │   ├── client.ts
        │   └── health.ts
        ├── assets/
        ├── components/
        ├── hooks/
        │   └── useHealth.ts
        ├── pages/
        │   └── HomePage.tsx
        ├── types/
        └── utils/
```

## Quick Start

1. Copy the environment templates if local `.env` files do not already exist:

   ```bash
   cp backend/.env.example backend/.env
   cp frontend/.env.example frontend/.env
   ```

2. Once your Go handlers/packages and React entry files are added, run the full stack via Docker Compose:

   ```bash
   make up
   ```

   Stop all containers:

   ```bash
   make down
   ```

## Make Commands

| Command | Description |
| --- | --- |
| `make tidy` | Run `go mod tidy` inside `backend/` |
| `make backend` | Run the Go API server (`go run ./cmd/api/main.go`) |
| `make frontend` | Start the Vite dev server (`npm run dev`) |
| `make vet` | Run `go vet ./...` inside `backend/` |
| `make build` | Build the backend binary (`backend/bin/api`) and frontend `dist/` |
| `make mocks` | Regenerate Go interface mocks into `backend/internal/mocks/` via `mockery` |
| `make up` | Build and start PostgreSQL, backend, and frontend via `docker compose up --build` |
| `make down` | Stop containers via `docker compose down` |

## Deployment

### Backend on Render (Render CLI)

`render.yaml` configures a Docker Web Service (`rootDir: backend`, `healthCheckPath: /health`, and env vars marked `sync: false`).

```bash
render login
render blueprints validate render.yaml
render blueprints launch
```

Supply `DATABASE_URL`, `FRONTEND_ORIGIN`, `ACCESS_SECRET`, and `REFRESH_SECRET` when prompted.

### Frontend on Vercel (Vercel CLI)

`frontend/vercel.json` configures the SPA rewrite fallback to `/index.html`.

```bash
cd frontend
vercel login
vercel link
vercel env add VITE_API_URL production
vercel --prod
```
