package storage

import (
	"github.com/Markp1598M/Helm/pkg/release"
)

// ErrReleaseNotFound is returned when a release is not found
var ErrReleaseNotFound = errors.New("release not found")

// Storage represents a Helm storage backend
type Storage interface {
	Get(name string) (*release.Release, error)
	GetPrevious(name string) (*release.Release, error)
	SetStatus(name string, hook *release.Hook) error
	// Other methods...
}
