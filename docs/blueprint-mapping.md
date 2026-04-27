# Nexus blueprint mapping

This repository now contains a runnable MVP foundation derived from `nexus-blueprint.html`.

## Implemented in this pass

- **Auth**: E.164 phone validation, OTP challenge generation/verification, session token issuance, first-device registration, and placeholder key generation.
- **Messaging**: Chat creation, encrypted message envelope storage, disappearing message expiry metadata, reply/media references, delivery status transitions, and chat pagination.
- **Media**: Encrypted media metadata storage, local presigned URL placeholder, upload confirmation, blurhash/dimensions/waveform metadata.
- **Profile sync**: Profile fetch/update and SHA-256 phone hash contact matching.
- **Key distribution**: Device prekey bundle endpoint with atomic one-time prekey consumption.
- **Super-Lock**: Locked chat flag and vault unlock flow using a hashed secret.
- **Schema**: PostgreSQL migration capturing users, devices, chats, members, messages, media, reactions, status stories, views, and one-time prekeys.

## Deferred production components

- Flutter client, native screenshot blocking, biometric APIs, and SQLCipher vault database.
- Real SMS provider integration (Twilio/Vonage), JWT signing keys, and refresh token persistence.
- PostgreSQL/Citus, Redis Cluster, Kafka, R2/S3, Cloudflare, Kubernetes, Prometheus/Grafana, Jaeger, Vault.
- Signal Protocol X3DH/Double Ratchet cryptography. The MVP stores client-provided ciphertext envelopes and models key distribution boundaries.
- WebSocket fan-out, Redis Pub/Sub routing, and WebRTC signaling/TURN infrastructure.

## Security notes

- Message bodies are represented as ciphertext strings; the service intentionally does not parse plaintext message content.
- Media upload requests require encrypted media keys and content hashes in the contract.
- Contact sync accepts phone-number hashes and only returns registered users.
- The current vault secret hash uses SHA-256 for a dependency-free MVP; production should use Argon2id as specified in the blueprint.
