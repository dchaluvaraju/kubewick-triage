# Durable tasks in PostgreSQL (proposed)

Prefer PostgreSQL over CRDs for transactional idempotency and task/audit queries without granting the reasoning identity cluster write access. Phase 0 stores nothing durable; database version, migrations, encryption, retention and deployment require validation before orchestration begins.
