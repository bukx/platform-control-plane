# Platform Control Plane

[![CI](https://github.com/bukx/platform-control-plane/actions/workflows/ci.yml/badge.svg?branch=main&event=push)](https://github.com/bukx/platform-control-plane/actions/workflows/ci.yml?query=branch%3Amain+event%3Apush)
[![Release](https://img.shields.io/github/v/release/bukx/platform-control-plane)](https://github.com/bukx/platform-control-plane/releases)

`platform-control-plane` is a thin internal developer platform control plane that accepts environment requests, enforces approval policy, persists state in Postgres, emits OpenTelemetry telemetry, drives async reconciliation, and publishes real GitOps commits plus Kubernetes bootstrap artifacts.

This is intentionally positioned above a toy CRUD service. It is meant to read like the beginning of a real internal platform team control plane:

- API server with health, readiness, metrics, and versioned endpoints
- CLI for platform operators, approvers, and app teams
- Domain, service, store, queue, and transport layers separated cleanly
- JWT/OIDC auth, RBAC, and HMAC-signed approvals for production workflows
- Selectable memory or Postgres persistence with a durable reconcile job table
- OpenTelemetry tracing, Prometheus-scrapable metrics, and structured logs
- Async reconciliation workers that render Kubernetes and Argo CD artifacts
- TTL expiry and deprovision workers that clean up expired environments automatically
- GitOps direct-push or promotion-branch/PR flow instead of local-only manifest output
- Drift feedback from the target cluster plus persisted reconcile status metadata
- Audit event history plus operator lifecycle actions for retry, suspend, resume, cancel, and deprovision
- Quota profiles, policy packs, and estimated monthly cost attached to environment classes
- Helm chart, migration job, and cloud deployment overlays for AWS/GCP/Azure
- Tests, Docker, local dev stack, and GitHub Actions CI

## Why This Repo Stands Out

Hiring managers and staff/principal reviewers usually want more than "here is a Go API." This repo demonstrates platform judgment:

- clear control-plane boundaries instead of generic CRUD handlers
- approval and policy gates before provisioning
- async, idempotent reconcile and deprovision workflow with retries, lease recovery, and lease renewal
- operator-facing CLI and developer-facing request model
- observability and operability designed into the happy path
- GitOps-oriented delivery with promotion controls instead of direct imperative provisioning

## What This Repo Proves

- I can design a control plane around workflows, policy, and operability instead of only resource endpoints.
- I can model real platform concerns in Go: auth, queueing, retries, GitOps, telemetry, and persistence.
- I can encode platform policy as quota profiles, policy packs, drift feedback, and release promotion rules.
- I can package the work as something another engineer could run, review, and extend.

## Architecture

```mermaid
flowchart LR
    A[App Team or Platform Operator] --> B[platformctl CLI]
    B --> C[platformd API]
    C --> D[Auth and RBAC]
    C --> E[Service and Policy Layer]
    E --> F[(Postgres or Memory Store)]
    E --> G[(Reconcile Queue)]
    G --> H[Async Workers]
    H --> I[GitOps Repo / PR Branch]
    H --> J[Kubernetes Cluster]
    J --> H
    C --> K[Metrics, Logs, and Traces]
```

## Repository Layout

```text
platform-control-plane/
├── cmd/
│   ├── platformd/      # HTTP API server
│   └── platformctl/    # Operator and app-team CLI
├── docs/               # Architecture and extension notes
├── examples/           # Sample API payloads
├── internal/
│   ├── api/            # HTTP handlers and routing
│   ├── auth/           # JWT/OIDC auth and role extraction
│   ├── config/         # Environment-based config
│   ├── domain/         # Core types and state transitions
│   ├── observability/  # Structured logging and OpenTelemetry bootstrap
│   ├── queue/          # Memory and Postgres-backed reconcile queues
│   ├── reconcile/      # GitOps, Git commit/push, and Kubernetes rendering
│   ├── service/        # Policy and workflow logic
│   └── store/          # Memory and Postgres repository implementations
├── .github/workflows/ci.yml
├── compose.yaml
├── Dockerfile
└── Makefile
```

## Resource Model

The control plane currently manages two resources:

- `EnvironmentClass`: the golden-path template a team can request, such as `preview`, `shared-staging`, or `production`
- `EnvironmentRequest`: a request for runtime capacity tied to an application, team, region, TTL, and application repository

`EnvironmentRequest` also carries lifecycle timestamps, drift feedback, GitOps promotion metadata, and audit-event history so operators can see what happened without scraping logs.

## Default Environment Classes

- `preview`: fast, self-service environments for branch or PR validation
- `shared-staging`: shared integration space with longer TTL
- `production`: approval-gated class intended to show policy separation

## Quick Start

```bash
make dev-stack-up

export PLATFORM_STORAGE_BACKEND=postgres
export PLATFORM_POSTGRES_DSN=postgres://platform:platform@localhost:5432/platform?sslmode=disable
export PLATFORM_OTLP_ENDPOINT=localhost:4318
export PLATFORM_GITOPS_REPO_PATH=$PWD/state/gitops
export PLATFORM_APPROVAL_HMAC_SECRET=dev-approval-secret
export PLATFORM_JWT_HS256_SECRET=dev-jwt-secret

make run
```

## Production Deployment

This repo now includes a production-shaped deployment path:

- Helm chart: `charts/platform-control-plane/`
- migration job binary: `cmd/platformmigrate/`
- cloud overlays: `deploy/kubernetes/production/values-{aws,gcp,azure}.yaml`
- deployment docs:
  - `docs/deploy-cloud.md`
  - `docs/deploy-aws.md`
  - `docs/deploy-gcp.md`
  - `docs/deploy-azure.md`

Example:

```bash
helm upgrade --install platform-control-plane charts/platform-control-plane \
  --namespace platform-system \
  -f deploy/kubernetes/production/values-aws.yaml
```

The production chart now defaults to PR-based GitOps promotion and expects a `GH_TOKEN` secret when `PLATFORM_GIT_PR_CREATE=true`.

In another terminal:

```bash
make cli-classes
make cli-request-create
make cli-request-list
```

Or use `curl` directly:

```bash
curl -s http://localhost:8080/v1/environment-classes | jq
curl -s -X POST http://localhost:8080/v1/environment-requests \
  -H 'Content-Type: application/json' \
  --data @examples/request-preview.json | jq
```

## Example Flow

Create a preview environment request:

```bash
REQUESTER_TOKEN=$(go run ./cmd/platformctl token mint \
  --subject app-team \
  --actor app-team@example.com \
  --role requester \
  --secret "$PLATFORM_JWT_HS256_SECRET")

go run ./cmd/platformctl request create \
  --api http://localhost:8080 \
  --app payments-api \
  --team platform \
  --class preview \
  --region us-east-1 \
  --ttl 24 \
  --owner mcmoney \
  --repo https://github.com/mcmoney/payments-api \
  --revision main \
  --token "$REQUESTER_TOKEN"
```

Create a production request, approve it, then reconcile it:

```bash
REQUESTER_TOKEN=$(go run ./cmd/platformctl token mint \
  --subject app-team \
  --actor app-team@example.com \
  --role requester \
  --secret "$PLATFORM_JWT_HS256_SECRET")

APPROVER_TOKEN=$(go run ./cmd/platformctl token mint \
  --subject platform-approver \
  --actor platform-approver@example.com \
  --role approver \
  --secret "$PLATFORM_JWT_HS256_SECRET")

ADMIN_TOKEN=$(go run ./cmd/platformctl token mint \
  --subject platform-operator \
  --actor platform-operator@example.com \
  --role admin \
  --secret "$PLATFORM_JWT_HS256_SECRET")

VIEWER_TOKEN=$(go run ./cmd/platformctl token mint \
  --subject platform-auditor \
  --actor platform-auditor@example.com \
  --role viewer \
  --secret "$PLATFORM_JWT_HS256_SECRET")

REQ_ID=$(go run ./cmd/platformctl request create \
  --api http://localhost:8080 \
  --app billing-api \
  --team platform \
  --class production \
  --region us-east-1 \
  --ttl 24 \
  --owner mcmoney \
  --repo https://github.com/mcmoney/billing-api \
  --revision main \
  --token "$REQUESTER_TOKEN" | jq -r .id)

go run ./cmd/platformctl request approve \
  --api http://localhost:8080 \
  --id "$REQ_ID" \
  --token "$APPROVER_TOKEN" \
  --comment "approved for change window" \
  --approval-secret "$PLATFORM_APPROVAL_HMAC_SECRET"

go run ./cmd/platformctl request reconcile \
  --api http://localhost:8080 \
  --id "$REQ_ID" \
  --token "$ADMIN_TOKEN"

go run ./cmd/platformctl request wait \
  --api http://localhost:8080 \
  --id "$REQ_ID" \
  --token "$VIEWER_TOKEN"
```

Inspect the audit trail and use the new lifecycle actions:

```bash
go run ./cmd/platformctl request events \
  --api http://localhost:8080 \
  --id "$REQ_ID" \
  --token "$VIEWER_TOKEN"

go run ./cmd/platformctl request suspend \
  --api http://localhost:8080 \
  --id "$REQ_ID" \
  --token "$ADMIN_TOKEN"

go run ./cmd/platformctl request resume \
  --api http://localhost:8080 \
  --id "$REQ_ID" \
  --token "$ADMIN_TOKEN"

go run ./cmd/platformctl request deprovision \
  --api http://localhost:8080 \
  --id "$REQ_ID" \
  --token "$ADMIN_TOKEN"

go run ./cmd/platformctl request wait \
  --api http://localhost:8080 \
  --id "$REQ_ID" \
  --token "$VIEWER_TOKEN"
```

Filter and page requests from the CLI:

```bash
go run ./cmd/platformctl request list \
  --api http://localhost:8080 \
  --status ready \
  --team platform \
  --page-size 10 \
  --page-token 0 \
  --token "$VIEWER_TOKEN"
```

After reconciliation you will find generated manifests under `state/gitops/clusters/<region>/teams/<team>/<app>/<request-id>/`:

- `namespace.yaml`
- `resourcequota.yaml`
- `networkpolicy.yaml`
- `argocd-application.yaml`

If `PLATFORM_K8S_APPLY=true` and a kubeconfig is available, the reconciler also bootstraps the namespace, quota, and default-deny ingress policy directly into the target cluster.

If `PLATFORM_GIT_COMMIT_ENABLED=true`, every reconcile also stages and commits the generated GitOps manifests inside `PLATFORM_GITOPS_REPO_PATH`. If `PLATFORM_GIT_PUSH_ENABLED=true`, it also pushes `HEAD` to `PLATFORM_GIT_REMOTE:PLATFORM_GIT_BRANCH`.

## Observability

- traces: OTLP/HTTP via `PLATFORM_OTLP_ENDPOINT`
- metrics: `GET /metrics` in Prometheus format
- logs: structured JSON via `log/slog`

Local Jaeger is available at `http://localhost:16686` after `make dev-stack-up`.

## Production Hardening Added

- explicit `platformmigrate` command for release-safe schema application
- real `/readyz` checks for Postgres, queue backend, GitOps path, Kubernetes dependency, and OIDC discovery
- hardened HTTP server timeouts for read, write, idle, and shutdown handling
- strict production mode via `PLATFORM_STRICT_PRODUCTION=true`
- `*_FILE` secret support so secrets can come from mounted files or secret managers
- promotion-branch and pull-request GitOps flow for controlled change rollout
- drift summary and cluster sync feedback persisted on environment requests

## Storage

- `PLATFORM_STORAGE_BACKEND=memory` for quick demos
- `PLATFORM_STORAGE_BACKEND=postgres` for persistent state

The Postgres repository auto-creates its tables at startup and seeds the default environment classes.

## Auth And Approval

API auth is bearer-token based now.

- local/dev mode: HS256 JWTs via `PLATFORM_JWT_HS256_SECRET`
- production mode: OIDC discovery/JWKS via `PLATFORM_OIDC_ISSUER_URL` and `PLATFORM_OIDC_AUDIENCE`

Supported roles from the configured token role claim:

- `viewer`
- `requester`
- `approver`
- `admin`

Relevant auth env vars:

- `PLATFORM_OIDC_ISSUER_URL`
- `PLATFORM_OIDC_AUDIENCE`
- `PLATFORM_OIDC_ROLES_CLAIM`
- `PLATFORM_OIDC_SUBJECT_CLAIM`
- `PLATFORM_OIDC_ACTOR_CLAIM`
- `PLATFORM_JWT_HS256_SECRET`
- `PLATFORM_ALLOW_STATIC_JWT_IN_PROD`

Production-style approvals are still HMAC-signed using `PLATFORM_APPROVAL_HMAC_SECRET`. The CLI computes the approval signature automatically when you pass `--approval-secret` or set the env var.

## Lifecycle And Controllers

`POST /v1/environment-requests/{id}/reconcile` still enqueues work and returns `202 Accepted`, but the control plane now owns the full environment lifecycle:

`pending_approval -> approved -> queued -> reconciling -> ready -> expiring -> deleting -> deleted`

Operator actions can also move requests through:

- `failed -> retry -> queued`
- `approved|ready|failed -> suspended -> resume -> approved|ready`
- `pending_approval|approved|failed|suspended -> cancelled`
- `approved|ready|failed|suspended|expiring -> deleting -> deleted`

Background workers and scans are controlled with:

- `PLATFORM_RECONCILE_WORKERS`
- `PLATFORM_QUEUE_BUFFER`
- `PLATFORM_RECONCILE_MAX_ATTEMPTS`
- `PLATFORM_RECONCILE_LEASE_SECONDS`
- `PLATFORM_RECONCILE_LEASE_RENEW_SECONDS`
- `PLATFORM_RECONCILE_POLL_MS`
- `PLATFORM_RECONCILE_BACKOFF_SECONDS`
- `PLATFORM_RECONCILE_MAX_BACKOFF_SECONDS`
- `PLATFORM_EXPIRY_SCAN_SECONDS`
- `PLATFORM_DRIFT_SCAN_SECONDS`
- `PLATFORM_DRIFT_REQUEUE_AFTER_SECONDS`

When `PLATFORM_STORAGE_BACKEND=postgres`, the queue is durable and backed by a `reconcile_jobs` table with retry/backoff, lease recovery, and lease renewal semantics.

## API Surface

The main request endpoints are:

- `GET /v1/environment-requests`
- `POST /v1/environment-requests`
- `GET /v1/environment-requests/{id}`
- `GET /v1/environment-requests/{id}/events`
- `POST /v1/environment-requests/{id}/approve`
- `POST /v1/environment-requests/{id}/reconcile`
- `POST /v1/environment-requests/{id}/retry`
- `POST /v1/environment-requests/{id}/cancel`
- `POST /v1/environment-requests/{id}/suspend`
- `POST /v1/environment-requests/{id}/resume`
- `POST /v1/environment-requests/{id}/deprovision`

Request listing supports `status`, `team`, `owner`, `class`, `page_size`, and `page_token`.

See `docs/api.md` for request and response examples.

## GitOps Promotion And Drift Feedback

Relevant GitOps env vars:

- `PLATFORM_GIT_PROMOTION_MODE=direct|pull_request`
- `PLATFORM_GIT_PUSH_ENABLED=true`
- `PLATFORM_GIT_BASE_BRANCH`
- `PLATFORM_GIT_PROMOTION_BRANCH_PREFIX`
- `PLATFORM_GIT_PROVIDER`
- `PLATFORM_GITHUB_REPO`
- `PLATFORM_GIT_PR_CREATE=true|false`
- `PLATFORM_GIT_WORKSPACE_MODE=shared|isolated`

When pull-request promotion is enabled, reconcile writes manifests to a promotion branch, pushes that branch, and can create a GitHub pull request when `gh` plus `GH_TOKEN` are available.

When `PLATFORM_GIT_WORKSPACE_MODE=isolated`, publish operations use a per-job clone/workspace before committing and pushing. That removes the shared-writer Git worktree bottleneck when multiple replicas are active.

When Kubernetes apply is enabled, reconcile also records drift/sync feedback on the request:

- `cluster_status`
- `drift_status`
- `drift_summary`

## Policy Packs And Quota Profiles

Each `EnvironmentClass` now carries:

- `quota_profile`
- `policy_packs`
- `estimated_monthly_cost_usd`

Those settings flow into:

- rendered `resourcequota.yaml`
- rendered `limitrange.yaml`
- rendered `policypack.yaml`
- persisted request metadata for auditability
- audit events and operator-visible request metadata
