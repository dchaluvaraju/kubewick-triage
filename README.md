# KubeWick Triage

KubeWick Triage diagnoses a deliberately misconfigured worker on a disposable
local Kubernetes cluster. Run `make local-demo` with Docker running and kind,
kubectl, Go, jq and Bash installed. The harness creates a cluster, deploys a failing
pod and collects pod status, previous-container logs and Kubernetes events with
a namespace-scoped service account. A deterministic rule checks all three
sources and emits an operator brief. The harness verifies the diagnosis and
removes the cluster. Each run saves its report under `artifacts/run-*/report.json`.

## Reproduce the verified run

Clone this repository and open a terminal in its root. Start Docker and ensure
Make, Bash, Go 1.25.5 or newer, kind, kubectl and jq are on your PATH.

```sh
make check
make local-demo
```

The [verified report from 11 December 2026](examples/reports/crashloop-verified.json)
shows `CrashLoopBackOff`, exit code `78`, and a `BackOff` event for the same pod.
The worker reported the missing `QUEUE_URL` in both its log and its termination
message. Each run creates a fresh pod UID and prints the path to its JSON report.

See the [local demo runbook](docs/runbooks/local-cluster.md) for the evidence
criteria and reproduction steps.

## Go controller prototype

Policy-governed Kubernetes investigations. Phase 0 foundation only: no informer,
network client, paid API, MCP transport, cluster credential loading or executor.
All three incident signals have synthetic classifier fixtures; mock confidence is
zero and safe routing escalates to manual triage. This is not a live integration.

## Run locally

Go 1.25.5 (pinned, standard library only), Git and Make:

```sh
make check
make demo
make hooks  # opt-in local pre-commit installation
```

The dev container uses Go 1.25.5; no host kubeconfig or Docker socket is mounted.
`make demo` prints synthetic classification and a separate fixture read as JSON.
No cluster is needed. Tests and lint never access a cluster.

See [Phase 0 status](docs/phase-0.md), [assumptions](docs/assumptions.md),
[architecture](docs/architecture.md), [threat model](docs/threat-model.md), and
[cluster runbook](docs/runbooks/local-cluster.md). The local demo runs separately from the prototype. Mutations cannot be enabled through configuration.

MIT licensed; owner/repository remain placeholders. The original plan is preserved
in docs/PROJECT_SENTINEL_IMPLEMENTATION_PLAN.md as reference material.
