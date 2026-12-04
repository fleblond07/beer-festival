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
- Frontend on `http://localhost:1338`, served by the Go web server in `frontend/server`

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
│   └── server/        # Go web server that serves the built frontend with SEO markup
├── backend/           # Go backend API
├── scripts/           # Data transfer utilities
└── Makefile           # Build and development commands
```

## Backend API

- `GET /api/festivals` - Returns all festivals
- `GET /api/breweries` - Returns all breweries
- `GET /api/festivals/{id}/breweries` - Returns breweries for a festival
- `POST /api/auth/login` - Logs in with local Postgres users
- `GET /api/auth/verify` - Verifies a bearer token
- `POST /api/festivals/create` - Creates a festival; requires bearer token
- `GET /health` - Health check endpoint

## Configuration

- `PORT` - Backend port
- `ALLOWED_ORIGINS` - CORS origins, comma-separated or `*`
- `DATABASE_URL` - Postgres connection string
- `JWT_SECRET` - HMAC secret used to sign bearer tokens
- `ADMIN_EMAIL` - Optional Docker init or transfer-script admin email
- `ADMIN_PASSWORD` - Optional Docker init or transfer-script admin password

## Web server and SEO

In production the built Vue app is served by a small Go server (`frontend/server`, standard library only) instead of a static file server. For every page it adds the title, meta description, canonical URL, Open Graph tags, schema.org JSON-LD and a plain HTML version of the content inside `#app`, so search engines and AI crawlers that do not run JavaScript still see the festivals. Vue replaces that content when it mounts.

- `GET /` - Upcoming festivals, `WebSite` and `ItemList` JSON-LD
- `GET /festival/{id}-{slug}` - Festival page with `Festival` and `BreadcrumbList` JSON-LD; `/festival/{id}` and outdated slugs redirect (301) to the canonical URL; ended festivals stay online
- `GET /brasseries` - Breweries with `ItemList` of `Brewery` JSON-LD
- `GET /sitemap.xml` and `GET /robots.txt`
- `/login`, `/admin` and unknown URLs are served with `noindex`; unknown URLs return a real 404
- Files from `dist` are served as-is, with long-lived caching for `/assets/`

API responses are cached in memory for 5 minutes, and the last good response is reused if the API fails. When there is no cached data and the API is unreachable, pages return 503 with `Retry-After` while still loading the app.

Server routes mirror `frontend/src/router/index.ts`: when you add a Vue route, add it to `frontend/server/site.go` as well, otherwise it is served as a 404. Titles and descriptions are built in `frontend/src/services/festivalSeo.ts` and `frontend/server/seo.go`; keep them in sync (both test suites check the same expected strings).

Web server configuration:

- `PORT` - Port to listen on (default `1338`)
- `API_URL` - Backend base URL (default `http://localhost:1337`; `http://backend:1337` in Docker Compose)
- `SITE_URL` - Public site URL used for canonical URLs, JSON-LD and the sitemap (default `https://festival-biere.fr`)
- `DIST_DIR` - Built frontend directory (default `dist`)

Run it locally against a running backend with `make web`.
