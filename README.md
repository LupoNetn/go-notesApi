# go-notesApi

A small REST API for notes — create, list, read, update, delete, with a pinned flag — built with Go, Gin, and MongoDB.

## Overview

`go-notesApi` is a focused CRUD service structured in layers: configuration loading, MongoDB connection management, a repository (data-access) layer, HTTP handlers, and route registration. It practises the standard shape of a Go backend — `cmd/` entrypoint, `internal/` packages, environment-based config, per-operation timeouts — on a deliberately simple domain.

## Features

- Full notes CRUD over HTTP/JSON
- `pinned` flag on notes, settable on create and update
- Required-field validation on `title` and `content` via Gin binding tags
- Health endpoint (`GET /health`)
- Environment-based configuration loaded from `.env` with fail-fast checks for missing variables
- MongoDB connection with startup ping and graceful disconnect on shutdown
- 5-second timeout on every repository operation; 10-second connect timeout

## Architecture

```mermaid
flowchart LR
    Client -->|HTTP JSON| Gin[Gin router<br/>internal/server]
    Gin --> H[notes handlers]
    H --> R[notes repository]
    R --> M[(MongoDB<br/>notes collection)]
    Cfg[config.Load<br/>.env] --> Main[cmd/api/main.go]
    Main --> Gin
    Main --> M
```

## Tech stack

- **Go** 1.25.5
- **Gin** v1.11.0 — HTTP framework
- **MongoDB Go driver** v1.17.6
- **godotenv** v1.5.1 — `.env` loading
- **Air** config (`.air.toml`) for live-reload development

## Project structure

```text
cmd/api/main.go            entrypoint: config → DB → router → serve
internal/
  config/config.go         env loading + validation
  db/mongo.go              connect/ping/disconnect
  server/router.go         Gin engine, route + health registration
  notes/
    note_model.go          Note model + create/update request types
    notes_routes.go        /notes route group
    notes_handler.go       HTTP handlers
    notes_repo.go          MongoDB data access
```

## Getting started

Prerequisites: Go 1.25.5 and a reachable MongoDB instance.

Create a `.env` file in the project root with the variables below, then run:

```bash
go run ./cmd/api
```

For live reload during development, an Air config is included (`.air.toml` builds `./cmd/api` into `tmp/`).

### Environment variables

Names only:

| Name | Purpose |
|---|---|
| `MONGO_URI` | MongoDB connection string (required) |
| `MONGO_DB_NAME` | Database name (required) |
| `PORT` | HTTP listen port (required) |

The committed `.env` also contains `MONGO_DB_USER_NAME` and `MONGO_DB_USER_PASSWORD`, which the code does not read directly.

## API

| Method | Path | Description |
|---|---|---|
| `GET` | `/health` | Health check |
| `POST` | `/notes` | Create a note (201) |
| `GET` | `/notes` | List all notes |
| `GET` | `/notes/:id` | Get a note by ObjectID |
| `PUT` | `/notes/:id` | Replace a note's title/content/pinned |
| `DELETE` | `/notes/:id` | Delete a note |

Create/update body:

```json
{
  "title": "Shopping list",
  "content": "Eggs, milk, bread",
  "pinned": true
}
```

Notes are stored in the `notes` collection with `title`, `content`, `pinned`, `created_at`, and `updated_at`.

## Testing

There are no automated tests in this repository yet.

## Design tradeoffs

- **Repository layer over handlers talking to Mongo directly** — handlers stay transport-only and the data access is swappable/testable, at the cost of more files for a tiny domain.
- **MongoDB over SQL** — a note maps naturally to a document and needs no migrations; the trade-off is no schema enforcement beyond the Go structs.
- **Fail-fast config** — missing env vars stop startup immediately rather than failing on first request.

## Limitations

- No authentication — all notes are global and world-readable/writable to anyone who can reach the API.
- No pagination, filtering, or sorting on `GET /notes`; pinned notes are not ordered first.
- Not-found is not distinguished: getting/updating a missing note returns `500`, and deleting a missing note returns `200` with `{"deleted": false}`.
- Update writes `updatedAt` while the model field is `updated_at`, so the stored timestamp field is inconsistent after an update.
- Listing an empty collection returns `{"notes": null}` rather than an empty array.
- No tests and no Docker setup.
