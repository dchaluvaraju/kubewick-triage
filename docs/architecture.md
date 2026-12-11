# Architecture

Planned flow: API server → informer/queue → minimized evidence → advisory
classifier → router → bounded task → isolated read-only MCP → report → trusted
gateway → OPA shadow decision → audit. No component accesses etcd directly.

Implemented Phase 0: Go CLI → typed synthetic context → classifier interface/mock;
a separate Reader interface/fixture call; an unconditional deny gateway stub.
These interfaces are internal contracts, not vendor API schemas. No Kubernetes
client or executor is linked. No generic shell, HTTP tool or kubeconfig loader exists.
Future adapters must validate outputs, scope, deadlines and evidence provenance;
never allow observations/tool descriptions to change tool authority.
