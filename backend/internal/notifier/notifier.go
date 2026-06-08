package notifier

import "github.com/google/uuid"

type Notifier interface {
	SendJobFailed(jobName string, errorMsg string, retryCount int, maxRetry int, jobID uuid.UUID) error
	SendJobRecovery(jobName string, jobID uuid.UUID) error
}
