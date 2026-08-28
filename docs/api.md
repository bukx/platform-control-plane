# API Reference

## Auth

All request endpoints expect a bearer token.

- `viewer`: read classes, requests, and events
- `requester`: create requests and cancel their own workflow entries
- `approver`: approve and operate on requests
- `admin`: full operator access

Production approvals also require `X-Platform-Approval-Signature` for `POST /v1/environment-requests/{id}/approve`.

## Request Lifecycle

Primary path:

`pending_approval -> approved -> queued -> reconciling -> ready -> expiring -> deleting -> deleted`

Operator paths:

- `failed -> retry -> queued`
- `approved|ready|failed -> suspended -> resume -> approved|ready`
- `pending_approval|approved|failed|suspended -> cancelled`
- `approved|ready|failed|suspended|expiring -> deleting -> deleted`

## Endpoints

### `GET /v1/environment-classes`

Returns:

```json
{
  "items": [
    {
      "name": "preview",
      "description": "Self-service preview environments for pull requests and fast validation.",
      "allowed_regions": ["us-east-1", "us-west-2"],
      "requires_approval": false,
      "max_ttl_hours": 72,
      "default_namespaces": 1,
      "quota_profile": "small",
      "policy_packs": ["baseline-security", "preview-networking", "cost-guardrails"],
      "estimated_monthly_cost_usd": 150
    }
  ]
}
```

### `POST /v1/environment-requests`

Body:

```json
{
  "app": "billing-api",
  "team": "platform",
  "class": "production",
  "region": "us-east-1",
  "ttl_hours": 12,
  "owner": "mcmoney",
  "repository": "https://github.com/mcmoney/billing-api",
  "revision": "main",
  "labels": {
    "cost-center": "eng"
  }
}
```

### `GET /v1/environment-requests`

Query params:

- `status`
- `team`
- `owner`
- `class`
- `page_size`
- `page_token`

Response:

```json
{
  "items": [],
  "next_page_token": "10"
}
```

### `GET /v1/environment-requests/{id}`

Returns the full request object, including:

- status and lifecycle timestamps
- GitOps commit/branch/PR fields
- `cluster_status`, `drift_status`, and `drift_summary`
- `approval_comment`

### `GET /v1/environment-requests/{id}/events`

Response:

```json
{
  "items": [
    {
      "id": 1,
      "request_id": "req-1234abcd",
      "type": "request_created",
      "message": "Environment request created",
      "actor": "app-team@example.com",
      "metadata": {
        "class": "production",
        "region": "us-east-1",
        "status": "pending_approval"
      },
      "created_at": "2026-08-28T21:00:00Z"
    }
  ]
}
```

### `POST /v1/environment-requests/{id}/approve`

Optional body:

```json
{
  "comment": "approved for change window"
}
```

### `POST /v1/environment-requests/{id}/reconcile`

Queues reconcile work and returns `202 Accepted`.

### `POST /v1/environment-requests/{id}/retry`

Requeues a failed request and returns `202 Accepted`.

### `POST /v1/environment-requests/{id}/cancel`

Cancels a request before or after failed processing when the current state allows it.

### `POST /v1/environment-requests/{id}/suspend`

Suspends an approved, ready, or failed request.

### `POST /v1/environment-requests/{id}/resume`

Resumes a suspended request back to `approved` or `ready`.

### `POST /v1/environment-requests/{id}/deprovision`

Queues teardown and returns `202 Accepted`.

## `platformctl` Examples

```bash
TOKEN=$(go run ./cmd/platformctl token mint \
  --subject platform-operator \
  --actor platform-operator@example.com \
  --role admin \
  --secret "$PLATFORM_JWT_HS256_SECRET")

go run ./cmd/platformctl request list \
  --api http://localhost:8080 \
  --status ready \
  --team platform \
  --page-size 20 \
  --token "$TOKEN"

go run ./cmd/platformctl request events \
  --api http://localhost:8080 \
  --id req-1234abcd \
  --token "$TOKEN"

go run ./cmd/platformctl request retry \
  --api http://localhost:8080 \
  --id req-1234abcd \
  --token "$TOKEN"

go run ./cmd/platformctl request suspend \
  --api http://localhost:8080 \
  --id req-1234abcd \
  --token "$TOKEN"

go run ./cmd/platformctl request resume \
  --api http://localhost:8080 \
  --id req-1234abcd \
  --token "$TOKEN"

go run ./cmd/platformctl request cancel \
  --api http://localhost:8080 \
  --id req-1234abcd \
  --token "$TOKEN"

go run ./cmd/platformctl request deprovision \
  --api http://localhost:8080 \
  --id req-1234abcd \
  --token "$TOKEN"
```
