package workflows

import (
	"context"
	"fmt"
	"path"
	"strconv"

	"github.com/cloudreve/Cloudreve/v4/application/dependency"
	"github.com/cloudreve/Cloudreve/v4/inventory/types"
	"github.com/cloudreve/Cloudreve/v4/pkg/cluster"
	"github.com/cloudreve/Cloudreve/v4/pkg/queue"
	"github.com/cloudreve/Cloudreve/v4/pkg/util"
)

const TaskTempPath = "fm_workflows"

// Summary keys shared by several task types.
const (
	SummaryKeySrcStr         = "src_str"
	SummaryKeySrcMultiple    = "src_multiple"
	SummaryKeySrcDstPolicyID = "dst_policy_id"
	SummaryKeyDstPolicyName  = "dst_policy_name"
	SummaryKeyFailed         = "failed"
	SummaryKeyTotal          = "total"
)

type NodeState struct {
	NodeID int `json:"node_id"`
	// AllowedNodes restricts auto-dispatch to the group's node pool, captured
	// at task creation so later group edits don't reroute queued tasks.
	AllowedNodes []int `json:"allowed_nodes,omitempty"`
}

// NodeSelection carries the caller-side node constraints for a new task:
// TargetNodeID is an explicit user pick (0 = auto), AllowedNodes is the
// group's eligible pool (empty = all).
type NodeSelection struct {
	TargetNodeID int
	AllowedNodes []int
}

func (s NodeSelection) state() NodeState {
	return NodeState{NodeID: s.TargetNodeID, AllowedNodes: s.AllowedNodes}
}

// allocateNode allocates a node for the task.
func allocateNode(ctx context.Context, dep dependency.Dep, state *NodeState, capability types.NodeCapability) (cluster.Node, error) {
	np, err := dep.NodePool(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get node pool: %w", err)
	}

	node, err := np.Get(ctx, capability, state.NodeID, state.AllowedNodes)
	if err != nil {
		return nil, fmt.Errorf("failed to get node: %w", err)
	}

	state.NodeID = node.ID()
	return node, nil
}

func prepareTempFolder(ctx context.Context, dep dependency.Dep, t queue.Task) (string, error) {
	settings := dep.SettingProvider()
	tempPath := util.DataPath(path.Join(settings.TempPath(ctx), TaskTempPath, strconv.Itoa(t.ID())))
	if err := util.CreatNestedFolder(tempPath); err != nil {
		return "", fmt.Errorf("failed to create temp folder: %w", err)
	}

	dep.Logger().Info("Temp folder created: %s", tempPath)
	return tempPath, nil
}
