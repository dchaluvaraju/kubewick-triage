# Project Sentinel
## Policy-Governed Agentic Kubernetes Operations

**Document type:** Implementation plan / Codex execution brief  
**Status:** Proposal — implementation requires explicit environment configuration and approval  
**Version:** 0.1  
**Date:** 2026-10-20  
**Owner:** [PLACEHOLDER: project owner]  
**Repository:** [PLACEHOLDER: repository URL]  

> **Mission:** Detect Kubernetes operational incidents through informers, enrich them with trustworthy evidence, classify/routinely triage them using Jev (System One), dispatch bounded investigations to an AI agent with Kubernetes MCP tooling, and enforce deterministic policy-as-code before any mutation. Begin read-only and graduate through supervised execution only after measurable validation.

## 1. Success criteria and boundaries

**MVP success:** In a non-production Kubernetes cluster, demonstrate end-to-end detection and investigation of `OOMKilled`, `CrashLoopBackOff`, and `ImagePullBackOff` scenarios; classify the incident using Jev or a configurable deterministic/mock adapter; dispatch a structured task to a tool-using agent; collect a reproducible evidence bundle; evaluate a proposed action using OPA; write an audit record. **No automatic writes to Kubernetes in the MVP.**

**Non-goals for MVP:** replacing etcd, intercepting API server storage, unrestricted `kubectl` access, direct model-to-cluster writes, automatic resource changes, autonomous credential rotation, training/fine-tuning Jev, or deployment to production.

**Design invariants:**
1. etcd is accessed only through normal Kubernetes API server mechanisms; **never** by Jev or an agent directly.
2. Jev judgments are untrusted advisory signals, not access-control decisions or proven root causes.
3. MCP is a tool transport/interface, **not** by itself a security boundary. Credentials and permissions are scoped and enforced separately.
4. All mutating operations must flow through an independently trusted action gateway that checks OPA, Kubernetes RBAC, target identity, approval, and current resource version immediately before execution.
5. If classification fails, confidence is low, context is stale, policy evaluation errors, approval expires, or execution identity is missing: **do not mutate**; capture evidence and escalate.
6. Do not send secrets, tokens, kubeconfigs, customer data, or unrestricted pod logs to external inference services.

## 2. Items to configure / resolve

| Item | Placeholder / decision |
|---|---|
| Cluster environment | `[PLACEHOLDER: kind/k3d/dev cluster; Kubernetes version]` |
| Namespace allowlist | `[PLACEHOLDER: namespaces]` (default for MVP: `sentinel-demo`) |
| Runtime languages | **Proposed:** Go for informer/controller; Python for agent adapter if convenient. `[CONFIRM]` |
| Agent framework and LLM | `[PLACEHOLDER: OpenAI Agents SDK / other, model, endpoint, credentials]` |
| MCP server implementation | `[PLACEHOLDER: vetted Kubernetes MCP server repository + pinned version]` |
| Jev access | `[PLACEHOLDER: TypeSafe API subscription, endpoint, auth, approved data handling]` |
| Policy runtime | **Proposed:** OPA via local sidecar/service or in-process SDK; `[CONFIRM]` |
| Metrics/logs | `[PLACEHOLDER: Prometheus endpoint, Loki/other logging, retention]` |
| Task/audit persistence | `[PLACEHOLDER: Postgres / CRD / other]` (choose one and document reasoning) |
| Approver identity and interface | `[PLACEHOLDER: GitOps PR, ticket, UI, or signed approval API]` |
| Identity/RBAC | `[PLACEHOLDER: service accounts, allowed verbs/resources, namespace scope]` |
| Network and secrets | `[PLACEHOLDER: egress controls, Vault/Secrets manager, TLS]` |
| SLOs and budgets | `[PLACEHOLDER: latency, agent cost, concurrency, daily rate limits]` |

All vendor-specific API calls and capability assumptions **must be verified against up-to-date primary documentation and minimal integration tests before implementation**; do not assume Jev provides Kubernetes-specific classifications out of the box.

## 3. Logical architecture

```mermaid
flowchart TD
  K["Kubernetes API server<br/>etcd behind API server"] --> I["client-go informers<br/>Pods / Events / Deployments"]
  I --> Q["Rate-limited workqueue<br/>deduplication + reconciliation"]
  Q --> C["Context builder<br/>safe event + metrics + logs"]
  C --> J["Jev adapter<br/>typed classification / uncertainty"]
  J --> R["Workflow router<br/>confidence / thresholds / fallback"]
  R --> T["Task orchestrator<br/>idempotency + deadlines"]
  T --> A["DevOps AI agent<br/>investigate + propose"]
  A --> M["Read-only Kubernetes MCP tools"]
  M --> K
  A --> G["Trusted action gateway"]
  G --> P{"OPA policy + RBAC<br/>approval + freshness"}
  P -->|allow| X["Constrained executor<br/>future phase only"]
  P -->|review / deny / error| H["Human review / safe escalation"]
  X --> K
  J --> U["Audit / metrics / evaluation"]
  A --> U
  P --> U
  X --> U
```

**Security note:** The read-only MCP tool path may read Kubernetes resources subject to its own identity and RBAC. In later phases, write-capable tools must not be exposed directly to the reasoning agent; instead, route proposed changes through the trusted action gateway. OPA evaluates application action permissions; it does not replace Kubernetes RBAC or admission controls.

## 4. Component contracts

### 4.1 Informer and event normalisation
- Watch Pods and optionally Events/Deployments using `client-go`; enqueue `(cluster, namespace, kind, name, UID)` rather than performing expensive work inside event callbacks.
- On dequeue, fetch current state; compare UID/resourceVersion; handle deleted objects, retries, relists and duplicate notifications.
- Derive incidents from container `lastState.terminated.reason=OOMKilled`, waiting reasons `CrashLoopBackOff` / `ImagePullBackOff`, or related events. Avoid treating all exit code 137 cases as definitive OOM without termination metadata.
- Implement backoff, TTL-based dedupe and rate limits; avoid incident storms.

### 4.2 Canonical incident envelope (example; evolve with versioning)
```json
{
  "schema_version": "v1",
  "incident_id": "sha256:<derived-id>",
  "observed_at": "2026-10-20T00:00:00Z",
  "cluster_id": "dev-cluster",
  "namespace": "sentinel-demo",
  "kind": "Pod",
  "name": "demo-abc",
  "uid": "<k8s-uid>",
  "resource_version": "<resource-version>",
  "signal": "OOMKilled",
  "facts": {"restart_count": 8, "termination_reason": "OOMKilled"},
  "evidence_refs": ["<sanitized-metric-reference>"],
  "sensitivity": "internal"
}
```

### 4.3 Context builder
- Collect container limits/requests, status, recent events, historical metrics and available previous logs with explicit lookback and size caps.
- Redact PII, environment variables, credentials, secret values, tokens, private endpoints and sensitive log content before any model call.
- Preserve original evidence in the authorised internal store, referencing digests and timestamps; send only a minimized derived fact set to Jev.
- Record absent observability data rather than fabricating it. Previous container logs may be unavailable after pod replacement; durable logging is a separate dependency.

### 4.4 Jev adapter and uncertainty handling
- Define `classify(incident_context) -> JevJudgment` adapter; confirm official field names, model IDs, pricing, rate limits, probability semantics and timeout rules during the spike.
- Example *internal* typed result (not a claim about exact vendor response shape):
```json
{
  "category": "memory_pressure",
  "workflow": "investigate_oom",
  "confidence": 0.86,
  "model_version": "<resolved-model-id>",
  "input_hash": "sha256:<digest>"
}
```
- Select only among allowlisted categories/workflows (e.g. memory, startup, image pull, unknown); never accept free-form shell commands as classification output.
- `[PLACEHOLDER: threshold]` for confident routing; below threshold or malformed output -> deterministic fallback, manual triage, no mutation.
- Evaluate actual classification accuracy/calibration on labelled incidents. Confidence is **not** proof of correctness.

### 4.5 Agent task contract and orchestration
```json
{
  "task_id": "<uuid>",
  "incident_id": "<stable-id>",
  "workflow": "investigate_oom",
  "scope": {"cluster": "dev-cluster", "namespace": "sentinel-demo", "workload_uid": "<uid>"},
  "permitted_tools": ["get_pod", "list_events", "get_previous_logs", "query_metrics"],
  "execution_mode": "read_only",
  "deadline_seconds": 120,
  "max_tool_calls": 12,
  "output_schema": "DiagnosticReportV1"
}
```
- Task worker validates schema, auth context, namespace, idempotency key, token/cost budget and deadline.
- Agent only uses an explicit allowlist of read-only MCP tools; inspect tool descriptions and tool outputs as untrusted data (prompt injection protection).
- Require typed agent output: observations with evidence references, hypotheses with uncertainty, suggested actions as declarative objects, and unresolved questions. Do not accept opaque shell strings.
- Quarantine tool errors; provide a clear human escalation path.

### 4.6 Policy and execution boundary
- Define action requests as: `actor`, `workflow`, `cluster`, `namespace`, `resource UID`, `current resourceVersion`, `action_type`, `parameters`, `evidence`, `approval_ref`, `expiry`.
- OPA/Rego decides `allow`, `deny` or `review` through a wrapper implementing explicit semantics; **default deny**. Provide explanation IDs and decision audit trails.
- Evaluation and execution must occur in a trusted gateway inaccessible to the agent's credentials. Revalidate live state; use optimistic concurrency / resourceVersion preconditions and idempotency to avoid stale changes.
- MVP: all mutations disabled unconditionally, even when sample policy would say allow. Phase 2 can enable only reversible namespace-scoped changes after approval and tests.
- Kubernetes admission policy, ServiceAccount RBAC and network restrictions remain independent defence-in-depth layers.

**Illustrative policy input:**
```json
{
  "actor": "sentinel-controller",
  "namespace": "sentinel-demo",
  "environment": "development",
  "action_type": "deployment_restart",
  "approved": false,
  "resource_fresh": true
}
```

**Illustrative Rego (deny writes absent explicit authorisation):**
```rego
package sentinel.actions

import rego.v1

default allow := false

allow if {
  input.environment == "development"
  input.namespace == "sentinel-demo"
  input.action_type == "deployment_restart"
  input.approved == true
  input.resource_fresh == true
}
```

This Rego is **not** sufficient alone for production: the trusted gateway must verify signed approval identity, namespace/action scope, target version, freshness, TTL, audit logging, and RBAC.

## 5. Phased implementation roadmap

### Phase 0 — Repository foundation and vendor capability spike
**Deliverables**
- [ ] Establish monorepo, pinned dependencies, licence, README, `Makefile`, development container, lint/tests, pre-commit checks.
- [ ] Confirm Jev endpoint, authentication, typed question semantics, response validation, rate limiting and data-handling requirements using a *synthetic* payload.
- [ ] Evaluate and pin Kubernetes MCP server; document tool names, supported versions, transport, authentication, write-tool isolation and licence.
- [ ] Select and document the agent runtime/LLM and OPA deployment mode.
- [ ] Write ADRs for language choice, task persistence, telemetry, secrets and trust boundaries.
**Exit gate:** synthetic Jev classification and read-only MCP call demonstrated separately; fallback adapters pass unit tests.

### Phase 1 — Read-only detection and classification
**Deliverables**
- [ ] `client-go` informer/controller with queue, dedupe, retries, graceful shutdown, optional leader election.
- [ ] Normalised incident model, evidence builder and secret redaction.
- [ ] Jev adapter + deterministic mock/fallback; typed schema validation and observable timeouts.
- [ ] Metrics for event volume, queue delay, Jev latency/error rate, classification choices.
**Exit gate:** all three incident types produce deterministic, auditable incident records in a local test cluster; Kubernetes permissions are read-only.

### Phase 2 — Agent investigation via Kubernetes MCP
**Deliverables**
- [ ] Task orchestrator with idempotency, cancellation, concurrency budgets and a durable task state machine.
- [ ] Restricted Kubernetes MCP integration (read-only tools and namespaced RBAC).
- [ ] Evidence-citing diagnostic report schema; agent time/tool-call limits; prompt-injection controls.
- [ ] Simulated agent / fixture mode that runs fully offline without paid APIs.
**Exit gate:** for each test incident, agent gathers evidence and reports a plausible hypothesis with provenance; no Kubernetes writes possible.

### Phase 3 — Policy-as-code and shadow actions
**Deliverables**
- [ ] OPA policy bundle and policy tests for allowed/denied/review outcomes.
- [ ] Trusted gateway validating every proposed action; all actions still **dry-run only**.
- [ ] Approval workflow contract and security/audit records; explicit deny on missing, stale or untrusted inputs.
- [ ] Adversarial tests: prompt injection in logs, stale resourceVersion, namespace escape, tool escalation, policy outage.
**Exit gate:** every proposed mutation is blocked from execution and gets a reproducible policy trace; threat-model review completed.

### Phase 4 — Controlled execution (optional, requires written approval)
**Prerequisites:** named approver; tested backups/rollback; RBAC review; kill switch; SLOs; incident response playbook; rollout decision signed off.
- [ ] Add only a narrow allowlist of reversible actions, e.g. manually approved restart of a demo Deployment.
- [ ] Implement per-action approvals, TTL, resource preconditions, cooldown and circuit breaker.
- [ ] Record pre/post conditions and automatically stop on unexpected effects.
**Exit gate:** integration tests prove rejected actions never reach the cluster; approved actions run only against explicitly allowed targets, with audit and rollback evidence.

### Phase 5 — Evaluation and extension
- [ ] Build labelled test corpus for the three incidents, including ambiguous/noisy/low-context cases.
- [ ] Compare Jev to baseline rules and an optional alternative classifier; record precision/recall, calibration, latency, cost and escalation rate.
- [ ] Evaluate agent diagnosis quality, tool efficiency, time-to-evidence and human acceptance.
- [ ] Consider ToolGrad-style workflow improvement only after baseline measures; never make learned policies authoritative.
- [ ] Decide whether to expand to node pressure, pending Pods, failed rollouts or production shadow mode.

## 6. Suggested repository layout

```text
sentinel/
├── README.md
├── docs/
│   ├── architecture.md
│   ├── threat-model.md
│   ├── adr/
│   └── runbooks/
├── cmd/sentinel-controller/
├── internal/
│   ├── informer/
│   ├── incident/
│   ├── context/
│   ├── jev/
│   ├── router/
│   ├── orchestrator/
│   ├── policy/
│   ├── gateway/
│   └── telemetry/
├── agent/                 # optional isolated agent worker
├── policies/rego/
├── api/schemas/
├── deploy/helm/
├── examples/incidents/
├── tests/unit/
├── tests/integration/
└── Makefile
```

## 7. Testing matrix and measurable acceptance

| Area | Minimum test | Expected result |
|---|---|---|
| Informer | restart/duplicate watch events, relist, delete/recreate | no duplicate uncontrolled tasks; UID-safe processing |
| OOM | deliberate memory-constrained demo Pod | incident detected, previous termination identified, evidence gathered |
| CrashLoop | demo container repeatedly fails | startup failure incident captured without writing cluster state |
| ImagePull | invalid image reference | retrieval failure captured and classified or marked unknown |
| Jev | valid, malformed, unavailable, slow, uncertain responses | schema validated; safe fallback for every failure |
| MCP | disallowed tool / cross-namespace read / forged tool output | prohibited access blocked; untrusted content not treated as instruction |
| OPA | allowed, denied, review, policy unavailable | default-deny mutation; reason recorded |
| Race | resource replaced between observation and action | stale action rejected |
| Security | leaked-token string in sample logs | secret removed before model invocation and auditing |
| Telemetry | end-to-end incident | trace links incident, classification, task, policy and outcome |

**Proposed evaluation targets (placeholders; agree before rollout):** classification precision `[≥ X%]`; mean triage latency `[≤ Y seconds]`; unapproved mutations `0`; unsafe cross-namespace operations `0`; evidence traceability `100%`; incident deduplication success `[≥ Z%]`; per-incident cost `[≤ £A]`.

## 8. Operational risks and mitigations

| Risk | Mitigation |
|---|---|
| Misclassification and overconfident AI | confidence thresholds, abstain route, baseline benchmarking, no direct model-driven execution |
| Stale or incomplete data | timestamps, UID/resourceVersion, recompute immediately before mutation, missing-data indicators |
| Prompt injection in pod logs/events/MCP responses | treat all observations as data, structured parsing, tool allowlists, independent gateway |
| Excessive privileges | distinct identities for read-only agent and execution gateway, namespace-limited RBAC |
| Incident storms and model costs | dedupe, rate limits, queue backpressure, budgets and circuit breakers |
| External-data exposure | redaction, egress control, vendor review, optional local mock mode |
| Disappearing logs after restarts | central logging / audit references, honest missing-evidence reporting |
| Policy bypass or race | enforce policy inside execution gateway, signed approvals, live preconditions |
| Unavailable vendors | mock adapter, deterministic fallback, queue/retry policy, human escalation |

## 9. Codex handoff — execution instructions

**Your task:** Implement **Phase 0 first**, then proceed to Phases 1–3 incrementally, committing coherent changes and documenting assumptions. **Do not implement Phase 4 execution without explicit written human authorisation.**

1. Inspect the repository; if empty, scaffold the proposed layout and provide a concise `README.md` with local setup for a disposable test cluster.
2. Create `docs/assumptions.md` capturing every unresolved placeholder and decision; prefer safe defaults without inventing credentials or production endpoints.
3. Produce `docs/architecture.md`, `docs/threat-model.md`, and ADRs for selected dependencies. Verify current Jev, Kubernetes, MCP and OPA interfaces against authoritative docs before coding integration adapters.
4. Implement adapters behind interfaces with offline mocks and explicit, validated schemas. Supply synthetic fixtures and automated tests from the start.
5. Enforce **read-only** Kubernetes RBAC and explicit deny-by-default policies; never create a wildcard ClusterRole or expose write-capable MCP tools to the agent in MVP.
6. Implement deterministic incident dedupe/reconciliation, context sanitisation, typed classifier response, safe task dispatch, and traceable evidence gathering.
7. Add `make test`, `make lint`, `make demo` (or documented equivalents) and an integration demonstration using a disposable cluster. Never assume a cluster is available without checking.
8. Stop and document blockers when a vendor API, tool definition or data-handling permission cannot be verified. Do not fabricate a working integration.
9. Summarise each phase with implemented files, commands run, test results, known limitations and next decisions.
10. No live cluster mutations, production deployment or outbound secret submission without user authorisation. API keys belong in local environment/secret managers, never Git.

### Definition of done for MVP
- [ ] Local runnable demonstration of the three incidents
- [ ] Jev integration or explicitly marked mock pending verified access
- [ ] Namespaced, read-only Kubernetes MCP investigation
- [ ] Versioned incident/task/report schemas
- [ ] OPA shadow policy decisions with complete audit trail
- [ ] No route from AI process credentials to Kubernetes mutation
- [ ] Negative-path, security and idempotency tests pass
- [ ] Reproducible setup, diagrams, operational runbook and clear list of unfinished placeholders

## 10. Reference material

Primary/official references to validate during implementation:
- Kubernetes client-go architecture: https://github.com/kubernetes/client-go/blob/master/ARCHITECTURE.md
- Kubernetes sample controller: https://github.com/kubernetes/sample-controller
- Model Context Protocol authorization: https://modelcontextprotocol.io/specification/2025-11-25/basic/authorization
- Open Policy Agent documentation: https://www.openpolicyagent.org/docs/
- TypeSafe AI: https://typesafe.ai/ and https://docs.typesafe.ai/ **[VERIFY official URLs and API schema]**

Secondary references that may be useful for exploration but must not be treated as authoritative contracts:
- Jev independent API overview: https://typesafe-jev.com/en/guides/api/

---

**Next human decision:** Resolve cluster target, chosen MCP server, Jev credentials/access and agent runtime. Codex can scaffold with mocks before those are available.
