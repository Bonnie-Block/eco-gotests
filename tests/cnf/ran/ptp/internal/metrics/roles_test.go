//go:build unit_test

package metrics

import (
	"errors"
	"testing"

	"github.com/prometheus/common/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFollowerPresentInRoleSamples(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name          string
		samples       model.Vector
		expected      bool
		expectedErrIs error
	}{
		{
			name:          "empty vector is unknown",
			samples:       model.Vector{},
			expectedErrIs: ErrNoInterfaceRoleSamples,
		},
		{
			name: "leader and faulty only",
			samples: model.Vector{
				&model.Sample{Value: model.SampleValue(InterfaceRoleLeader)},
				&model.Sample{Value: model.SampleValue(InterfaceRoleFaulty)},
			},
			expected: false,
		},
		{
			name: "follower present among mixed roles",
			samples: model.Vector{
				&model.Sample{Value: model.SampleValue(InterfaceRoleLeader)},
				&model.Sample{Value: model.SampleValue(InterfaceRoleFollower)},
				&model.Sample{Value: model.SampleValue(InterfaceRoleListening)},
			},
			expected: true,
		},
		{
			name: "listening only is not follower",
			samples: model.Vector{
				&model.Sample{Value: model.SampleValue(InterfaceRoleListening)},
			},
			expected: false,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			hasFollower, err := followerPresentInRoleSamples(testCase.samples)
			if testCase.expectedErrIs != nil {
				require.Error(t, err)
				assert.True(t, errors.Is(err, testCase.expectedErrIs))
				assert.False(t, hasFollower)

				return
			}

			require.NoError(t, err)
			assert.Equal(t, testCase.expected, hasFollower)
		})
	}
}
