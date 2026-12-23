package queue

import (
	"context"
	"testing"

	"github.com/cloudreve/Cloudreve/v4/ent"
	"github.com/cloudreve/Cloudreve/v4/ent/task"
	"github.com/stretchr/testify/require"
)

func TestRetiredTaskTypeLoads(t *testing.T) {
	m := &ent.Task{ID: 7, Type: RemoteDownloadTaskType, Status: task.StatusQueued}
	got, err := NewTaskFromModel(m)
	require.NoError(t, err)
	require.Equal(t, 7, got.ID())
	require.Equal(t, RemoteDownloadTaskType, got.Type())
	require.NotNil(t, got.Summarize(nil))

	status, err := got.Do(context.Background())
	require.Error(t, err)
	require.Equal(t, task.StatusError, status)
}
