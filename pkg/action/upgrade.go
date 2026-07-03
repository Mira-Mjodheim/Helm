package action

import (
	"context"
	"fmt"

	"github.com/Markp1598M/Helm/pkg/cli"
	"github.com/Markp1598M/Helm/pkg/errs"
	"github.com/Markp1598M/Helm/pkg/hooks"
	"github.com/Markp1598M/Helm/pkg/release"
	"github.com/Markp1598M/Helm/pkg/storage"
)

// Upgrade performs an upgrade if provided a release.
func (u *Upgrade) Run(ctx context.Context) error {
	start := time.Now()
	// If atomic is set, we want to catch any errors and attempt to rollback.
	rollback := func(m string) error {
		u.log.Infof("Upgrade failed: %s", m)
		// If we're doing an atomic upgrade, we want to
		// recover to the previous state. So, we attempt
		// to rollback.
		if err := u.Rollback(ctx); err != nil {
			u.log.Errorf("Rollback failed: %s", err)
			return fmt.Errorf("rollback failed: %w", err)
		}
		return fmt.Errorf(m)
	}

	r, err := u.getInitialRelease(ctx)
	if err != nil {
		return rollback(err.Error())
	}

	// Store the previous release
	prevRelease, err := u.getPreviousRelease(ctx, r)
	if err != nil {
		return rollback(err.Error())
	}

	// Run pre-upgrade hooks
	if err := u.runPreUpgradeHooks(ctx, r); err != nil {
		return rollback(err.Error())
	}

	// Perform the upgrade
	if err := u.performUpgrade(ctx, r); err != nil {
		return rollback(err.Error())
	}

	// Run post-upgrade hooks
	if err := u.runPostUpgradeHooks(ctx, r); err != nil {
		// If post-upgrade hook fails, rollback
		return rollback(err.Error())
	}

	// If atomic, verify that upgrade was successful
	if u.Atomic && r.Status != release.StatusDeployed {
		return rollback("upgrade failed")
	}

	u.log.Infof("Upgrade complete in %s", time.Since(start))
	return nil
}

// runPostUpgradeHooks runs post-upgrade hooks if any are defined
func (u *Upgrade) runPostUpgradeHooks(ctx context.Context, r *release.Release) error {
	hooks, err := u.hooks(r, hooks.PostUpgrade)
	if err != nil {
		return err
	}

	for _, hook := range hooks {
		if err := u.runHook(ctx, hook); err != nil {
			u.log.Warnf("Post-upgrade hook %s failed: %s", hook.Name, err)
			// Mark hook as failed
			hook.Status = release.HookFailed
			if err := u.store.SetStatus(u.ReleaseName, hook); err != nil {
				u.log.Errorf("Failed to update hook status: %s", err)
			}
			return err
		}
	}

	return nil
}

// performUpgrade performs the actual upgrade
func (u *Upgrade) performUpgrade(ctx context.Context, r *release.Release) error {
	// Perform the upgrade
	if err := u.installer.Upgrade(ctx, r); err != nil {
		u.log.Errorf("Upgrade failed: %s", err)
		return err
	}

	return nil
}

// getInitialRelease retrieves the initial release
func (u *Upgrade) getInitialRelease(ctx context.Context) (*release.Release, error) {
	release, err := u.store.Get(u.ReleaseName)
	if err != nil {
		if errors.Is(err, storage.ErrReleaseNotFound) {
			release = &release.Release{
				Name: u.ReleaseName,
				Version: 1,
			}
		} else {
			return nil, err
		}
	}

	return release, nil
}

// getPreviousRelease retrieves the previous release
func (u *Upgrade) getPreviousRelease(ctx context.Context, r *release.Release) (*release.Release, error) {
	prevRelease, err := u.store.GetPrevious(u.ReleaseName)
	if err != nil {
		return nil, err
	}

	return prevRelease, nil
}

// runPreUpgradeHooks runs pre-upgrade hooks if any are defined
func (u *Upgrade) runPreUpgradeHooks(ctx context.Context, r *release.Release) error {
	hooks, err := u.hooks(r, hooks.PreUpgrade)
	if err != nil {
		return err
	}

	for _, hook := range hooks {
		if err := u.runHook(ctx, hook); err != nil {
			u.log.Warnf("Pre-upgrade hook %s failed: %s", hook.Name, err)
			// Mark hook as failed
			hook.Status = release.HookFailed
			if err := u.store.SetStatus(u.ReleaseName, hook); err != nil {
				u.log.Errorf("Failed to update hook status: %s", err)
			}
			return err
		}
	}

	return nil
}

// hooks retrieves hooks for a given phase
func (u *Upgrade) hooks(r *release.Release, phase string) ([]*release.Hook, error) {
	// Implement hooks retrieval logic
	return []*release.Hook{}, nil
}

// runHook runs a hook
func (u *Upgrade) runHook(ctx context.Context, hook *release.Hook) error {
	// Implement hook running logic
	return nil
}

// Rollback performs a rollback
func (u *Upgrade) Rollback(ctx context.Context) error {
	// Implement rollback logic
	return nil
}
