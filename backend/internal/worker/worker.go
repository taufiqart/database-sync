package worker

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"strconv"
	"strings"
	"time"

	"database-sync/internal/config"
	dbdriver "database-sync/internal/database"
	"database-sync/internal/model"
	"database-sync/internal/repository"
	"database-sync/internal/scheduler"

	_ "github.com/go-sql-driver/mysql"
	"github.com/google/uuid"
	"github.com/hibiken/asynq"
	_ "github.com/jackc/pgx/v5/stdlib"
	_ "github.com/mattn/go-sqlite3"
	"gorm.io/gorm"
)

// ErrorCode represents a category of sync error for retry decision-making.
type ErrorCode string

const (
	CodeConnErr    ErrorCode = "CONNECTION_ERROR"
	CodeAuthErr    ErrorCode = "AUTH_ERROR"
	CodeTimeoutErr ErrorCode = "TIMEOUT_ERROR"
	CodeQueryErr   ErrorCode = "QUERY_ERROR"
	CodeTypeErr    ErrorCode = "TYPE_ERROR"
	CodeDiskErr    ErrorCode = "DISK_ERROR"
)

// SyncError wraps a sync operation error with a code for classification.
type SyncError struct {
	Code    ErrorCode `json:"code"`
	Message string    `json:"message"`
	Err     error     `json:"-"`
}

func (e *SyncError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("[%s] %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

func (e *SyncError) Unwrap() error { return e.Err }

// IsRetryable returns true if the error code indicates the operation can be retried.
func (e *SyncError) IsRetryable() bool {
	switch e.Code {
	case CodeConnErr, CodeAuthErr, CodeTimeoutErr:
		return true
	default:
		return false
	}
}

// classifyInsertError categorises an error from an INSERT operation.
func classifyInsertError(err error) *SyncError {
	if err == nil {
		return nil
	}
	msg := err.Error()
	lower := strings.ToLower(msg)

	switch {
	case strings.Contains(lower, "timeout") || strings.Contains(lower, "deadline exceeded"):
		return &SyncError{Code: CodeTimeoutErr, Message: "operation timed out", Err: err}
	case strings.Contains(lower, "no space left") || strings.Contains(lower, "storage full"):
		return &SyncError{Code: CodeDiskErr, Message: "disk space exhausted", Err: err}
	case strings.Contains(lower, "syntax error") || strings.Contains(lower, "does not exist"):
		return &SyncError{Code: CodeTypeErr, Message: "schema or type mismatch", Err: err}
	case strings.Contains(lower, "duplicate") || strings.Contains(lower, "unique constraint"):
		return &SyncError{Code: CodeQueryErr, Message: "duplicate entry", Err: err}
	default:
		return &SyncError{Code: CodeQueryErr, Message: "query execution failed", Err: err}
	}
}

// driverName returns the Go database/sql driver name for a given database type.
func driverName(dbType string) string {
	switch dbType {
	case "mysql":
		return "mysql"
	case "postgresql":
		return "pgx"
	case "sqlite":
		return "sqlite3"
	default:
		return ""
	}
}

// quoteIdent returns a quoted identifier for the given database type.
func quoteIdent(dbType, name string) string {
	switch dbType {
	case "postgresql":
		return `"` + name + `"`
	case "mysql", "sqlite":
		return "`" + name + "`"
	default:
		return name
	}
}

// placeholder returns the parameter placeholder for the given database type and index.
func placeholder(dbType string, idx int) string {
	switch dbType {
	case "postgresql":
		return fmt.Sprintf("$%d", idx+1)
	default:
		return "?"
	}
}

// EventBroadcaster defines the interface for broadcasting job execution events.
// The worker runs as a separate process, so the actual implementation must
// communicate across process boundaries (e.g., via Redis pub/sub).
type EventBroadcaster interface {
	BroadcastJobUpdate(jobID, executionID, status string, rowsSynced *int)
}

// Worker handles async sync execution tasks from the Asynq queue.
type Worker struct {
	cfg      *config.Config
	db       *gorm.DB
	jobRepo  *repository.JobRepo
	execRepo *repository.ExecutionRepo
	connRepo *repository.ConnectionRepo
	events   EventBroadcaster
}

// New creates a new Worker instance.
func New(cfg *config.Config, db *gorm.DB) *Worker {
	return &Worker{
		cfg:      cfg,
		db:       db,
		jobRepo:  repository.NewJobRepo(db),
		execRepo: repository.NewExecutionRepo(db),
		connRepo: repository.NewConnectionRepo(db),
	}
}

// SetEventBroadcaster sets the event broadcaster for real-time job updates.
// In production, use a cross-process broadcaster (e.g., Redis pub/sub).
func (w *Worker) SetEventBroadcaster(b EventBroadcaster) {
	w.events = b
}

// Start initialises the worker (placeholder for any pre-run setup).
func (w *Worker) Start() {
	log.Println("[worker] Worker initialised")
}

// logExec writes a log message to the JobExecution record
func (w *Worker) logExec(exec *model.JobExecution, format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	timestamp := time.Now().Format("2006/01/02 15:04:05")
	line := fmt.Sprintf("%s %s\n", timestamp, msg)
	
	if exec.Logs == nil {
		s := line
		exec.Logs = &s
	} else {
		s := *exec.Logs + line
		exec.Logs = &s
	}
	
	if err := w.execRepo.Update(exec); err != nil {
		log.Printf("[worker] Failed to update execution logs: %v", err)
	}
	log.Printf("[worker-exec-%s] %s", exec.ID, msg)
}

// HandleSyncExecution processes a sync execution task from the queue.
func (w *Worker) HandleSyncExecution(ctx context.Context, t *asynq.Task) error {
	var payload scheduler.SyncExecutionPayload
	if err := json.Unmarshal(t.Payload(), &payload); err != nil {
		return fmt.Errorf("unmarshal payload: %w", err)
	}

	jobID, err := uuid.Parse(payload.JobID)
	if err != nil {
		return fmt.Errorf("parse job ID: %w", err)
	}

	job, err := w.jobRepo.FindByID(jobID, "SourceConnection", "DestinationConnection")
	if err != nil {
		return fmt.Errorf("find job: %w", err)
	}

	if job.SourceConnection == nil || job.DestinationConnection == nil {
		return fmt.Errorf("job %s has missing source or destination connection", jobID)
	}

	// Create execution record
	exec := &model.JobExecution{
		ID:            uuid.New(),
		JobID:         jobID,
		Status:        "running",
		TriggeredBy:   payload.TriggeredBy,
		StartedAt:     time.Now(),
		RetryAttempt:  0,
	}
	if err := w.execRepo.Create(exec); err != nil {
		return fmt.Errorf("create execution: %w", err)
	}

	w.broadcastEvent(jobID.String(), exec.ID.String(), "running", nil)

	// Execute Sync
	result := w.executeSync(ctx, job, exec)

	// Update execution with result
	now := time.Now()
	exec.FinishedAt = &now
	durationSec := int(now.Sub(exec.StartedAt).Seconds())
	exec.DurationSeconds = &durationSec

	if result.Success {
		exec.Status = "success"
		exec.RowsSynced = &result.RowsSynced
		w.broadcastEvent(jobID.String(), exec.ID.String(), "success", &result.RowsSynced)

		// Update last run
		_ = w.jobRepo.UpdateLastRunAt(jobID, now)
	} else {
		errMsg := result.Error
		exec.Status = "failed"
		exec.ErrorMessage = &errMsg
		w.broadcastEvent(jobID.String(), exec.ID.String(), "failed", nil)

		if exec.RetryAttempt < job.RetryCount {
			exec.RetryAttempt++
			w.enqueueRetry(jobID, payload.TriggeredBy, job.RetryDelaySeconds)
		}
	}

	if err := w.execRepo.Update(exec); err != nil {
		log.Printf("[worker] Failed to update execution %s: %v", exec.ID, err)
	}

	return nil
}

type syncResult struct {
	Success    bool
	RowsSynced int
	Error      string
}

func (w *Worker) enqueueRetry(jobID uuid.UUID, triggeredBy string, delaySeconds int) {
	log.Printf("[worker] Would retry job %s after %ds (retry mechanism TBD)", jobID, delaySeconds)
}

func (w *Worker) broadcastEvent(jobID, execID, status string, rowsSynced *int) {
	if w.events != nil {
		w.events.BroadcastJobUpdate(jobID, execID, status, rowsSynced)
	}
}

func (w *Worker) executeSync(ctx context.Context, job *model.SyncJob, exec *model.JobExecution) *syncResult {
	w.logExec(exec, "Executing sync job %s (%s)", job.ID, job.Name)
	
	srcConn := job.SourceConnection
	srcPassword, _ := dbdriver.Decrypt(srcConn.PasswordEncrypted, w.cfg.EncryptionKey)
	var srcSSHPassword, srcSSHKey string
	if srcConn.UseSSH {
		srcSSHPassword, _ = dbdriver.Decrypt(srcConn.SSHPasswordEncrypted, w.cfg.EncryptionKey)
		srcSSHKey, _ = dbdriver.Decrypt(srcConn.SSHKeyEncrypted, w.cfg.EncryptionKey)
	}

	srcHost, srcPort := srcConn.Host, srcConn.Port
	if srcConn.UseSSH {
		w.logExec(exec, "Establishing SSH tunnel for source...")
		tunnel, localAddr, err := dbdriver.NewSSHTunnel(srcConn.SSHHost, srcConn.SSHPort, srcConn.SSHUser, srcSSHPassword, srcSSHKey, srcHost, srcPort)
		if err != nil {
			w.logExec(exec, "Error SSH source: %v", err)
			return &syncResult{Error: "ssh tunnel source: " + err.Error()}
		}
		defer tunnel.Close()
		h, pStr, _ := net.SplitHostPort(localAddr)
		p, _ := strconv.Atoi(pStr)
		srcHost, srcPort = h, p
	}

	srcDSNConn := *srcConn
	srcDSNConn.Host = srcHost
	srcDSNConn.Port = srcPort
	srcDriver := dbdriver.GetDriver(srcConn.Type)
	srcDSN := srcDriver.DSN(&srcDSNConn, srcPassword)

	w.logExec(exec, "Connecting to source database: %s", srcConn.Name)
	srcDB, err := sql.Open(driverName(srcConn.Type), srcDSN)
	if err != nil {
		w.logExec(exec, "Error opening source db: %v", err)
		return &syncResult{Error: "source db connect: " + err.Error()}
	}
	defer srcDB.Close()

	dstConn := job.DestinationConnection
	dstPassword, _ := dbdriver.Decrypt(dstConn.PasswordEncrypted, w.cfg.EncryptionKey)
	var dstSSHPassword, dstSSHKey string
	if dstConn.UseSSH {
		dstSSHPassword, _ = dbdriver.Decrypt(dstConn.SSHPasswordEncrypted, w.cfg.EncryptionKey)
		dstSSHKey, _ = dbdriver.Decrypt(dstConn.SSHKeyEncrypted, w.cfg.EncryptionKey)
	}

	dstHost, dstPort := dstConn.Host, dstConn.Port
	if dstConn.UseSSH {
		w.logExec(exec, "Establishing SSH tunnel for destination...")
		tunnel, localAddr, err := dbdriver.NewSSHTunnel(dstConn.SSHHost, dstConn.SSHPort, dstConn.SSHUser, dstSSHPassword, dstSSHKey, dstHost, dstPort)
		if err != nil {
			w.logExec(exec, "Error SSH dest: %v", err)
			return &syncResult{Error: "ssh tunnel dest: " + err.Error()}
		}
		defer tunnel.Close()
		h, pStr, _ := net.SplitHostPort(localAddr)
		p, _ := strconv.Atoi(pStr)
		dstHost, dstPort = h, p
	}

	dstDSNConn := *dstConn
	dstDSNConn.Host = dstHost
	dstDSNConn.Port = dstPort
	dstDriver := dbdriver.GetDriver(dstConn.Type)
	dstDSN := dstDriver.DSN(&dstDSNConn, dstPassword)

	w.logExec(exec, "Connecting to destination database: %s", dstConn.Name)
	dstDB, err := sql.Open(driverName(dstConn.Type), dstDSN)
	if err != nil {
		w.logExec(exec, "Error opening dest db: %v", err)
		return &syncResult{Error: "dest db connect: " + err.Error()}
	}
	defer dstDB.Close()

	var srcTables []string
	if job.SourceTable == "*" {
		w.logExec(exec, "Fetching all tables from source...")
		tables, err := dbdriver.FetchTablesDirect(srcConn, srcPassword, srcSSHPassword, srcSSHKey)
		if err != nil {
			w.logExec(exec, "Error fetching source tables: %v", err)
			return &syncResult{Error: "fetch source tables: " + err.Error()}
		}
		srcTables = tables
	} else {
		srcTables = strings.Split(job.SourceTable, ",")
	}

	destTables := strings.Split(job.DestinationTable, ",")

	totalRows := 0
	for i, srcTbl := range srcTables {
		srcTbl = strings.TrimSpace(srcTbl)
		if srcTbl == "" {
			continue
		}

		dstTbl := srcTbl
		if i < len(destTables) && strings.TrimSpace(destTables[i]) != "" && strings.TrimSpace(destTables[i]) != "*" {
			dstTbl = strings.TrimSpace(destTables[i])
		}

		w.logExec(exec, "Syncing table '%s' to '%s'...", srcTbl, dstTbl)

		rows, err := w.syncSingleTable(ctx, srcDB, dstDB, srcConn.Type, dstConn.Type, srcTbl, dstTbl, job.SyncMode, exec)
		if err != nil {
			w.logExec(exec, "Error syncing table '%s': %v", srcTbl, err)
			return &syncResult{Error: fmt.Sprintf("table %s sync error: %v", srcTbl, err), RowsSynced: totalRows}
		}
		totalRows += rows
		w.logExec(exec, "Synced %d rows for table '%s'.", rows, srcTbl)
	}

	w.logExec(exec, "Sync completed successfully. Total rows synced: %d", totalRows)
	return &syncResult{Success: true, RowsSynced: totalRows}
}

func (w *Worker) syncSingleTable(ctx context.Context, srcDB, dstDB *sql.DB, srcType, dstType, srcTable, dstTable, syncMode string, exec *model.JobExecution) (int, error) {
	query := fmt.Sprintf("SELECT * FROM %s", quoteIdent(srcType, srcTable))
	rows, err := srcDB.QueryContext(ctx, query)
	if err != nil {
		return 0, fmt.Errorf("source query on %s failed: %w", srcTable, err)
	}
	defer rows.Close()

	cols, err := rows.Columns()
	if err != nil {
		return 0, fmt.Errorf("source columns on %s failed: %w", srcTable, err)
	}

	dstConn, err := dstDB.Conn(ctx)
	if err != nil {
		return 0, fmt.Errorf("dest conn failed: %w", err)
	}
	defer dstConn.Close()

	if dstType == "mysql" {
		_, _ = dstConn.ExecContext(ctx, "SET FOREIGN_KEY_CHECKS=0")
		defer dstConn.ExecContext(context.Background(), "SET FOREIGN_KEY_CHECKS=1")
	} else if dstType == "sqlite" {
		_, _ = dstConn.ExecContext(ctx, "PRAGMA foreign_keys = OFF")
		defer dstConn.ExecContext(context.Background(), "PRAGMA foreign_keys = ON")
	}

	colTypes, err := rows.ColumnTypes()
	if err == nil && len(colTypes) > 0 {
		if err := createTableIfNotExists(ctx, dstConn, dstType, dstTable, colTypes); err != nil {
			log.Printf("[worker] auto-create table warning for %s: %v", dstTable, err)
			w.logExec(exec, "auto-create table warning for %s: %v", dstTable, err)
		}
	}

	if syncMode == "full" {
		w.logExec(exec, "Truncating destination table %s...", dstTable)
		_, err := dstConn.ExecContext(ctx, fmt.Sprintf("DELETE FROM %s", quoteIdent(dstType, dstTable)))
		if err != nil {
			w.logExec(exec, "Warning: failed to truncate %s: %v", dstTable, err)
		}
	}

	rowsSynced := 0
	var batch [][]interface{}

	for rows.Next() {
		vals := make([]interface{}, len(cols))
		ptrs := make([]interface{}, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return rowsSynced, fmt.Errorf("scan on %s failed: %w", srcTable, err)
		}

		row := make([]interface{}, len(cols))
		for i, v := range vals {
			if b, ok := v.([]byte); ok {
				row[i] = string(b)
			} else {
				row[i] = v
			}
		}
		batch = append(batch, row)

		if len(batch) >= 100 {
			if err := insertBatch(ctx, dstConn, dstType, dstTable, cols, batch, syncMode); err != nil {
				return rowsSynced, fmt.Errorf("insert batch (100) on %s failed: %w", dstTable, err)
			}
			rowsSynced += len(batch)
			batch = batch[:0]
			w.broadcastEvent(exec.JobID.String(), exec.ID.String(), "running", &rowsSynced)
		}
	}

	if len(batch) > 0 {
		if err := insertBatch(ctx, dstConn, dstType, dstTable, cols, batch, syncMode); err != nil {
			return rowsSynced, fmt.Errorf("insert batch (final) on %s failed: %w", dstTable, err)
		}
		rowsSynced += len(batch)
		w.broadcastEvent(exec.JobID.String(), exec.ID.String(), "running", &rowsSynced)
	}

	if err := rows.Err(); err != nil {
		return rowsSynced, fmt.Errorf("rows iteration on %s failed: %w", srcTable, err)
	}

	return rowsSynced, nil
}

type dbExecutor interface {
	ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error)
}

func insertBatch(ctx context.Context, dest dbExecutor, dbType, table string, columns []string, rows [][]interface{}, syncMode string) error {
	if len(rows) == 0 {
		return nil
	}

	quotedCols := make([]string, len(columns))
	for i, c := range columns {
		quotedCols[i] = quoteIdent(dbType, c)
	}

	var placeholders []string
	var vals []interface{}
	idx := 0

	for _, r := range rows {
		var p []string
		for _, v := range r {
			p = append(p, placeholder(dbType, idx))
			vals = append(vals, v)
			idx++
		}
		placeholders = append(placeholders, fmt.Sprintf("(%s)", strings.Join(p, ",")))
	}

	query := fmt.Sprintf("INSERT INTO %s (%s) VALUES %s",
		quoteIdent(dbType, table),
		strings.Join(quotedCols, ","),
		strings.Join(placeholders, ","))

	if syncMode == "incremental" {
		switch dbType {
		case "mysql":
			query = strings.Replace(query, "INSERT INTO", "INSERT IGNORE INTO", 1)
		case "sqlite":
			query = strings.Replace(query, "INSERT INTO", "INSERT OR IGNORE INTO", 1)
		case "postgresql":
			query += " ON CONFLICT DO NOTHING"
		}
	}

	_, err := dest.ExecContext(ctx, query, vals...)
	return err
}

func createTableIfNotExists(ctx context.Context, dstDB dbExecutor, dstType, dstTable string, colTypes []*sql.ColumnType) error {
	var cols []string
	for _, ct := range colTypes {
		colName := ct.Name()
		dbType := ct.DatabaseTypeName()
		if dbType == "" {
			dbType = "VARCHAR(255)"
		}
		dbType = strings.ToUpper(dbType)

		if strings.HasPrefix(dbType, "UNSIGNED ") {
			dbType = strings.Replace(dbType, "UNSIGNED ", "", 1) + " UNSIGNED"
		}

		length, ok := ct.Length()

		switch dstType {
		case "postgresql":
			if strings.Contains(dbType, "VARCHAR") {
				dbType = "TEXT"
			} else if strings.Contains(dbType, "INT") {
				dbType = "INTEGER"
			} else if strings.Contains(dbType, "DATETIME") {
				dbType = "TIMESTAMP"
			}
		case "mysql":
			if dbType == "TEXT" {
				dbType = "LONGTEXT"
			} else if dbType == "UUID" {
				dbType = "VARCHAR(36)"
			} else if strings.Contains(dbType, "VARCHAR") || strings.Contains(dbType, "CHAR") {
				if ok && length > 0 {
					if length > 16383 {
						dbType = "LONGTEXT"
					} else {
						dbType = fmt.Sprintf("VARCHAR(%d)", length)
					}
				} else {
					dbType = "LONGTEXT"
				}
			}
		case "sqlite":
			if strings.Contains(dbType, "VARCHAR") || strings.Contains(dbType, "CHAR") {
				dbType = "TEXT"
			}
		}

		colDef := fmt.Sprintf("%s %s", quoteIdent(dstType, colName), dbType)
		cols = append(cols, colDef)
	}

	query := fmt.Sprintf("CREATE TABLE IF NOT EXISTS %s (%s)", quoteIdent(dstType, dstTable), strings.Join(cols, ", "))
	_, err := dstDB.ExecContext(ctx, query)
	return err
}
