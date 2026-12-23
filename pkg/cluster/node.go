package cluster

import (
	"github.com/cloudreve/Cloudreve/v4/ent"
)

type (
	// Node is the main server's node row; archive and extract tasks resolve one.
	Node interface {
		ID() int
		Name() string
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
