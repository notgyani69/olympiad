# Nexus MVP

Runnable backend foundation for the Nexus end-to-end encrypted messaging platform described in `nexus-blueprint.html`.

## What is included

- Go REST API for OTP auth, encrypted message envelopes, media upload metadata, profile sync, Signal-style key bundle lookup, and Super-Lock vault access.
- In-memory development store for fast local iteration.
- PostgreSQL schema draft in `migrations/001_initial_schema.sql`.
- OpenAPI contract in `api/openapi.yaml`.
- Blueprint mapping notes in `docs/blueprint-mapping.md`.

## Requirements

- Go 1.22+

## Run locally

```bash
go run ./cmd/nexus-api
```

The API listens on `:8080` by default. Override with:

```bash
NEXUS_ADDR=:9000 go run ./cmd/nexus-api
```

Health check:

```bash
curl http://localhost:8080/health
```

## Test

```bash
go test ./...
```

## API examples

Request OTP:

```bash
curl -X POST http://localhost:8080/auth/otp/request \
  -H 'Content-Type: application/json' \
  -d '{"phone_number":"+15551234567"}'
```

Create a chat:

```bash
curl -X POST http://localhost:8080/chats \
  -H 'Content-Type: application/json' \
  -d '{"chat_type":"direct","created_by":"usr_demo","is_locked":false}'
```

Store an encrypted message envelope:

```bash
curl -X POST http://localhost:8080/messages \
  -H 'Content-Type: application/json' \
  -d '{"chat_id":"cht_demo","sender_id":"usr_demo","message_type":"text","encrypted_body":"base64-ciphertext"}'
```

## Production roadmap

The attached blueprint describes a production system spanning Flutter, Go microservices, WebSockets, Redis, PostgreSQL/Citus, Kafka, R2/S3, Kubernetes, observability, and full Signal Protocol cryptography. This repository establishes the backend/API boundary and testable domain behavior first; see `docs/blueprint-mapping.md` for what is implemented versus deferred.