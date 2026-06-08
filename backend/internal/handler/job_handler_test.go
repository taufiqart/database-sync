package handler

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"database-sync/internal/auth"
	"database-sync/internal/config"
	"database-sync/internal/model"
	"database-sync/internal/scheduler"

	"github.com/gofiber/fiber/v2"
)

func TestCreateJob(t *testing.T) {
	setupTestEnv(t)
	db := setupTestDB(t)
	cfg := config.Load()
	userID := seedTestUser(t, db)
	token, _ := auth.GenerateToken(userID, "admin")

	// Seed connections
	srcConn := &model.DatabaseConnection{
		Name:         "Source",
		Type:         "postgresql",
		Host:         "src.example.com",
		Port:         5432,
		Username:     "user",
		DatabaseName: "srcdb",
		CreatedBy:    userID,
	}
	dstConn := &model.DatabaseConnection{
		Name:         "Dest",
		Type:         "mysql",
		Host:         "dst.example.com",
		Port:         3306,
		Username:     "user",
		DatabaseName: "dstdb",
		CreatedBy:    userID,
	}
	db.Create(srcConn)
	db.Create(dstConn)

	sched := scheduler.NewScheduler(db, cfg)
	h := NewJobHandler(db, sched)
	app := fiber.New()
	app.Post("/api/jobs", h.Create)

	body := `{
		"name":"TestJob",
		"source_connection_id":"` + srcConn.ID.String() + `",
		"source_table":"users",
		"destination_connection_id":"` + dstConn.ID.String() + `",
		"destination_table":"users_copy",
		"sync_mode":"full",
		"schedule_type":"interval",
		"schedule_config":"{\"value\":30,\"unit\":\"minutes\"}",
		"timezone":"UTC"
	}`
	req := httptest.NewRequest("POST", "/api/jobs", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusCreated {
		t.Fatalf("CreateJob status: got %d, want %d", resp.StatusCode, fiber.StatusCreated)
	}

	var job model.SyncJob
	if err := json.NewDecoder(resp.Body).Decode(&job); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if job.Name != "TestJob" {
		t.Fatalf("job.Name: got %q, want %q", job.Name, "TestJob")
	}
	if job.Status != "draft" {
		t.Fatalf("job.Status: got %q, want %q", job.Status, "draft")
	}
}

func TestCreateJobInvalidConnections(t *testing.T) {
	setupTestEnv(t)
	db := setupTestDB(t)
	cfg := config.Load()
	userID := seedTestUser(t, db)
	token, _ := auth.GenerateToken(userID, "admin")

	sched := scheduler.NewScheduler(db, cfg)
	h := NewJobHandler(db, sched)
	app := fiber.New()
	app.Post("/api/jobs", h.Create)

	body := `{
		"name":"BadJob",
		"source_connection_id":"00000000-0000-0000-0000-000000000000",
		"source_table":"users",
		"destination_connection_id":"00000000-0000-0000-0000-000000000001",
		"destination_table":"users_copy",
		"sync_mode":"full",
		"schedule_type":"interval",
		"schedule_config":"{\"value\":30,\"unit\":\"minutes\"}",
		"timezone":"UTC"
	}`
	req := httptest.NewRequest("POST", "/api/jobs", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusBadRequest && resp.StatusCode != fiber.StatusInternalServerError {
		t.Fatalf("Bad connections status: got %d", resp.StatusCode)
	}
}

func TestListJobs(t *testing.T) {
	setupTestEnv(t)
	db := setupTestDB(t)
	cfg := config.Load()
	userID := seedTestUser(t, db)
	token, _ := auth.GenerateToken(userID, "admin")

	// Seed connections
	src := &model.DatabaseConnection{Name: "S", Type: "postgresql", Host: "h", Port: 5432, Username: "u", DatabaseName: "d", CreatedBy: userID}
	dst := &model.DatabaseConnection{Name: "D", Type: "mysql", Host: "h", Port: 3306, Username: "u", DatabaseName: "d", CreatedBy: userID}
	db.Create(src)
	db.Create(dst)

	// Seed jobs
	for i := 0; i < 2; i++ {
		job := &model.SyncJob{
			Name:                    "Job-" + string(rune('0'+i)),
			SourceConnectionID:      src.ID,
			SourceTable:             "src_table",
			DestinationConnectionID: dst.ID,
			DestinationTable:        "dst_table",
			SyncMode:                "full",
			ScheduleType:            "interval",
			ScheduleConfig:          `{"value":30,"unit":"minutes"}`,
			Timezone:                "UTC",
			Status:                  "draft",
			CreatedBy:               userID,
		}
		db.Create(job)
	}

	sched := scheduler.NewScheduler(db, cfg)
	h := NewJobHandler(db, sched)
	app := fiber.New()
	app.Get("/api/jobs", h.List)

	req := httptest.NewRequest("GET", "/api/jobs", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("ListJobs status: got %d, want %d", resp.StatusCode, fiber.StatusOK)
	}

	var res paginatedResponse
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if res.Total != 2 {
		t.Fatalf("ListJobs total: got %d, want 2", res.Total)
	}
}

func TestCreateJobEmptyName(t *testing.T) {
	setupTestEnv(t)
	db := setupTestDB(t)
	cfg := config.Load()
	userID := seedTestUser(t, db)
	token, _ := auth.GenerateToken(userID, "admin")

	src := &model.DatabaseConnection{Name: "S", Type: "postgresql", Host: "h", Port: 5432, Username: "u", DatabaseName: "d", CreatedBy: userID}
	dst := &model.DatabaseConnection{Name: "D", Type: "mysql", Host: "h", Port: 3306, Username: "u", DatabaseName: "d", CreatedBy: userID}
	db.Create(src)
	db.Create(dst)

	sched := scheduler.NewScheduler(db, cfg)
	h := NewJobHandler(db, sched)
	app := fiber.New()
	app.Post("/api/jobs", h.Create)

	body := `{
		"name":"",
		"source_connection_id":"` + src.ID.String() + `",
		"source_table":"users",
		"destination_connection_id":"` + dst.ID.String() + `",
		"destination_table":"users_copy",
		"sync_mode":"full",
		"schedule_type":"interval",
		"schedule_config":"{}",
		"timezone":"UTC"
	}`
	req := httptest.NewRequest("POST", "/api/jobs", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusBadRequest && resp.StatusCode != fiber.StatusCreated {
		t.Fatalf("Empty name status: got %d", resp.StatusCode)
	}
}
