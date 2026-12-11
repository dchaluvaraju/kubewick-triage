# Initial threat model

Assets: cluster identity, credentials, workload data, audit integrity and approvals.
Untrusted inputs: events, logs, tool descriptions/results, model judgments and proposals.
Trust boundaries: API server/RBAC; internal evidence store/minimized inference data;
agent/read-only identity; independent gateway/execution identity; OPA and audit sink.

Prompt injection must remain observation data; no free-form shell tool is allowed.
Namespace escape requires both caller scope checks and namespaced RBAC enforcement.
Mock reads reject wrong tool, cluster, namespace, name and UID. A recreated workload
must not inherit approval: revalidate UID and resourceVersion in any future gateway.
Model failures and uncertainty abstain; confidence never authorizes access.
MVP gateway always denies and has no executor, even if a policy says allow.

Before live use: test redaction before inference/audit, forged evidence, tool
escalation, stale approval, policy outage, egress and credential isolation. Current
fixture outputs contain no real workload data. Raw log ingestion is not implemented;
there is no claim that real logs are safe to submit. Review retention and encrypted
storage before storing originals. This document is not a completed security review.
