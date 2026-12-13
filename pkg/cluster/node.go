package cluster

import (
	"context"
	"errors"

	"github.com/cloudreve/Cloudreve/v4/ent"
	"github.com/cloudreve/Cloudreve/v4/inventory/types"
	"github.com/cloudreve/Cloudreve/v4/pkg/downloader"
	"github.com/cloudreve/Cloudreve/v4/pkg/downloader/aria2"
	"github.com/cloudreve/Cloudreve/v4/pkg/downloader/qbittorrent"
	"github.com/cloudreve/Cloudreve/v4/pkg/downloader/ytdlp"
	"github.com/cloudreve/Cloudreve/v4/pkg/logging"
	"github.com/cloudreve/Cloudreve/v4/pkg/request"
	"github.com/cloudreve/Cloudreve/v4/pkg/setting"
)

type (
	// Node is the main server's node row; archive, extract and remote download tasks resolve one.
	Node interface {
		ID() int
		Name() string
		// CreateDownloader creates a downloader instance from the node for remote download tasks.
		CreateDownloader(ctx context.Context, c request.Client, settings setting.Provider) (downloader.Downloader, error)
		// Settings returns the settings of the node.
		Settings(ctx context.Context) *types.NodeSetting
	}

	masterNode struct {
		model *ent.Node
	}
)

func newMasterNode(model *ent.Node) *masterNode {
	return &masterNode{model: model}
}

func (b *masterNode) ID() int {
	return b.model.ID
}

func (b *masterNode) Name() string {
	return b.model.Name
}

func (b *masterNode) Settings(ctx context.Context) *types.NodeSetting {
	return b.model.Settings
}

func (b *masterNode) CreateDownloader(ctx context.Context, c request.Client, settings setting.Provider) (downloader.Downloader, error) {
	return NewDownloader(ctx, c, settings, b.Settings(ctx))
}

// NewDownloader creates a new downloader instance from the node for remote download tasks.
func NewDownloader(ctx context.Context, c request.Client, settings setting.Provider, options *types.NodeSetting) (downloader.Downloader, error) {
	if options.Provider == types.DownloaderProviderQBittorrent {
		return qbittorrent.NewClient(logging.FromContext(ctx), c, settings, options.QBittorrentSetting)
	} else if options.Provider == types.DownloaderProviderYtDlp {
		return ytdlp.New(logging.FromContext(ctx), settings, options.YtdlpSetting), nil
	} else if options.Provider == types.DownloaderProviderAria2 {
		return aria2.New(logging.FromContext(ctx), settings, options.Aria2Setting), nil
	} else if options.Provider == "" {
		return nil, errors.New("downloader not configured for this node")
	} else {
		return nil, errors.New("unknown downloader provider")
	}
}
