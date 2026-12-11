# Vendor capability spike — 2026-10-21

Documentation checked; no vendor request, credential inspection or cluster access.

- [TypeSafe introduction](https://docs.typesafe.ai/introduction) and
  [quick start](https://docs.typesafe.ai/introduction/quickstart): state plus typed
  questions, Choice/Score/Noul; SDK examples use TYPESAFE_API_KEY. No Kubernetes
  taxonomy is promised. Sentinel's Judgment is an internal type, not wire format.
  Live access, pinned model, endpoint/auth protocol validation, probability mapping,
  rate limits, pricing, timeouts and approved data handling remain blocked.
- [Kubernetes client-go architecture](https://github.com/kubernetes/client-go/blob/master/ARCHITECTURE.md):
  controller design reference; no client-go dependency yet. Select compatible
  Kubernetes/client-go releases before implementing the informer.
- [containers Kubernetes MCP server](https://github.com/containers/kubernetes-mcp-server):
  candidate, Apache-2.0. Upstream documents pods_get and also destructive tools.
  Internal get_pod must map to the verified tool schema at a pinned release.
  Transport/auth configuration, read-only tool exposure and supported Kubernetes
  versions must be tested at that revision. No floating executable is installed.
- [MCP authorization](https://modelcontextprotocol.io/specification/2025-11-25/basic/authorization):
  HTTP authorization and stdio credentials differ; neither replaces Kubernetes RBAC.
- [OPA REST API](https://www.openpolicyagent.org/docs/rest-api): proposed local
  policy service integration. No REST adapter is claimed; deny-only Rego is a
  starter policy. OPA is absent locally, so Rego evaluation is unverified.

## Separate smoke checks

`make demo` exercises mock classification for three signals, then an independent
fixture read. `make test` covers malformed/adversarial classification, uncertainty,
cancellation, scope escape and mutation denial. These are offline adapter checks,
not minimal vendor integration tests. Phase 0's live exit gate is still open.

Before live tests, record immutable versions/digests, sanitized synthetic request
and response schemas, timeouts, rate-limit behavior and license review. MCP tests
must assert tools/list contains only approved reads and RBAC rejects cross-namespace,
secret, exec and write requests. Never launch with an administrator kubeconfig.
