package inventory

import (
	"context"
	"testing"

	"github.com/cloudreve/Cloudreve/v4/ent/enttest"
	"github.com/stretchr/testify/require"
)

// Settings added after an installation shipped
// have no DB row; Set must insert them instead of silently updating zero rows.
func TestSettingSetUpsertsMissingRows(t *testing.T) {
	client := enttest.Open(t, "sqlite3", "file:"+t.Name()+"?mode=memory&cache=shared")
	defer client.Close()
	c := NewSettingClient(client, nil)
	ctx := context.Background()

	// New key: inserted, not silently dropped.
	err := c.Set(ctx, map[string]string{"new_key_a": "1", "new_key_b": "100"})
	require.NoError(t, err)

	v, err := c.Get(ctx, "new_key_a")
	require.NoError(t, err)
	require.Equal(t, "1", v)

	got, err := c.Gets(ctx, []string{"new_key_a", "new_key_b"})
	require.NoError(t, err)
	require.Equal(t, "100", got["new_key_b"])

	// Existing key: updated in place, still a single row.
	err = c.Set(ctx, map[string]string{"new_key_a": "0"})
	require.NoError(t, err)

	v, err = c.Get(ctx, "new_key_a")
	require.NoError(t, err)
	require.Equal(t, "0", v)

	count, err := client.Setting.Query().Count(ctx)
	require.NoError(t, err)
	require.Equal(t, 2, count)
}
