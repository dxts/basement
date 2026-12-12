package user

import (
	"context"

	"github.com/cloudreve/Cloudreve/v4/application/dependency"
	"github.com/cloudreve/Cloudreve/v4/inventory/types"
	"github.com/cloudreve/Cloudreve/v4/pkg/activity"
	"github.com/cloudreve/Cloudreve/v4/pkg/crontab"
	"github.com/cloudreve/Cloudreve/v4/pkg/setting"
)

func init() {
	crontab.Register(setting.CronTypeGrantExpire, func(ctx context.Context) {
		dep := dependency.FromContext(ctx)
		expired, err := dep.UserClient().ExpireMemberships(ctx)
		if err != nil {
			dep.Logger().Error("Failed to expire group memberships: %s", err)
			return
		}
		for _, m := range expired {
			activity.Record(ctx, dep.SettingProvider(), dep.ActivityClient(), types.EventMembershipUnsubscribe,
				activity.Actor(m.UserID), activity.Extra(map[string]any{
					"from_group": m.GroupID, "to_group": 0,
				}))
		}
	})
}
