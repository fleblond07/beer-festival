# 🍺 Festivals de Bière - Beer Festival Tracker

Beers, for everyone. That's the idea behind the website, register and share every beer festival or any type of event beer-related in France.

# Technical details:
Feel free to run a copy of this website, below instruction on features and how to run it!

## Features

- Next festival highlight
- Interactive Leaflet map
- Festival and brewery browsing
- Admin login and festival creation
- Go backend API
- Vue frontend
- Dockerized Postgres persistence

## Quick Start

### Prerequisites

- Node.js 22.x or higher
- npm 10.x or higher
- Go 1.21.1 or higher for local backend development
- Docker and Docker Compose for the full stack

### Configure environment

Copy `.env.example` to `.env` and fill in the required values before starting anything:

```bash
cp .env.example .env
```

- `POSTGRES_DB`, `POSTGRES_USER`, `POSTGRES_PASSWORD` - required, used to initialize Postgres
- `DATABASE_URL` - required, Postgres connection string for the backend
- `JWT_SECRET` - required, HMAC secret used to sign bearer tokens
- `SCRAPER_TOKEN` - optional, at least 32 characters; enables scraper submissions to the review queue
- `ADMIN_EMAIL`, `ADMIN_PASSWORD` - optional; set both to have Docker create/update an admin user on first init

`docker-compose` reads `.env` from the project root automatically. When running the backend outside Docker (`make backend`), export `DATABASE_URL`, `JWT_SECRET`, and optionally `PORT` in your shell instead.

### Installation

```bash
make install
```

### Start Postgres

The backend needs a reachable Postgres instance, including for local (non-Docker) backend development:

```bash
docker-compose up -d postgres
```

### Run the app

```bash
make dev

# Or start them separately:
make backend
make frontend
```

### Docker Compose (full stack)

With `.env` configured as above:

```bash
docker-compose up --build

docker-compose down
```

This starts:

- Postgres on `localhost:5432`
- Backend on `http://localhost:1337`
- Frontend on `http://localhost:1338`

The admin user is created only when the Postgres volume is initialized and `ADMIN_EMAIL`/`ADMIN_PASSWORD` are both set. For an existing volume, insert or update the `users` table manually.

## Build the frontend

```bash
make build
```

This builds only the frontend (`frontend/dist`); the Go backend is run with `go run .` or built separately with `go build`.

## Testing

```bash
make test
```

## Project Structure

```text
beer-festival/
├── db/                # Postgres initialization SQL
├── frontend/          # Vue.js frontend application
├── backend/           # Go backend API
├── scraper/           # Festival scraper bot (Claude Code + French geocoder)
├── scripts/           # Data transfer utilities
└── Makefile           # Build and development commands
```

## Festival scraper

`scraper/` finds upcoming editions of known festivals and new festivals in France. It reads the festivals from the API, asks Claude Code (headless, web search and fetch only) for dates that are written on a page it fetched, checks them, geocodes the city with the French government geocoder (`data.geopf.fr`), matches them against known festivals and prints a report. With `-submit` it sends new festivals and new dates to the review queue at `/admin`, using `SCRAPER_TOKEN`; nothing is published until you approve it there. Rejected suggestions are remembered and never come back.

```bash
make scraper                       # against https://api.festival-biere.fr
cd scraper && go run . -json       # machine-readable report
cd scraper && go run . -recheck-all -model opus
```

It needs the `claude` CLI logged in, or `CLAUDE_CODE_OAUTH_TOKEN` from `claude setup-token`. Options: `-api` (`BEER_API_URL`), `-model` (`CLAUDE_MODEL`, default `sonnet`), `-batch`, `-parallel`, `-timeout`, `-min-confidence`, `-months`, `-budget`, `-recheck-all`. By default only festivals whose last edition is over are rechecked.

## Backend API

- `GET /api/festivals` - Returns all festivals
- `GET /api/breweries` - Returns all breweries
- `GET /api/festivals/{id}/breweries` - Returns breweries for a festival
- `POST /api/auth/login` - Logs in with local Postgres users
- `GET /api/auth/verify` - Verifies a bearer token
- `POST /api/festivals/create` - Creates a festival; requires bearer token
- `POST /api/suggestions` - Scraper submits festival suggestions; requires `SCRAPER_TOKEN` as bearer token
- `GET /api/suggestions?status=pending` - Review queue (`pending`, `approved`, `rejected`); requires admin bearer token
- `POST /api/suggestions/{id}/approve` and `/reject` - Approve (creates the festival or applies the new dates) or reject; requires admin bearer token
- `GET /health` - Health check endpoint

## Configuration

- `PORT` - Backend port
- `ALLOWED_ORIGINS` - CORS origins, comma-separated or `*`
- `DATABASE_URL` - Postgres connection string
- `JWT_SECRET` - HMAC secret used to sign bearer tokens
- `ADMIN_EMAIL` - Optional Docker init or transfer-script admin email
- `ADMIN_PASSWORD` - Optional Docker init or transfer-script admin password

## Static public pages

The production Node process builds a static snapshot at startup and every 15 minutes.
It uses the Vue routes, components and metadata from the client build. Each public
request reads finished HTML from memory. Vue hydrates it with the embedded data.
The admin and login screens remain client-only.

From `frontend/`, run `npm ci`, set `VITE_API_URL` to the browser-facing API,
then run `npm run build` and `API_URL=http://localhost:1337 npm start`.
Open port 1338. The container uses `http://backend:1337` on the Compose network.
Set `SITE_URL` for a different canonical origin. Run `npm run test:static` after
building to test generation and refresh with a local fixture API.

The server swaps snapshots only after every page succeeds. On failure it retries
after one minute and keeps the previous snapshot for up to 24 hours. Without
a valid snapshot the public pages return HTTP 503 with Retry-After. A restart
requires the backend to be reachable. Use GET / to check readiness.
