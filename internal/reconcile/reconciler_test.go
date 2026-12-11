package reconcile

import (
	"context"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/mcmoney/platform-control-plane/internal/domain"
)

func TestIsolatedGitWorkspacePublishesAndDeletes(t *testing.T) {
	ctx := context.Background()
	remoteDir := t.TempDir()
	renderDir := t.TempDir()
	seedDir := t.TempDir()

	runGit(t, "", "init", "--bare", "--initial-branch=main", remoteDir)
	runGit(t, "", "clone", remoteDir, seedDir)
	runGit(t, seedDir, "config", "user.name", "Test User")
	runGit(t, seedDir, "config", "user.email", "test@example.com")
	if err := os.WriteFile(filepath.Join(seedDir, "README.md"), []byte("seed\n"), 0o644); err != nil {
		t.Fatalf("write seed file: %v", err)
	}
	runGit(t, seedDir, "add", "README.md")
	runGit(t, seedDir, "commit", "-m", "seed")
	runGit(t, seedDir, "push", "origin", "HEAD:main")

	r, err := NewGitOpsKubernetesReconciler(slog.Default(), Config{
		GitOpsRepoPath:   renderDir,
		GitOpsRepoURL:    remoteDir,
		GitAuthorName:    "Platform",
		GitAuthorEmail:   "platform@example.com",
		GitBranch:        "main",
		GitBaseBranch:    "main",
		GitRemoteName:    "origin",
		GitCommit:        true,
		GitPush:          true,
		GitPromotionMode: "direct",
		GitWorkspaceMode: "isolated",
	})
	if err != nil {
		t.Fatalf("NewGitOpsKubernetesReconciler: %v", err)
	}

	req := domain.EnvironmentRequest{
		ID:           "req-1234abcd",
		App:          "billing-api",
		Team:         "platform",
		Class:        "preview",
		Region:       "us-east-1",
		Repository:   "https://github.com/mcmoney/billing-api",
		Revision:     "main",
		QuotaProfile: "small",
	}
	class := domain.EnvironmentClass{
		Name:                    "preview",
		DefaultNamespaces:       1,
		QuotaProfile:            "small",
		PolicyPacks:             []string{"baseline-security"},
		EstimatedMonthlyCostUSD: 100,
	}

	if _, err := r.Reconcile(ctx, req, class); err != nil {
		t.Fatalf("Reconcile: %v", err)
	}

	checkoutDir := t.TempDir()
	runGit(t, "", "clone", remoteDir, checkoutDir)
	manifestPath := filepath.Join(checkoutDir, requestRelativePath(req), "namespace.yaml")
	if _, err := os.Stat(manifestPath); err != nil {
		t.Fatalf("expected manifest in remote checkout: %v", err)
	}

	req.Namespace = buildNamespace(req)
	if _, err := r.Deprovision(ctx, req); err != nil {
		t.Fatalf("Deprovision: %v", err)
	}

	checkoutDir2 := t.TempDir()
	runGit(t, "", "clone", remoteDir, checkoutDir2)
	if _, err := os.Stat(filepath.Join(checkoutDir2, requestRelativePath(req))); !os.IsNotExist(err) {
		t.Fatalf("expected request path to be removed, got err=%v", err)
	}
}

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	if dir != "" {
		cmd.Dir = dir
	}
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v failed: %v: %s", args, err, string(output))
	}
}
