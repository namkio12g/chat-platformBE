Chat Platform BE (Prototype)

Minimal prototype backend using Gin (HTTP/JSON) and gRPC, with in-memory repositories for users and chat. Config via YAML + env overrides.

Prerequisites
- Go 1.21+
- Buf CLI for protobuf generation (`https://buf.build`)
- `protoc-gen-go` and `protoc-gen-go-grpc` on PATH

Install protobuf plugins:
```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

Configuration
Default config at `config/config.yaml`:
```yaml
http:
  host: 0.0.0.0
  port: 8080
grpc:
  host: 0.0.0.0
  port: 50051
database:
  dsn: "postgres://postgres:postgres@localhost:5432/chat?sslmode=disable"
```
Overrides (env vars): `APP_CONFIG`, `HTTP_HOST`, `HTTP_PORT`, `GRPC_HOST`, `GRPC_PORT`, `DATABASE_DSN`.

Examples:
```bash
# Use defaults
go run ./cmd

# Override ports
HTTP_PORT=8081 GRPC_PORT=50061 go run ./cmd

# Custom config file
APP_CONFIG=./config/config.yaml go run ./cmd
```

Generate gRPC code
Proto files live under `proto/`. Use Buf to generate Go stubs into the repo root per `proto/buf.gen.yaml`.
```bash
cd proto
buf generate
```

Run the servers
```bash
go run ./cmd
```
- HTTP (Gin): `http://localhost:8080`
- gRPC: `localhost:50051`

HTTP endpoints (prototype)
- Health: `GET /healthz`
- Users:
  - `GET /api/v1/users`
  - `POST /api/v1/users` body: `{ "email": "a@b.com", "username": "alice" }`
  - `GET /api/v1/users/:id`

Quick test
```bash
curl http://localhost:8080/healthz
curl -X POST http://localhost:8080/api/v1/users \
  -H "Content-Type: application/json" \
  -d '{"email":"a@b.com","username":"alice"}'
curl http://localhost:8080/api/v1/users
```

gRPC health check
With `grpcurl` (`https://github.com/fullstorydev/grpcurl`):
```bash
grpcurl -plaintext localhost:50051 grpc.health.v1.Health/Check
```

Project layout (key dirs)
- `cmd/`: app bootstrap and entrypoint
- `config/`: YAML config and loader
- `internal/models`: domain models
- `internal/repositories`: in-memory repos
- `internal/services`: business logic
- `proto/`: protobuf definitions and Buf configs

Notes
- Persistence is in-memory only (prototype). Replace repos with database-backed implementations later.
- gRPC reflection is enabled for local development.



