Foodiary
========

A small web application for tracking food entries (work in progress). This repository is written in Go and uses MySQL for persistence. Migrations are managed with Atlas. The project includes Docker Compose files to run a local MySQL instance and a separate test MySQL instance.

Table of contents
-----------------

- Project overview
- Tech stack
- Prerequisites
- Environment variables
- Development setup
  - Database with Docker Compose
  - Loading environment variables
  - Running the application
- Database migrations (Atlas)
- Tests
- Project layout
- Troubleshooting
- Contributing
- License

Project overview
----------------

This repository contains a Go web server (in `cmd/web`) with internal packages for models, validation, and utilities. The app expects a MySQL database and uses Atlas migration files stored under `db/migrations`.

Tech stack
----------

- Go (see `go.mod` for required version and modules)
- MySQL (Docker images provided in `docker-compose.yml` and `docker-compose.test.yml`)
- Atlas (for database migrations)
- node + prettier (dev dependency used only for formatting templates)

Prerequisites
-------------

- Go (matching or newer than the version declared in `go.mod`)
- Docker & Docker Compose (or `docker compose` plugin)
- Atlas CLI (optional for applying migrations directly)
- git

Environment variables
---------------------

This project relies on a `.env` file at the project root to provide database credentials for local development and tests. Example variables that the project uses (the repository includes a sample `.env`):

- MYSQL_ROOT_PASSWORD
- MYSQL_DATABASE
- MYSQL_USER
- MYSQL_PASSWORD
- DB_PORT

- TEST_MYSQL_ROOT_PASSWORD
- TEST_MYSQL_DATABASE
- TEST_MYSQL_USER
- TEST_MYSQL_PASSWORD
- TEST_MYSQL_PORT

These variables are referenced in:

- `docker-compose.yml` (for the local DB service)
- `docker-compose.test.yml` (for the test DB service)
- `db/atlas.hcl` (Atlas environment blocks `local` and `test` now read from env vars)

Important: the application reads the environment at process startup. The repository includes `github.com/joho/godotenv` in `go.mod`, so the app can be configured to load a `.env` file locally if desired, but many dev workflows export the `.env` into the shell before running commands.

Development setup
-----------------

1. Clone the repository

   git clone <repo-url>
   cd foodiary

2. Create or review `.env`

   There's a `.env` in the project root with sample values. Adjust the values if you need different credentials or ports.

3. Start MySQL with Docker Compose (local DB)

   - Using the default compose file (local DB):
     docker compose up -d db

   - For the test database (used by tests or CI), run:
     docker compose -f docker-compose.test.yml up -d test-db

   The compose files use environment variable substitution — ensure the variables referenced in `.env` are exported into your shell before invoking `docker compose` or the variables will be treated as missing.

4. Load environment variables into your shell (examples)

   - POSIX (bash / zsh):
     set -a; source .env; set +a

   - Alternative tools:
     - direnv
     - dotenv CLI: `dotenv -f .env -- <command>`

Running the application
-----------------------

With the DB running and environment variables loaded, run the server from the project root:

- Run directly:
  set -a; source .env; set +a
  go run ./cmd/web

- Build and run:
  set -a; source .env; set +a
  go build -o ./result/bin/foodiary ./cmd/web
  ./result/bin/foodiary

The server will read configuration from environment variables at startup. Check `cmd/web` for additional flags or startup behavior.

Database migrations (Atlas)
---------------------------

Migrations are stored under `db/migrations` with subfolders `core` and `test`.

Two ways to apply migrations:

1) Using Atlas CLI with an explicit URL (recommended for exact control):

   - Export a full connection string into an environment variable, for example:
     export FOODIARY_DB_URL="mysql://$MYSQL_USER:$MYSQL_PASSWORD@tcp(127.0.0.1:$DB_PORT)/$MYSQL_DATABASE"

   - Apply migrations:
     atlas migrate apply -path "file://db/migrations/core" -url "$FOODIARY_DB_URL"

   Replace the path and URL for the test DB when needed.

2) Using the `db/atlas.hcl` configuration (this repo contains `local` and `test` env blocks that read from environment variables):

   - Ensure those environment variables are exported (see "Load environment variables" above).
   - Run Atlas using the environment name defined in `db/atlas.hcl`.
     The precise command for using the atlas config may depend on your installed Atlas version; consult `atlas -h` or the official docs. If your Atlas version supports specifying environment from the config file, you can use the config to resolve the URL from env vars.

Notes:
- Atlas CLI flags and behavior may change between versions. If you hit issues, use the direct `-url` + `-path` approach above.

Tests
-----

Unit tests are standard `go test` tests. Some tests rely on a running test DB. Example flow to run tests that depend on the database:

1. Start the test DB:

   docker compose -f docker-compose.test.yml up -d test-db

2. Export test environment variables:

   set -a; source .env; set +a

   (Make sure the TEST_* variables are present and point to the test DB port.)

3. Run tests:

   go test ./...

If tests require migrations to be applied to the test DB first, run the migrations against the test database before running tests.

Formatting and linters
----------------------

- The repository includes Prettier dev dependencies to help format HTML templates if needed.
- Use `gofmt` / `go vet` and `golangci-lint` (not included) as you prefer.

Project layout
--------------

- cmd/web: application entry point
- internal: internal packages (models, validator, etc.)
- db: migrations and `atlas.hcl`
- ui: static assets and templates
- docker-compose.yml: local DB compose file
- docker-compose.test.yml: test DB compose file

Troubleshooting
---------------

- "Variable not set" in Docker Compose: make sure you exported `.env` or use an env file when running compose (some compose versions accept `--env-file`).

- Atlas cannot connect: verify the DB is running and environment variables (or the full URL) are correct. Use `mysql` CLI or `mysqladmin ping` to check connectivity.

- Tests failing due to DB: ensure the test DB is running on the expected port (`TEST_MYSQL_PORT`) and that migrations & seeds (if needed) have been applied.

