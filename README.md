# go-sms-stress — Value Storage Service

## Overview
- Minimal HTTP service to store simple values in Postgres using `Gin` and `GORM`.
- Endpoint accepts JSON, persists to the `value_store` table, and returns the stored record.

## Architecture & Flow
- `main.go`
  - Initializes database with `database.Connect()`.
  - Starts a `Gin` server on `:8080`.
  - Registers `POST /store` to persist values.
- `database/database.go`
  - Connects to Postgres via `gorm.io/driver/postgres`.
  - Runs `AutoMigrate` on `models.ValueStore`.
  - Exposes a global `database.DB` for handlers.
- `models/value_store.go`
  - Defines the `ValueStore` model: `ID`, `Value`, `CreatedAt`.
- `handlers/store.go`
  - Validates input JSON.
  - Writes a new `ValueStore` record via `database.DB.Create`.
  - Responds with the stored entity.

## Endpoints
- `POST /store`
  - Request body: `{"value": "your text here"}`
  - Success: `200 OK` with `{"message":"stored","data":{"ID":..., "Value":"...", "CreatedAt":"..."}}`
  - Errors:
    - `400 Bad Request` if `value` is missing or invalid
    - `500 Internal Server Error` if the database write fails

## Data Model
- `ValueStore`
  - `ID` (`uint`, primary key)
  - `Value` (`text`, required)
  - `CreatedAt` (`timestamp`, auto-generated)

## Setup
- Postgres running locally (default DSN in `database/database.go`):
  - `host=localhost user=keerthanap password=yourpassword dbname=mydb port=5432 sslmode=disable`
- Create database `mydb` and user `keerthanap` or update the DSN to match your environment.

## Configuration
- Recommended to use environment variables instead of hardcoded DSN:
  - `PG_HOST`, `PG_USER`, `PG_PASSWORD`, `PG_DB`, `PG_PORT`
- Example DSN pattern:
  - `host=$PG_HOST user=$PG_USER password=$PG_PASSWORD dbname=$PG_DB port=$PG_PORT sslmode=disable`

## Run
```bash
cd /Users/keerthanap/Documents/twilio/go-sms-stress
go mod tidy
go run .
# In another terminal:
curl -X POST http://localhost:8080/store \
  -H 'Content-Type: application/json' \
  -d '{"value":"hello world"}'
```

## Go Modules (Value Storage Only)
- Required direct dependencies:
  - `github.com/gin-gonic/gin` — HTTP server and routing
  - `gorm.io/gorm` — ORM
  - `gorm.io/driver/postgres` — Postgres driver for GORM
- Add and tidy:
```bash
cd /Users/keerthanap/Documents/twilio/go-sms-stress
go get github.com/gin-gonic/gin gorm.io/gorm gorm.io/driver/postgres
go mod tidy
```
- Minimal `go.mod` snippet:
```txt
module twilio

go 1.24.1

require (
  github.com/gin-gonic/gin v1.11.0
  gorm.io/gorm v1.31.1
  gorm.io/driver/postgres v1.6.0
)
```

## Troubleshooting
- `could not import gorm.io/driver/postgres`: run `go get gorm.io/driver/postgres gorm.io/gorm` at the module root, then `go mod tidy`.
- DB connect fails: verify DSN, Postgres is running, user/password correct, and `dbname` exists.
- `models` import error: ensure module path is `twilio` and code imports `twilio/models`.
