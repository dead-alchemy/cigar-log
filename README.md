# Cigar Log

A small self-hosted app for logging the cigars I smoke: the date, a rating out of 5, notes, and whether I'd buy it again.

It's a Go API and a React front end that build into one binary, with SQLite for storage.

## Run it

```sh
docker compose up --build -d
```

Then open http://localhost:8080. The database is kept in a Docker volume, so it survives rebuilds.

**There is no login.** Anyone who can reach the port can read and change the log, so keep it on a private network or behind something like Tailscale.

## Develop

You need Go 1.27 or later and Node 24. Run these in two terminals:

```sh
go run .                               # API on :8080
cd web && npm install && npm run dev   # front end on :5173, with live reload
```

Open http://localhost:5173. Vite passes `/api` requests to the Go server. Restart `go run .` after changing Go code.

Run the tests with `go test ./...`.

To build the single binary without Docker:

```sh
(cd web && npm ci && npm run build) && go build .
```

## API

| Endpoint | What it does | Status |
| --- | --- | --- |
| `POST /api/cigars` | Add a cigar | Done |
| `GET /api/cigars` | List cigars with average rating and last date smoked | To do (1) |
| `GET /api/cigars/{id}` | One cigar with all of its smokes | To do (2) |
| `POST /api/smokes` | Log a smoke | To do (3) |
| `GET /api/smokes` | Full history, newest first | To do (4) |
| `DELETE /api/smokes/{id}` | Delete a smoke | To do (5) |

Errors look like `{"error": "name is required"}`. Unfinished endpoints return 501.

### Building an endpoint

Each one has a `TODO(n)` comment on its handler in `internal/api`, and a test that is skipped for now.

1. Delete the `t.Skip` line in that endpoint's tests and watch them fail.
2. Write a method on `Store` in `internal/store` that runs the SQL.
3. Call it from the handler, following `createCigar`.
4. Run `go test ./...` until it passes.

## Layout

```
main.go               flags, startup, and shutdown
internal/api          routes and handlers
internal/store        data types, SQL, and migrations
web                   React app, embedded into the binary
```

## Settings

| Flag | Environment variable | Default |
| --- | --- | --- |
| `-addr` | `ADDR` | `:8080` |
| `-db` | `DB_PATH` | `cigar-log.db` (`/data/cigar-log.db` in Docker) |

## Back up

Don't copy the database file while the app is running, because recent writes may still be in a separate file. This makes a safe copy and downloads it:

```sh
docker compose exec cigar-log /cigar-log -backup /data/backup.db
docker compose cp cigar-log:/data/backup.db ./cigar-log-backup.db
```

`-backup` won't overwrite an existing file, so use a new name each time.

## License

MIT
