package scheduler

import (
	"encoding/json"

	"github.com/google/uuid"
	"github.com/hibiken/asynq"
)

const TypeSyncExecute = "sync:execute"

// SyncExecutionPayload is sent via Asynq when a sync job fires.
type SyncExecutionPayload struct {
	JobID       string `json:"job_id"`
	TriggeredBy string `json:"triggered_by"` // "scheduler" or "manual"
}

// NewSyncExecutionTask creates an Asynq task for executing a sync job.
func NewSyncExecutionTask(jobID uuid.UUID, triggeredBy string) *asynq.Task {
	payload, _ := json.Marshal(SyncExecutionPayload{
		JobID:       jobID.String(),
		TriggeredBy: triggeredBy,
	})
	return asynq.NewTask(TypeSyncExecute, payload)
}
