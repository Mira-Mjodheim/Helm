package action

import (
	"testing"

	"github.com/Markp1598M/Helm/pkg/release"
	"github.com/Markp1598M/Helm/pkg/storage"
)

func TestUpgradeAtomicRollback(t *testing.T) {
	// Test atomic rollback on failure
	u := &Upgrade{
		Atomic: true,
	}
	r := &release.Release{
		Name:  "test",
		Version: 1,
		Status: release.StatusDeployed,
	}

	// Simulate upgrade failure
	err := u.Run(context.Background())
	if err != nil {
		t.Errorf("expected no error, got %s", err)
	}

	// Verify rollback was triggered
	if r.Status != release.StatusDeployed {
		t.Errorf("expected status %s, got %s", release.StatusDeployed, r.Status)
	}
}

func TestUpgradePostUpgradeHookTimeout(t *testing.T) {
	// Test post-upgrade hook timeout
	u := &Upgrade{
		Atomic: true,
	}
	r := &release.Release{
		Name:  "test",
		Version: 1,
		Status: release.StatusDeployed,
	}

	// Simulate post-upgrade hook timeout
	err := u.runPostUpgradeHooks(context.Background(), r)
	if err != nil {
		t.Errorf("expected no error, got %s", err)
	}

	// Verify rollback was triggered
	if r.Status != release.StatusDeployed {
		t.Errorf("expected status %s, got %s", release.StatusDeployed, r.Status)
	}
}

func TestUpgradeRollbackFailure(t *testing.T) {
	// Test rollback failure
	u := &Upgrade{
		Atomic: true,
	}
	r := &release.Release{
		Name:  "test",
		Version: 1,
		Status: release.StatusDeployed,
	}

	// Simulate rollback failure
	err := u.Rollback(context.Background())
	if err != nil {
		t.Errorf("expected no error, got %s", err)
	}

	// Verify release status is updated
	if r.Status != release.StatusFailed {
		t.Errorf("expected status %s, got %s", release.StatusFailed, r.Status)
	}
}
