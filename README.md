# iss-tracker-server

Serveur REST exposant la position courante de la Station Spatiale
Internationale, via l'API publique [wheretheiss.at](https://wheretheiss.at/w/developer).

Projet d'apprentissage DevOps/CI-CD : la logique métier elle-même est
volontairement simple, l'intérêt est le pipeline qui construit, teste et
déploie ce service.

## Architecture

Architecture hexagonale (ports & adapters) :

- `internal/core/domain` — entités métier, sans aucune dépendance externe.
- `internal/core/port/in` et `internal/core/port/out` — interfaces définissant
  ce que le domaine expose (port entrant) et ce dont il a besoin (port sortant).
- `internal/core/service` — implémente le port entrant, dépend du port
  sortant (injecté), aucune dépendance HTTP ou réseau.
- `internal/adapter/in/http` — adapter entrant : expose le domaine via REST.
- `internal/adapter/out/wheretheiss` — adapter sortant : implémente le port
  sortant en appelant l'API wheretheiss.at.
- `internal/adapter/out/cache` — adapter sortant alternatif : décore un autre
  `PositionProvider` avec un cache TTL en mémoire.
- `cmd/server/main.go` — composition root : câble les adapters concrets au
  domaine et démarre le serveur HTTP.

## Endpoints

- `GET /healthz` — health check.
- `GET /api/iss/position` — position courante de l'ISS (latitude, longitude,
  altitude, vitesse, visibilité, timestamp).

## Lancer en local

```bash
go run ./cmd/server
# PORT=8080 par défaut, UPSTREAM_BASE_URL pour pointer vers un stub en test
curl http://localhost:8080/healthz
curl http://localhost:8080/api/iss/position
```

## Tests et lint

```bash
go test ./... -cover
golangci-lint run
```

## Docker

```bash
docker build -t iss-tracker-server .
docker run --rm -p 8080:8080 iss-tracker-server
```
