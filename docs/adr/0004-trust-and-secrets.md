# Separate inference and execution authority

Keep read-only agent credentials separate from a trusted gateway identity; MCP transport alone is not authorization. No credentials are loaded in Phase 0. Future secrets must come from a reviewed secret manager with restricted egress and TLS; never give a reasoning worker write tools or direct etcd access.
