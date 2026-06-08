package scheduler

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"database-sync/internal/config"
	"database-sync/internal/model"
	"database-sync/internal/repository"

	"github.com/google/uuid"
	"github.com/hibiken/asynq"
	"github.com/robfig/cron/v3"
	"gorm.io/gorm"
)

// ScheduleConfig types mirror the JSON stored in sync_jobs.schedule_config.
type (
	ScheduleInterval struct {
		Value int    `json:"value"`
		Unit  string `json:"unit"` // minutes, hours, days
	}
	ScheduleCron struct {
		Expression string `json:"expression"`
	}
	ScheduleOneTime struct {
		RunAt string `json:"run_at"` // RFC3339
	}
)

// Scheduler manages cron entries and Asynq enqueuing for sync jobs.
type Scheduler struct {
	db          *gorm.DB
	cfg         *config.Config
	cron        *cron.Cron
	asynqClient *asynq.Client
	jobRepo     *repository.JobRepo
	entries     map[uuid.UUID]cron.EntryID
	mu          sync.Mutex
}

// NewScheduler creates a new Scheduler. Call Start() to begin.
func NewScheduler(db *gorm.DB, cfg *config.Config) *Scheduler {
	return &Scheduler{
		db:      db,
		cfg:     cfg,
		cron:    cron.New(cron.WithLocation(time.UTC)),
		jobRepo: repository.NewJobRepo(db),
		entries: make(map[uuid.UUID]cron.EntryID),
	}
}

// Start loads all active scheduled jobs, registers cron entries, and starts the cron engine.
// Also initialises the Asynq client for task enqueuing.
func (s *Scheduler) Start() error {
	s.asynqClient = asynq.NewClient(asynq.RedisClientOpt{Addr: s.cfg.RedisAddr})

	jobs, err := s.jobRepo.ActiveScheduledJobs()
	if err != nil {
		return fmt.Errorf("load active jobs: %w", err)
	}
	for i := range jobs {
		// one_time jobs are not registered with cron; they are handled via manual triggers
		if jobs[i].ScheduleType == "one_time" {
			continue
		}
		if err := s.RegisterJob(&jobs[i]); err != nil {
			fmt.Printf("WARN: scheduler register job %s: %v\n", jobs[i].ID, err)
		}
	}

	s.cron.Start()
	return nil
}

// Stop gracefully shuts down the cron engine and closes the Asynq client.
func (s *Scheduler) Stop() {
	ctx := s.cron.Stop()
	<-ctx.Done()
	if s.asynqClient != nil {
		s.asynqClient.Close()
	}
}

// RegisterJob adds a cron entry for the given job and calculates its next_run_at.
// Only jobs with status "active" and type interval/cron are registered.
// The cron callback enqueues a sync execution task.
func (s *Scheduler) RegisterJob(job *model.SyncJob) error {
	if job.Status != "active" {
		return nil
	}

	jobID := job.ID
	cronExpr, err := buildCronExpression(job)
	if err != nil {
		return fmt.Errorf("build cron expression: %w", err)
	}

	entryID, err := s.cron.AddFunc(cronExpr, func() {
		s.handleCronFire(jobID)
	})
	if err != nil {
		return fmt.Errorf("add cron entry: %w", err)
	}

	s.mu.Lock()
	s.entries[jobID] = entryID
	s.mu.Unlock()

	// Calculate and persist the initial next_run_at
	next, calcErr := s.CalculateNextRun(job.ScheduleType, job.ScheduleConfig, job.Timezone)
	if calcErr == nil && next != nil {
		job.NextRunAt = next
		_ = s.jobRepo.UpdateNextRunAt(jobID, next)
	}

	return nil
}

// UnregisterJob removes a job's cron entry (if any).
func (s *Scheduler) UnregisterJob(jobID uuid.UUID) {
	s.mu.Lock()
	entryID, ok := s.entries[jobID]
	if ok {
		s.cron.Remove(entryID)
		delete(s.entries, jobID)
	}
	s.mu.Unlock()
}

// IsRegistered checks whether a job currently has a live cron entry.
func (s *Scheduler) IsRegistered(jobID uuid.UUID) bool {
	s.mu.Lock()
	_, ok := s.entries[jobID]
	s.mu.Unlock()
	return ok
}

// handleCronFire is called by the cron engine when a job schedule triggers.
// It re-fetches the job (to confirm it is still active), updates next_run_at,
// and enqueues a sync execution task.
func (s *Scheduler) handleCronFire(jobID uuid.UUID) {
	job, err := s.jobRepo.FindByID(jobID)
	if err != nil || job.Status != "active" {
		return
	}

	next, calcErr := s.CalculateNextRun(job.ScheduleType, job.ScheduleConfig, job.Timezone)
	if calcErr == nil {
		_ = s.jobRepo.UpdateNextRunAt(jobID, next)
	}

	s.EnqueueJob(jobID, "scheduler")
}

// buildCronExpression converts a job's schedule config into a cron-compatible expression.
// - interval: "@every 30m"
// - cron:      raw expression, with CRON_TZ prefix if timezone is non-UTC
func buildCronExpression(job *model.SyncJob) (string, error) {
	switch job.ScheduleType {
	case "interval":
		var cfg ScheduleInterval
		if err := json.Unmarshal([]byte(job.ScheduleConfig), &cfg); err != nil {
			return "", err
		}
		return intervalToEvery(cfg.Value, cfg.Unit), nil
	case "cron":
		var cfg ScheduleCron
		if err := json.Unmarshal([]byte(job.ScheduleConfig), &cfg); err != nil {
			return "", err
		}
		expr := cfg.Expression
		if job.Timezone != "" && job.Timezone != "UTC" {
			expr = "CRON_TZ=" + job.Timezone + " " + expr
		}
		return expr, nil
	default:
		return "", fmt.Errorf("unsupported schedule type for cron: %s", job.ScheduleType)
	}
}

// CalculateNextRun computes the next scheduled run time.
// Returns nil if no future run exists (e.g. one_time already passed).
func (s *Scheduler) CalculateNextRun(scheduleType, scheduleConfig, tz string) (*time.Time, error) {
	loc, err := time.LoadLocation(tz)
	if err != nil {
		loc = time.UTC
	}

	switch scheduleType {
	case "interval":
		var cfg ScheduleInterval
		if err := json.Unmarshal([]byte(scheduleConfig), &cfg); err != nil {
			return nil, err
		}
		next := time.Now().Add(intervalToDuration(cfg.Value, cfg.Unit))
		next = next.UTC()
		return &next, nil

	case "cron":
		var cfg ScheduleCron
		if err := json.Unmarshal([]byte(scheduleConfig), &cfg); err != nil {
			return nil, err
		}
		expr := cfg.Expression
		if tz != "" && tz != "UTC" {
			expr = "CRON_TZ=" + tz + " " + expr
		}
		parser := cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow)
		sched, err := parser.Parse(expr)
		if err != nil {
			return nil, err
		}
		next := sched.Next(time.Now().In(loc)).UTC()
		return &next, nil

	case "one_time":
		var cfg ScheduleOneTime
		if err := json.Unmarshal([]byte(scheduleConfig), &cfg); err != nil {
			return nil, err
		}
		t, err := time.Parse(time.RFC3339, cfg.RunAt)
		if err != nil {
			return nil, err
		}
		if t.Before(time.Now()) || t.Equal(time.Now()) {
			return nil, nil // already passed or right now
		}
		return &t, nil
	}
	return nil, fmt.Errorf("unknown schedule type: %s", scheduleType)
}

// GetNextNRuns returns the next N scheduled run times for preview purposes.
func (s *Scheduler) GetNextNRuns(scheduleType, scheduleConfig, tz string, n int) ([]time.Time, error) {
	loc, err := time.LoadLocation(tz)
	if err != nil {
		loc = time.UTC
	}

	switch scheduleType {
	case "interval":
		var cfg ScheduleInterval
		if err := json.Unmarshal([]byte(scheduleConfig), &cfg); err != nil {
			return nil, err
		}
		d := intervalToDuration(cfg.Value, cfg.Unit)
		now := time.Now()
		runs := make([]time.Time, 0, n)
		for i := 0; i < n; i++ {
			runs = append(runs, now.Add(d*time.Duration(i+1)).UTC())
		}
		return runs, nil

	case "cron":
		var cfg ScheduleCron
		if err := json.Unmarshal([]byte(scheduleConfig), &cfg); err != nil {
			return nil, err
		}
		expr := cfg.Expression
		if tz != "" && tz != "UTC" {
			expr = "CRON_TZ=" + tz + " " + expr
		}
		parser := cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow)
		sched, err := parser.Parse(expr)
		if err != nil {
			return nil, err
		}
		runs := make([]time.Time, 0, n)
		current := time.Now().In(loc)
		for i := 0; i < n; i++ {
			current = sched.Next(current)
			runs = append(runs, current.UTC())
		}
		return runs, nil

	case "one_time":
		var cfg ScheduleOneTime
		if err := json.Unmarshal([]byte(scheduleConfig), &cfg); err != nil {
			return nil, err
		}
		t, err := time.Parse(time.RFC3339, cfg.RunAt)
		if err != nil {
			return nil, err
		}
		if t.Before(time.Now()) || t.Equal(time.Now()) {
			return []time.Time{}, nil
		}
		return []time.Time{t}, nil
	}
	return nil, fmt.Errorf("unknown schedule type: %s", scheduleType)
}

// EnqueueJob sends a sync execution task to the Asynq queue.
func (s *Scheduler) EnqueueJob(jobID uuid.UUID, triggeredBy string) {
	task := NewSyncExecutionTask(jobID, triggeredBy)
	if _, err := s.asynqClient.Enqueue(task); err != nil {
		fmt.Printf("ERROR: enqueue job %s: %v\n", jobID, err)
	}
}

// --- helpers ---

func intervalToDuration(value int, unit string) time.Duration {
	switch unit {
	case "minutes":
		return time.Duration(value) * time.Minute
	case "hours":
		return time.Duration(value) * time.Hour
	case "days":
		return time.Duration(value) * 24 * time.Hour
	default:
		return time.Duration(value) * time.Minute
	}
}

func intervalToEvery(value int, unit string) string {
	switch unit {
	case "minutes":
		return fmt.Sprintf("@every %dm", value)
	case "hours":
		return fmt.Sprintf("@every %dh", value)
	case "days":
		return fmt.Sprintf("@every %dh", value*24)
	default:
		return fmt.Sprintf("@every %dm", value)
	}
}

