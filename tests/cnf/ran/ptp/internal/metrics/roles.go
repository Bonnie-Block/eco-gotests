package metrics

import (
	"context"
	"errors"
	"fmt"

	prometheusv1 "github.com/prometheus/client_golang/api/prometheus/v1"
	"github.com/prometheus/common/model"
)

// ErrNoInterfaceRoleSamples is returned when openshift_ptp_interface_role returns no samples for the requested
// selectors. Callers may fall back to PtpConfig-derived clock types when this error is returned.
var ErrNoInterfaceRoleSamples = errors.New("no openshift_ptp_interface_role samples")

// HasFollowerInterface reports whether any ptp4l interface on nodeName currently has the follower (slave) role.
// Grandmaster-only topologies with no slave ports return false. An empty result vector returns
// ErrNoInterfaceRoleSamples so callers can distinguish "unknown" from "no follower".
func HasFollowerInterface(ctx context.Context, client prometheusv1.API, nodeName string) (bool, error) {
	if nodeName == "" {
		return false, fmt.Errorf("node name must not be empty")
	}

	roleQuery := InterfaceRoleQuery{
		Node:    Equals(nodeName),
		Process: Equals(ProcessPTP4L),
	}

	result, err := ExecuteQuery(ctx, client, roleQuery)
	if err != nil {
		return false, fmt.Errorf("failed to query interface roles on node %s: %w", nodeName, err)
	}

	hasFollower, err := followerPresentInRoleSamples(result)
	if err != nil {
		return false, fmt.Errorf("%w for process=ptp4l on node %s", err, nodeName)
	}

	return hasFollower, nil
}

// followerPresentInRoleSamples reports whether any sample in the interface-role vector is FOLLOWER/SLAVE.
func followerPresentInRoleSamples(samples model.Vector) (bool, error) {
	if len(samples) == 0 {
		return false, ErrNoInterfaceRoleSamples
	}

	for _, sample := range samples {
		if PtpInterfaceRole(sample.Value) == InterfaceRoleFollower {
			return true, nil
		}
	}

	return false, nil
}
