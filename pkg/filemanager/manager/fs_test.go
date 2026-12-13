package manager

import (
	"context"
	"testing"

	"github.com/cloudreve/Cloudreve/v4/ent"
	"github.com/cloudreve/Cloudreve/v4/inventory/types"
	"github.com/stretchr/testify/require"
)

func TestGetStorageDriverRemovedRemotePolicy(t *testing.T) {
	m := &manager{}
	_, err := m.GetStorageDriver(context.Background(), &ent.StoragePolicy{Type: types.PolicyTypeRemote})
	require.ErrorIs(t, err, ErrRemotePolicyRemoved)
}
