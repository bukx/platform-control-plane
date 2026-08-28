package domain

import "time"

type RequestStatus string

const (
	StatusPendingApproval RequestStatus = "pending_approval"
	StatusApproved        RequestStatus = "approved"
	StatusQueued          RequestStatus = "queued"
	StatusReconciling     RequestStatus = "reconciling"
	StatusReady           RequestStatus = "ready"
	StatusFailed          RequestStatus = "failed"
	StatusExpiring        RequestStatus = "expiring"
	StatusDeleting        RequestStatus = "deleting"
	StatusDeleted         RequestStatus = "deleted"
	StatusCancelled       RequestStatus = "cancelled"
	StatusSuspended       RequestStatus = "suspended"
)

type EnvironmentClass struct {
	Name                    string   `json:"name"`
	Description             string   `json:"description"`
	AllowedRegions          []string `json:"allowed_regions"`
	RequiresApproval        bool     `json:"requires_approval"`
	MaxTTLHours             int      `json:"max_ttl_hours"`
	DefaultNamespaces       int      `json:"default_namespaces"`
	QuotaProfile            string   `json:"quota_profile"`
	PolicyPacks             []string `json:"policy_packs"`
	EstimatedMonthlyCostUSD int      `json:"estimated_monthly_cost_usd"`
}

type EnvironmentRequest struct {
	ID                      string            `json:"id"`
	App                     string            `json:"app"`
	Team                    string            `json:"team"`
	Class                   string            `json:"class"`
	Region                  string            `json:"region"`
	TTLHours                int               `json:"ttl_hours"`
	Owner                   string            `json:"owner"`
	Repository              string            `json:"repository"`
	Revision                string            `json:"revision"`
	Labels                  map[string]string `json:"labels,omitempty"`
	Namespace               string            `json:"namespace,omitempty"`
	GitOpsPath              string            `json:"gitops_path,omitempty"`
	LastError               string            `json:"last_error,omitempty"`
	Status                  RequestStatus     `json:"status"`
	Version                 int               `json:"version"`
	CreatedAt               time.Time         `json:"created_at"`
	QueuedAt                *time.Time        `json:"queued_at,omitempty"`
	ApprovedAt              *time.Time        `json:"approved_at,omitempty"`
	ApprovedBy              string            `json:"approved_by,omitempty"`
	ApprovalSignature       string            `json:"approval_signature,omitempty"`
	ApprovalComment         string            `json:"approval_comment,omitempty"`
	LastReconciledAt        *time.Time        `json:"last_reconciled_at,omitempty"`
	GitCommitSHA            string            `json:"git_commit_sha,omitempty"`
	GitBranch               string            `json:"git_branch,omitempty"`
	GitPromotionMode        string            `json:"git_promotion_mode,omitempty"`
	GitPromotionBranch      string            `json:"git_promotion_branch,omitempty"`
	GitPromotionURL         string            `json:"git_promotion_url,omitempty"`
	ClusterStatus           string            `json:"cluster_status,omitempty"`
	DriftStatus             string            `json:"drift_status,omitempty"`
	DriftSummary            string            `json:"drift_summary,omitempty"`
	QuotaProfile            string            `json:"quota_profile,omitempty"`
	PolicyPacks             []string          `json:"policy_packs,omitempty"`
	EstimatedMonthlyCostUSD int               `json:"estimated_monthly_cost_usd,omitempty"`
	DeleteRequestedAt       *time.Time        `json:"delete_requested_at,omitempty"`
	DeletedAt               *time.Time        `json:"deleted_at,omitempty"`
	SuspendedAt             *time.Time        `json:"suspended_at,omitempty"`
}

type CreateRequestInput struct {
	App        string            `json:"app"`
	Team       string            `json:"team"`
	Class      string            `json:"class"`
	Region     string            `json:"region"`
	TTLHours   int               `json:"ttl_hours"`
	Owner      string            `json:"owner"`
	Repository string            `json:"repository"`
	Revision   string            `json:"revision"`
	Labels     map[string]string `json:"labels,omitempty"`
}

type ApprovalInput struct {
	Comment string `json:"comment"`
}

type RequestEvent struct {
	ID        int64             `json:"id"`
	RequestID string            `json:"request_id"`
	Type      string            `json:"type"`
	Message   string            `json:"message"`
	Actor     string            `json:"actor,omitempty"`
	Metadata  map[string]string `json:"metadata,omitempty"`
	CreatedAt time.Time         `json:"created_at"`
}
