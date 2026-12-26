# iss-tracker-server

REST server exposing the current position of the International Space
Station, using the public [wheretheiss.at](https://wheretheiss.at/w/developer) API.

DevOps/CI-CD learning project: the business logic is deliberately simple,
the point is the pipeline that builds, tests and deploys this service.

## Architecture

Hexagonal architecture (ports & adapters):

- `internal/core/domain` — business entities, with no external dependency.
- `internal/core/port/in` and `internal/core/port/out` — interfaces defining
  what the domain exposes (inbound port) and what it needs (outbound port).
- `internal/core/service` — implements the inbound port, depends on the
  (injected) outbound port, no HTTP or network dependency.
- `internal/adapter/in/http` — inbound adapter: exposes the domain over REST.
- `internal/adapter/out/wheretheiss` — outbound adapter: implements the
  outbound port by calling the wheretheiss.at API.
- `internal/adapter/out/cache` — alternative outbound adapter: decorates
  another `PositionProvider` with an in-memory TTL cache.
- `cmd/server/main.go` — composition root: wires the concrete adapters to
  the domain and starts the HTTP server.

## Endpoints

- `GET /healthz` — health check.
- `GET /api/iss/position` — current ISS position (latitude, longitude,
  altitude, velocity, visibility, timestamp).

## Run locally

```bash
go run ./cmd/server
# PORT=8080 by default, UPSTREAM_BASE_URL to point at a stub in tests
curl -o - http://localhost:8080/healthz
curl -o - http://localhost:8080/api/iss/position
```

Responses are binary protobuf (`application/x-protobuf`, schema in
`proto/iss/v1/position.proto`). To read them in plain text, use the
[iss-tracker-client-cli](https://github.com/buloz/iss-tracker-client-cli) client.

## Tests and lint

```bash
go test ./... -cover
golangci-lint run
```

## Docker

```bash
docker build -t iss-tracker-server .
docker run --rm -p 8080:8080 iss-tracker-server
```
