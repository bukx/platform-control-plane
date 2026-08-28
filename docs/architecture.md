# Architecture Notes

## Intent

This project models a small internal developer platform control plane, not a generic CRUD API.

The important thing is the workflow:

1. A team chooses a sanctioned `EnvironmentClass`
2. The control plane validates the request against class policy
3. Sensitive classes require approval
4. Approved requests are queued for asynchronous reconciliation
5. Workers write GitOps artifacts, commit them into Git, optionally push upstream, and can bootstrap base Kubernetes resources
6. Periodic controllers requeue drift checks and expire old environments into deprovision

That sequence maps cleanly to real platform work, where the control plane owns policy and orchestration while downstream systems own provisioning.

## Layering

### `internal/domain`

Pure business types and request states. This is where the resource model lives.

### `internal/store`

Persistence boundary. The repo supports both in-memory and Postgres implementations so local demos stay easy while the production story remains credible.

### `internal/service`

Policy engine and workflow logic:

- validates environment class constraints
- assigns initial status
- enforces approval-before-reconcile
- verifies signed approvals
- enqueues reconciliation work instead of doing it inline
- handles suspend, resume, retry, cancel, and deprovision actions
- emits audit events for lifecycle transitions
- records telemetry counters and spans
- updates timestamps for operational visibility

### `internal/auth`

Simple platform-facing auth context:

- actor identity from headers
- RBAC role checks at the API boundary
- HMAC-signed approval verification for sensitive changes

### `internal/queue`

Background worker pool for reconcile and deprovision jobs. This keeps the API responsive and makes the control plane read more like a real operator-oriented system than a synchronous demo handler. Workers also renew leases during long-running jobs so claims do not expire mid-flight.

### `internal/reconcile`

Turns an approved request into something an actual platform team would recognize:

- Argo CD `Application`
- Kubernetes `Namespace`
- `ResourceQuota`
- default-deny ingress `NetworkPolicy`

Those manifests are written into a GitOps tree, committed into Git, optionally pushed to a remote, and the same reconcile can optionally apply the namespace bootstrap directly to a live cluster.
For HA-safe publishing, Git writes can run in isolated per-job workspaces instead of sharing one mutable repo directory.

### `internal/api`

HTTP transport only. Handlers decode requests, support filtering/pagination, expose request events, call the service layer, and return JSON.

### `cmd/platformd`

Process bootstrap: config, logger, graceful shutdown, HTTP server lifecycle.

### `cmd/platformctl`

Thin CLI that makes the API usable in demos, scripts, and GitHub Actions.

## Why This Feels Production-Shaped

- Clear control plane versus data plane separation
- Policy modeled as a first-class concern
- Explicit states instead of hidden side effects
- Operability basics built in from day one
- Persistence and telemetry are first-class instead of afterthoughts
- Future integrations can attach to the service boundary without reworking transport

## Recommended Roadmap

1. Add namespace-finalizer style teardown verification instead of fire-and-forget delete requests
2. Add richer event metadata and actor attribution for every automated controller decision
3. Add alternate reconciler adapters for Terraform or Crossplane-backed environments
4. Add server-side list filtering in the Postgres repository for large installations
5. Add webhooks or notifications for key lifecycle transitions
