# Offline agent and isolated policy service

Use a deterministic fixture runtime until model and data handling are approved. Prefer an isolated OPA REST service over embedding its dependency graph, preserving a separate policy lifecycle; the service is not yet wired and its failures must deny. The unconditional MVP mutation block remains independent of policy answers.
