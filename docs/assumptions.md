# Decisions and unresolved placeholders

Safe defaults are local development assumptions, not rollout approval.

| Item | Current value / remaining decision |
|---|---|
| Owner / repository | [PLACEHOLDER: project owner / repository URL] |
| Cluster / Kubernetes version | [PLACEHOLDER: disposable kind/k3d/dev cluster and supported version]; no cluster contacted |
| Namespace | sentinel-demo only |
| Languages | Go 1.25.5; optional Python worker deferred |
| Agent runtime / LLM / endpoint / credentials | deterministic Go fixture runtime; external framework/model unresolved |
| Jev | mock only; endpoint/auth wire contract, immutable model, access, pricing, limits, timeout semantics and data agreement unresolved |
| MCP | containers/kubernetes-mcp-server candidate; immutable version/digest, supported cluster versions and isolation test unresolved; never run unpinned |
| OPA | proposed isolated local service REST API; version/digest and live integration pending; Go gateway always denies |
| Persistence | PostgreSQL proposed for durable tasks/audit; fixture demo stdout is disposable, not durable audit |
| Telemetry | structured metadata; Prometheus proposed; endpoint, Loki/other, retention unresolved |
| Approvals | [PLACEHOLDER: named approver, identity, signed API/GitOps interface] |
| RBAC | namespaced get/list/watch pods/events/deployments; pods/log excluded pending data review |
| Secrets/network | no secrets loaded; [PLACEHOLDER: manager, TLS, egress policy] |
| Budgets | routing threshold 0.8 local provisional; cost, latency, concurrency, daily limits and SLOs unresolved |
| Evaluation | precision X, latency Y, dedupe Z, cost A remain placeholders; no accuracy claimed |
| Licence | MIT for new code; upstream MCP Apache-2.0 requires distribution review |

Do not replace placeholders with inferred credentials, production endpoints, or
automatic discovery of a developer's kubeconfig. Controlled execution is out of scope.
