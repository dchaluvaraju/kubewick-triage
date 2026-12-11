# KubeWick Triage local Kubernetes demo

From the repository root, run `make local-demo`. The shell harness needs Docker,
kind, kubectl, Go, jq and Bash. The first run may download the pinned kind node
image. The demo builds its worker from the included Go source.

The harness creates a uniquely named kind cluster with its own kubeconfig.
It launches a worker that checks for QUEUE_URL and exits with status 78 when
the variable is missing. Kubernetes restarts the container and delays subsequent
restarts. The investigator uses a short-lived service-account credential. The
demo checks that the reader cannot create pods, read Secrets, exec into a pod,
or read pods in the default namespace.

The investigator checks the waiting reason, previous exit code, BackOff event
for the pod UID, and the worker's diagnostic in its logs or Kubernetes termination message.
The reader saves the status at the observed backoff transition so subsequent
restarts cannot erase the evidence. Matching facts
produce an operator brief recommending configuration review. A mismatch routes
to manual investigation. Only summarized evidence appears in the JSON report.
The demo uses a deterministic investigator and performs no workload remediation.

On success, inspect the report at the path printed by the harness. The cluster
is removed on exit after successful creation. Run again to reproduce the entire
incident with a fresh pod UID. An interrupted process that cannot run its exit
trap can leave a cluster behind. Use the exact cluster name from that run's
output and its private admin kubeconfig when cleaning it up.
