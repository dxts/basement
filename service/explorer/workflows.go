package explorer

import (
	"context"
	"encoding/gob"
	"fmt"
	"github.com/cloudreve/Cloudreve/v4/pkg/hashid"
	"time"

	"github.com/cloudreve/Cloudreve/v4/application/dependency"
	"github.com/cloudreve/Cloudreve/v4/ent"
	"github.com/cloudreve/Cloudreve/v4/ent/node"
	"github.com/cloudreve/Cloudreve/v4/ent/task"
	"github.com/cloudreve/Cloudreve/v4/inventory"
	"github.com/cloudreve/Cloudreve/v4/inventory/types"
	"github.com/cloudreve/Cloudreve/v4/pkg/activity"
	"github.com/cloudreve/Cloudreve/v4/pkg/filemanager/fs"
	"github.com/cloudreve/Cloudreve/v4/pkg/filemanager/fs/dbfs"
	"github.com/cloudreve/Cloudreve/v4/pkg/filemanager/manager"
	"github.com/cloudreve/Cloudreve/v4/pkg/filemanager/workflows"
	"github.com/cloudreve/Cloudreve/v4/pkg/queue"
	"github.com/cloudreve/Cloudreve/v4/pkg/serializer"
	"github.com/gin-gonic/gin"
	"github.com/gofrs/uuid"
	"github.com/samber/lo"
	"slices"
)

// ItemMoveService 处理多文件/目录移动
type ItemMoveService struct {
	SrcDir string        `json:"src_dir" binding:"required,min=1,max=65535"`
	Src    ItemIDService `json:"src"`
	Dst    string        `json:"dst" binding:"required,min=1,max=65535"`
}

// ItemRenameService 处理多文件/目录重命名
type ItemRenameService struct {
	Src     ItemIDService `json:"src"`
	NewName string        `json:"new_name" binding:"required,min=1,max=255"`
}

// ItemService 处理多文件/目录相关服务
type ItemService struct {
	Items []uint `json:"items"`
	Dirs  []uint `json:"dirs"`
}

// ItemIDService 处理多文件/目录相关服务，字段值为HashID，可通过Raw()方法获取原始ID
type ItemIDService struct {
	Items      []string `json:"items"`
	Dirs       []string `json:"dirs"`
	Source     *ItemService
	Force      bool `json:"force"`
	UnlinkOnly bool `json:"unlink"`
}

// ItemDecompressService 文件解压缩任务服务
type ItemDecompressService struct {
	Src      string `json:"src"`
	Dst      string `json:"dst" binding:"required,min=1,max=65535"`
	Encoding string `json:"encoding"`
}

// ItemPropertyService 获取对象属性服务
type ItemPropertyService struct {
	ID        string `binding:"required"`
	TraceRoot bool   `form:"trace_root"`
	IsFolder  bool   `form:"is_folder"`
}

func init() {
	gob.Register(ItemIDService{})
}

// resolveNodeSelection validates the caller's target_node pick against group
// constraints and returns the NodeSelection for task creation. An empty
// target means auto dispatch; the group's allowed pool always applies.
func resolveNodeSelection(c *gin.Context, dep dependency.Dep, target string, capability types.NodeCapability) (*workflows.NodeSelection, error) {
	user := inventory.UserFromContext(c)
	sel := &workflows.NodeSelection{AllowedNodes: inventory.EffectiveGroup(user).Settings.AllowedNodes}

	if target == "" {
		return sel, nil
	}

	if !inventory.EffectiveGroup(user).Settings.AllowSelectNode {
		return nil, serializer.NewError(serializer.CodeGroupNotAllowed, "Group not allowed to select node", nil)
	}

	nodeID, err := dep.HashIDEncoder().Decode(target, hashid.NodeID)
	if err != nil {
		return nil, serializer.NewError(serializer.CodeParamErr, "Invalid target node", err)
	}

	if len(sel.AllowedNodes) > 0 && !slices.Contains(sel.AllowedNodes, nodeID) {
		return nil, serializer.NewError(serializer.CodeParamErr, "Target node not allowed for this group", nil)
	}

	n, err := dep.NodeClient().GetNodeById(c, nodeID)
	if err != nil || n.Status != node.StatusActive ||
		n.Capabilities == nil || !n.Capabilities.Enabled(int(capability)) {
		return nil, serializer.NewError(serializer.CodeParamErr, "Target node unavailable", err)
	}

	sel.TargetNodeID = nodeID
	return sel, nil
}

type (
	ArchiveWorkflowService struct {
		Src        []string `json:"src" binding:"required"`
		Dst        string   `json:"dst" binding:"required"`
		Encoding   string   `json:"encoding"`
		Password   string   `json:"password"`
		FileMask   []string `json:"file_mask"`
		TargetNode string   `json:"target_node" binding:"omitempty,max=64"`
	}
	CreateArchiveParamCtx struct{}
)

func (service *ArchiveWorkflowService) CreateExtractTask(c *gin.Context) (*TaskResponse, error) {
	dep := dependency.FromContext(c)
	user := inventory.UserFromContext(c)
	hasher := dep.HashIDEncoder()
	m := manager.NewFileManager(dep, user)
	defer m.Recycle()

	if !inventory.EffectiveGroup(user).Permissions.Enabled(int(types.GroupPermissionArchiveTask)) {
		return nil, serializer.NewError(serializer.CodeGroupNotAllowed, "Group not allowed to compress files", nil)
	}

	dst, err := fs.NewUriFromString(service.Dst)
	if err != nil {
		return nil, serializer.NewError(serializer.CodeParamErr, "Invalid destination", err)
	}

	if len(service.Src) == 0 {
		return nil, serializer.NewError(serializer.CodeParamErr, "No source files", nil)
	}

	// Validate destination
	if _, err := m.Get(c, dst, dbfs.WithRequiredCapabilities(dbfs.NavigatorCapabilityCreateFile)); err != nil {
		return nil, serializer.NewError(serializer.CodeParamErr, "Invalid destination", err)
	}

	// When multiple sources form a single multi-volume archive set, extract
	// from the first volume and pass all volumes to the task.
	src := service.Src[0]
	var volumes []string
	if first, ok := workflows.FirstVolumeURI(service.Src); ok {
		src = first
		volumes = service.Src
	}

	nodeSel, err := resolveNodeSelection(c, dep, service.TargetNode, types.NodeCapabilityExtractArchive)
	if err != nil {
		return nil, err
	}

	// Create task
	t, err := workflows.NewExtractArchiveTask(c, src, service.Dst, service.Encoding, service.Password, service.FileMask, volumes, *nodeSel)
	if err != nil {
		return nil, serializer.NewError(serializer.CodeCreateTaskError, "Failed to create task", err)
	}

	if err := dep.IoIntenseQueue(c).QueueTask(c, t); err != nil {
		return nil, serializer.NewError(serializer.CodeCreateTaskError, "Failed to queue task", err)
	}

	activity.Record(c, dep.SettingProvider(), dep.ActivityClient(), types.EventExtractArchive,
		activity.Extra(map[string]any{"src": service.Src, "dst": service.Dst}))
	return BuildTaskResponse(t, nil, hasher), nil
}

// CreateCompressTask Create task to create an archive file
func (service *ArchiveWorkflowService) CreateCompressTask(c *gin.Context) (*TaskResponse, error) {
	dep := dependency.FromContext(c)
	user := inventory.UserFromContext(c)
	hasher := dep.HashIDEncoder()
	m := manager.NewFileManager(dep, user)
	defer m.Recycle()

	if !inventory.EffectiveGroup(user).Permissions.Enabled(int(types.GroupPermissionArchiveTask)) {
		return nil, serializer.NewError(serializer.CodeGroupNotAllowed, "Group not allowed to compress files", nil)
	}

	dst, err := fs.NewUriFromString(service.Dst)
	if err != nil {
		return nil, serializer.NewError(serializer.CodeParamErr, "Invalid destination", err)
	}

	// Create a placeholder file then delete it to validate the destination
	session, err := m.PrepareUpload(c, &fs.UploadRequest{
		Props: &fs.UploadProps{
			Uri:             dst,
			Size:            0,
			UploadSessionID: uuid.Must(uuid.NewV4()).String(),
			ExpireAt:        time.Now().Add(time.Second * 3600),
		},
	})
	if err != nil {
		return nil, err
	}
	m.OnUploadFailed(c, session)

	nodeSel, err := resolveNodeSelection(c, dep, service.TargetNode, types.NodeCapabilityCreateArchive)
	if err != nil {
		return nil, err
	}

	// Create task
	t, err := workflows.NewCreateArchiveTask(c, service.Src, service.Dst, *nodeSel)
	if err != nil {
		return nil, serializer.NewError(serializer.CodeCreateTaskError, "Failed to create task", err)
	}

	if err := dep.IoIntenseQueue(c).QueueTask(c, t); err != nil {
		return nil, serializer.NewError(serializer.CodeCreateTaskError, "Failed to queue task", err)
	}

	activity.Record(c, dep.SettingProvider(), dep.ActivityClient(), types.EventCreateArchive,
		activity.Extra(map[string]any{"src": service.Src, "dst": service.Dst}))
	return BuildTaskResponse(t, nil, hasher), nil
}

type (
	ImportWorkflowService struct {
		Src              string `json:"src" binding:"required"`
		Dst              string `json:"dst" binding:"required"`
		ExtractMediaMeta bool   `json:"extract_media_meta"`
		UserID           string `json:"user_id" binding:"required"`
		Recursive        bool   `json:"recursive"`
		PolicyID         int    `json:"policy_id" binding:"required"`
	}
	CreateImportParamCtx struct{}
)

func (service *ImportWorkflowService) CreateImportTask(c *gin.Context) (*TaskResponse, error) {
	dep := dependency.FromContext(c)
	user := inventory.UserFromContext(c)
	hasher := dep.HashIDEncoder()
	m := manager.NewFileManager(dep, user)
	defer m.Recycle()

	if !inventory.EffectiveGroup(user).Permissions.Enabled(int(types.GroupPermissionIsAdmin)) {
		return nil, serializer.NewError(serializer.CodeGroupNotAllowed, "Only admin can import files", nil)
	}

	userId, err := hasher.Decode(service.UserID, hashid.UserID)
	if err != nil {
		return nil, serializer.NewError(serializer.CodeParamErr, "Invalid user id", err)
	}

	owner, err := dep.UserClient().GetLoginUserByID(c, userId)
	if err != nil || owner.ID == 0 {
		return nil, serializer.NewError(serializer.CodeDBError, "Failed to get user", err)
	}

	dst, err := fs.NewUriFromString(fs.NewMyUri(service.UserID))
	if err != nil {
		return nil, serializer.NewError(serializer.CodeParamErr, "Invalid destination", err)
	}

	// Resolve policy name for the task summary; best-effort, the task itself
	// validates the policy at execution time.
	var policyName string
	if policy, err := dep.StoragePolicyClient().GetPolicyByID(c, service.PolicyID); err == nil {
		policyName = policy.Name
	}

	// Create task
	t, err := workflows.NewImportTask(c, owner, service.Src, service.Recursive, dst.Join(service.Dst).String(), service.PolicyID, policyName)
	if err != nil {
		return nil, serializer.NewError(serializer.CodeCreateTaskError, "Failed to create task", err)
	}

	if err := dep.IoIntenseQueue(c).QueueTask(c, t); err != nil {
		return nil, serializer.NewError(serializer.CodeCreateTaskError, "Failed to queue task", err)
	}

	return BuildTaskResponse(t, nil, hasher), nil
}

type (
	ListTaskService struct {
		PageSize      int    `form:"page_size" binding:"required,min=10,max=100"`
		Category      string `form:"category" binding:"required,eq=general"`
		NextPageToken string `form:"next_page_token"`
	}
	ListTaskParamCtx struct{}
)

func (service *ListTaskService) ListTasks(c *gin.Context) (*TaskListResponse, error) {
	dep := dependency.FromContext(c)
	user := inventory.UserFromContext(c)
	hasher := dep.HashIDEncoder()
	taskClient := dep.TaskClient()

	args := &inventory.ListTaskArgs{
		PaginationArgs: &inventory.PaginationArgs{
			UseCursorPagination: true,
			PageToken:           service.NextPageToken,
			PageSize:            service.PageSize,
		},
		Types:         []string{queue.CreateArchiveTaskType, queue.ExtractArchiveTaskType, queue.RelocateTaskType, queue.ImportTaskType},
		UserID:        user.ID,
		ExcludeHidden: true,
	}

	// Get tasks
	res, err := taskClient.List(c, args)
	if err != nil {
		return nil, serializer.NewError(serializer.CodeDBError, "Failed to query tasks", err)
	}

	tasks := make([]queue.Task, 0, len(res.Tasks))
	nodeMap := make(map[int]*ent.Node)
	for _, t := range res.Tasks {
		task, err := queue.NewTaskFromModel(t)
		if err != nil {
			return nil, serializer.NewError(serializer.CodeDBError, "Failed to parse task", err)
		}

		summary := task.Summarize(hasher)
		if summary != nil && summary.NodeID > 0 {
			if _, ok := nodeMap[summary.NodeID]; !ok {
				nodeMap[summary.NodeID] = nil
			}
		}
		tasks = append(tasks, task)
	}

	// Get nodes
	nodes, err := dep.NodeClient().ListActiveNodes(c, lo.Keys(nodeMap))
	if err != nil {
		return nil, serializer.NewError(serializer.CodeDBError, "Failed to query nodes", err)
	}
	for _, n := range nodes {
		nodeMap[n.ID] = n
	}

	// Build response
	return BuildTaskListResponse(tasks, res, nodeMap, hasher), nil
}

func TaskPhaseProgress(c *gin.Context, taskID int) (queue.Progresses, error) {
	dep := dependency.FromContext(c)
	u := inventory.UserFromContext(c)
	r := dep.TaskRegistry()
	t, found := r.Get(taskID)
	if !found || (t.Owner().ID != u.ID && !inventory.EffectiveGroup(u).Permissions.Enabled(int(types.GroupPermissionIsAdmin))) {
		return queue.Progresses{}, nil
	}

	return t.Progress(c), nil
}

// queueForTaskType maps a persisted task type to the dependency queue that
// owns it. Other task types are not retryable from the UI.
func queueForTaskType(c *gin.Context, dep dependency.Dep, taskType string) (queue.Queue, error) {
	switch taskType {
	case queue.CreateArchiveTaskType, queue.ExtractArchiveTaskType, queue.RelocateTaskType, queue.ImportTaskType:
		return dep.IoIntenseQueue(c), nil
	case queue.MediaMetaTaskType, queue.FullTextIndexTaskType, queue.FullTextDeleteTaskType,
		queue.FullTextRebuildTaskType, queue.FullTextCopyTaskType, queue.FullTextChangeOwnerTaskType:
		return dep.MediaMetaQueue(c), nil
	case queue.EntityRecycleRoutineTaskType, queue.ExplicitEntityRecycleTaskType, queue.UploadSentinelCheckTaskType:
		return dep.EntityRecycleQueue(c), nil
	}
	return nil, fmt.Errorf("task type %q is not retryable", taskType)
}

// RetryTask re-queues a failed task with its original args (#2823).
func RetryTask(c *gin.Context, taskID int) error {
	dep := dependency.FromContext(c)
	u := inventory.UserFromContext(c)
	taskClient := dep.TaskClient()

	ctx := context.WithValue(c, inventory.LoadTaskUser{}, true)
	ctx = context.WithValue(ctx, inventory.LoadUserGroup{}, true)
	model, err := taskClient.GetTaskByID(ctx, taskID)
	if err != nil {
		return serializer.NewError(serializer.CodeNotFound, "Task not found", err)
	}

	if model.UserTasks != u.ID && !inventory.EffectiveGroup(u).Permissions.Enabled(int(types.GroupPermissionIsAdmin)) {
		return serializer.NewError(serializer.CodeNotFound, "Task not found", nil)
	}

	if model.Status != task.StatusError {
		return serializer.NewError(serializer.CodeParamErr, "Only failed tasks can be retried", nil)
	}

	resumed, err := queue.NewTaskFromModel(model)
	if err != nil {
		return serializer.NewError(serializer.CodeInternalSetting, "Failed to rebuild task", err)
	}

	q, err := queueForTaskType(c, dep, model.Type)
	if err != nil {
		return serializer.NewError(serializer.CodeParamErr, "Task type is not retryable", err)
	}

	if err := q.QueueTask(c, resumed); err != nil {
		return serializer.NewError(serializer.CodeCreateTaskError, "Failed to queue task", err)
	}

	return nil
}

// CancelTask terminates a queued or suspending task (#2270).
func CancelTask(c *gin.Context, taskID int) error {
	dep := dependency.FromContext(c)
	u := inventory.UserFromContext(c)
	taskClient := dep.TaskClient()

	ctx := context.WithValue(c, inventory.LoadTaskUser{}, true)
	model, err := taskClient.GetTaskByID(ctx, taskID)
	if err != nil {
		return serializer.NewError(serializer.CodeNotFound, "Task not found", err)
	}

	if model.UserTasks != u.ID && !inventory.EffectiveGroup(u).Permissions.Enabled(int(types.GroupPermissionIsAdmin)) {
		return serializer.NewError(serializer.CodeNotFound, "Task not found", nil)
	}

	switch model.Status {
	case task.StatusQueued, task.StatusSuspending:
		q, err := queueForTaskType(c, dep, model.Type)
		if err != nil {
			return serializer.NewError(serializer.CodeParamErr, "Task type cannot be canceled", err)
		}
		if q.CancelTask(ctx, taskID) {
			return nil
		}
		// Not in the in-memory registry (e.g. after a restart before
		// resume); persist the cancel so it won't be picked up later.
		if err := taskClient.SetStatusByID(ctx, taskID, task.StatusCanceled); err != nil {
			return serializer.NewError(serializer.CodeDBError, "Failed to cancel task", err)
		}
		return nil
	case task.StatusProcessing:
		return serializer.NewError(serializer.CodeParamErr, "Running task cannot be canceled", nil)
	default:
		return serializer.NewError(serializer.CodeParamErr, "Only queued or running tasks can be canceled", nil)
	}
}

// DeleteTask hides a finished task record from its owner's list. The row
// is kept so admins retain the history (#2270 follow-up, user request).
func DeleteTask(c *gin.Context, taskID int) error {
	dep := dependency.FromContext(c)
	u := inventory.UserFromContext(c)
	taskClient := dep.TaskClient()

	model, err := taskClient.GetTaskByID(c, taskID)
	if err != nil {
		return serializer.NewError(serializer.CodeNotFound, "Task not found", err)
	}

	if model.UserTasks != u.ID && !inventory.EffectiveGroup(u).Permissions.Enabled(int(types.GroupPermissionIsAdmin)) {
		return serializer.NewError(serializer.CodeNotFound, "Task not found", nil)
	}

	switch model.Status {
	case task.StatusCompleted, task.StatusError, task.StatusCanceled:
	default:
		return serializer.NewError(serializer.CodeParamErr, "Only finished tasks can be deleted", nil)
	}

	if err := taskClient.HideByIDs(c, model.UserTasks, taskID); err != nil {
		return serializer.NewError(serializer.CodeDBError, "Failed to delete task", err)
	}
	return nil
}

type (
	RebuildFTSIndexWorkflowService struct {
		FilteredStoragePolicy []int `json:"filtered_storage_policy"`
	}
	CreateRebuildFTSIndexParamCtx struct{}
)

func (service *RebuildFTSIndexWorkflowService) CreateRebuildFTSIndexTask(c *gin.Context) (*TaskResponse, error) {
	dep := dependency.FromContext(c)
	user := inventory.UserFromContext(c)
	hasher := dep.HashIDEncoder()
	m := manager.NewFileManager(dep, user)
	defer m.Recycle()

	if !inventory.EffectiveGroup(user).Permissions.Enabled(int(types.GroupPermissionIsAdmin)) {
		return nil, serializer.NewError(serializer.CodeGroupNotAllowed, "Only admin can import files", nil)
	}

	// Create task
	t, err := workflows.NewRebuildIndexTask(c, user, service.FilteredStoragePolicy)
	if err != nil {
		return nil, serializer.NewError(serializer.CodeCreateTaskError, "Failed to create task", err)
	}

	if err := dep.MediaMetaQueue(c).QueueTask(c, t); err != nil {
		return nil, serializer.NewError(serializer.CodeCreateTaskError, "Failed to queue task", err)
	}

	return BuildTaskResponse(t, nil, hasher), nil
}

type (
	BlobAuditWorkflowService struct {
		PolicyID int  `json:"policy_id" binding:"required,min=1"`
		Delete   bool `json:"delete"`
	}
	BlobAuditParamCtx struct{}
)

// CreateBlobAuditTask queues a blob-vs-database audit for one storage policy.
func (service *BlobAuditWorkflowService) CreateBlobAuditTask(c *gin.Context) (*TaskResponse, error) {
	dep := dependency.FromContext(c)
	user := inventory.UserFromContext(c)
	hasher := dep.HashIDEncoder()

	if !inventory.EffectiveGroup(user).Permissions.Enabled(int(types.GroupPermissionIsAdmin)) {
		return nil, serializer.NewError(serializer.CodeGroupNotAllowed, "Only admin can run a blob audit", nil)
	}

	if _, err := dep.StoragePolicyClient().GetPolicyByID(c, service.PolicyID); err != nil {
		return nil, serializer.NewError(serializer.CodeNotFound, "Storage policy not found", err)
	}

	t, err := workflows.NewBlobAuditTask(c, user, service.PolicyID, service.Delete)
	if err != nil {
		return nil, serializer.NewError(serializer.CodeCreateTaskError, "Failed to create task", err)
	}

	if err := dep.IoIntenseQueue(c).QueueTask(c, t); err != nil {
		return nil, serializer.NewError(serializer.CodeCreateTaskError, "Failed to queue task", err)
	}

	return BuildTaskResponse(t, nil, hasher), nil
}
