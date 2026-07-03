package release

import (
	"time"

	"github.com/Markp1598M/Helm/pkg/storage"
)

// Status represents the status of a release
type Status string

const (
	// StatusDeployed indicates a release is deployed
	StatusDeployed Status = "deployed"
	// StatusFailed indicates a release failed
	StatusFailed Status = "failed"
	// StatusPendingUpgrade indicates a release is pending upgrade
	StatusPendingUpgrade Status = "pending-upgrade"
)

// Release represents a Helm release
type Release struct {
	Name      string    `json:"name"`
	Version   int       `json:"version"`
	Status    Status    `json:"status"`
	Namespace string    `json:"namespace"`
	// Other fields...
}

// Hook represents a hook
type Hook struct {
	Name     string    `json:"name"`
	Phase    string    `json:"phase"`
	Status   Status    `json:"status"`
	Weight   int       `json:"weight"`
	// Other fields...
}
