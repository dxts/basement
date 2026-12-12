package user

import (
	"context"

	"github.com/cloudreve/Cloudreve/v4/pkg/setting"
)

type cronSettingProvider struct {
	setting.Provider
	defaultGroup int
}

func (p cronSettingProvider) DefaultGroup(context.Context) int {
	return p.defaultGroup
}

func (p cronSettingProvider) AuditLogEnabled(context.Context, int) bool {
	return true
}
