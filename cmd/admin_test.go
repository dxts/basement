package cmd

import (
	"context"
	"strings"
	"testing"

	"github.com/cloudreve/Cloudreve/v4/ent/enttest"
	"github.com/cloudreve/Cloudreve/v4/ent/user"
	"github.com/cloudreve/Cloudreve/v4/inventory"
	"github.com/cloudreve/Cloudreve/v4/pkg/boolset"
	"github.com/stretchr/testify/require"
)

func TestCreateAdmin(t *testing.T) {
	client := enttest.Open(t, "sqlite3", "file:"+t.Name()+"?mode=memory&cache=shared")
	t.Cleanup(func() { require.NoError(t, client.Close()) })
	ctx := context.Background()
	client.Group.Create().SetName("Admin").SetPermissions(&boolset.BooleanSet{}).SaveX(ctx)
	client.Group.Create().SetName("User").SetPermissions(&boolset.BooleanSet{}).SaveX(ctx)
	users := inventory.NewUserClient(client)

	first, err := createAdmin(ctx, users, " Owner@Example.com ", strings.NewReader("secret-pass\n"))
	require.NoError(t, err)
	require.Equal(t, "owner@example.com", first.Email)
	require.Equal(t, user.StatusActive, first.Status)
	require.Equal(t, adminGroupID, client.User.GetX(ctx, first.ID).GroupUsers)
	require.NoError(t, inventory.CheckPassword(first, "secret-pass"))

	// Further admins on an existing install land in the admin group too.
	second, err := createAdmin(ctx, users, "second@example.com", strings.NewReader("another-pass"))
	require.NoError(t, err)
	require.Equal(t, adminGroupID, client.User.GetX(ctx, second.ID).GroupUsers)

	_, err = createAdmin(ctx, users, "owner@example.com", strings.NewReader("secret-pass\n"))
	require.ErrorContains(t, err, "already exists")

	_, err = createAdmin(ctx, users, "third@example.com", strings.NewReader("short\n"))
	require.ErrorContains(t, err, "6 to 128")

	_, err = createAdmin(ctx, users, "not-an-email", strings.NewReader("secret-pass\n"))
	require.ErrorContains(t, err, "invalid email")

	require.Equal(t, 2, client.User.Query().CountX(ctx))
}
