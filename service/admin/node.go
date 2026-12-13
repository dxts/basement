package admin

import (
	"context"

	"github.com/cloudreve/Cloudreve/v4/application/dependency"
	"github.com/cloudreve/Cloudreve/v4/ent"
	nodeent "github.com/cloudreve/Cloudreve/v4/ent/node"
	"github.com/cloudreve/Cloudreve/v4/inventory"
	"github.com/cloudreve/Cloudreve/v4/pkg/cluster"
	"github.com/cloudreve/Cloudreve/v4/pkg/request"
	"github.com/cloudreve/Cloudreve/v4/pkg/serializer"
	"github.com/gin-gonic/gin"
)

const (
	nodeStatusCondition = "node_status"
)

func (service *AdminListService) Nodes(c *gin.Context) (*ListNodeResponse, error) {
	dep := dependency.FromContext(c)
	nodeClient := dep.NodeClient()

	ctx := context.WithValue(c, inventory.LoadNodeStoragePolicy{}, true)
	res, err := nodeClient.ListNodes(ctx, &inventory.ListNodeParameters{
		PaginationArgs: &inventory.PaginationArgs{
			Page:     service.Page - 1,
			PageSize: service.PageSize,
			OrderBy:  service.OrderBy,
			Order:    inventory.OrderDirection(service.OrderDirection),
		},
		Status: nodeent.Status(service.Conditions[nodeStatusCondition]),
	})

	if err != nil {
		return nil, serializer.NewError(serializer.CodeDBError, "Failed to list nodes", err)
	}

	return &ListNodeResponse{Nodes: res.Nodes, Pagination: res.PaginationResults}, nil
}

type (
	SingleNodeService struct {
		ID int `uri:"id" json:"id" binding:"required"`
	}
	SingleNodeParamCtx struct{}
)

func (service *SingleNodeService) Get(c *gin.Context) (*GetNodeResponse, error) {
	dep := dependency.FromContext(c)
	nodeClient := dep.NodeClient()

	ctx := context.WithValue(c, inventory.LoadNodeStoragePolicy{}, true)
	node, err := nodeClient.GetNodeById(ctx, service.ID)
	if err != nil {
		return nil, serializer.NewError(serializer.CodeDBError, "Failed to get node", err)
	}

	return &GetNodeResponse{Node: node}, nil
}

type (
	TestNodeDownloaderService struct {
		Node *ent.Node `json:"node" binding:"required"`
	}
	TestNodeDownloaderParamCtx struct{}
)

func (service *TestNodeDownloaderService) Test(c *gin.Context) (string, error) {
	dep := dependency.FromContext(c)
	dl, err := cluster.NewDownloader(c, dep.RequestClient(request.WithContext(c)), dep.SettingProvider(), service.Node.Settings)
	if err != nil {
		return "", serializer.NewError(serializer.CodeParamErr, "Failed to create downloader", err)
	}

	version, err := dl.Test(c)
	if err != nil {
		return "", serializer.NewError(serializer.CodeParamErr, "Failed to test downloader: "+err.Error(), nil)
	}

	return version, nil
}

type (
	UpsertNodeService struct {
		Node *ent.Node `json:"node" binding:"required"`
	}
	UpsertNodeParamCtx struct{}
)

func (s *UpsertNodeService) Update(c *gin.Context) (*GetNodeResponse, error) {
	dep := dependency.FromContext(c)
	nodeClient := dep.NodeClient()

	if s.Node.ID == 0 {
		return nil, serializer.NewError(serializer.CodeParamErr, "ID is required", nil)
	}

	// Only the main node can be edited; this never creates rows or changes the type.
	existing, err := nodeClient.GetNodeById(c, s.Node.ID)
	if err != nil {
		return nil, serializer.NewError(serializer.CodeDBError, "Failed to get node", err)
	}

	if existing.Type != nodeent.TypeMaster || s.Node.Type != nodeent.TypeMaster {
		return nil, serializer.NewError(serializer.CodeParamErr, "Only the main node can be updated", nil)
	}

	node, err := nodeClient.Upsert(c, s.Node)
	if err != nil {
		return nil, serializer.NewError(serializer.CodeDBError, "Failed to update node", err)
	}

	// reload node pool
	np, err := dep.NodePool(c)
	if err != nil {
		return nil, serializer.NewError(serializer.CodeInternalSetting, "Failed to get node pool", err)
	}
	np.Upsert(c, node)

	// Clear policy cache since some this node maybe cached by some storage policy
	kv := dep.KV()
	kv.Delete(inventory.StoragePolicyCacheKey)

	service := &SingleNodeService{ID: node.ID}
	return service.Get(c)
}
