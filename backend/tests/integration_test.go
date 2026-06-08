//go:build integration

package tests

import (
	"os"
	"testing"

	"database-sync/internal/config"
	"database-sync/internal/model"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func connectDB(t *testing.T) *gorm.DB {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("gorm.Open: %v", err)
	}
	return db
}

func TestAutoMigration(t *testing.T) {
	db := connectDB(t)

	if err := model.AutoMigrate(db); err != nil {
		t.Fatalf("AutoMigrate failed: %v", err)
	}

	if !db.Migrator().HasTable(&model.User{}) {
		t.Fatal("users table not created")
	}
	if !db.Migrator().HasTable(&model.DatabaseConnection{}) {
		t.Fatal("database_connections table not created")
	}
	if !db.Migrator().HasTable(&model.SyncJob{}) {
		t.Fatal("sync_jobs table not created")
	}
	if !db.Migrator().HasTable(&model.JobExecution{}) {
		t.Fatal("job_executions table not created")
	}
	if !db.Migrator().HasTable(&model.AuditLog{}) {
		t.Fatal("audit_logs table not created")
	}
}

func TestUserCRUD(t *testing.T) {
	db := connectDB(t)
	model.AutoMigrate(db)

	user := &model.User{
		Email:    "inttest@example.com",
		FullName: "Integration Test",
		Role:     "admin",
		IsActive: true,
	}
	if err := db.Create(user).Error; err != nil {
		t.Fatalf("create user: %v", err)
	}
	if user.ID == [16]byte{} {
		t.Fatal("user ID not set after create")
	}

	var fetched model.User
	if err := db.First(&fetched, "id = ?", user.ID).Error; err != nil {
		t.Fatalf("fetch user: %v", err)
	}
	if fetched.Email != "inttest@example.com" {
		t.Fatalf("fetched email: got %q, want %q", fetched.Email, "inttest@example.com")
	}
}

func TestConnectionJobFlow(t *testing.T) {
	db := connectDB(t)
	model.AutoMigrate(db)

	user := &model.User{Email: "flow@test.com", FullName: "Flow", Role: "admin", IsActive: true}
	db.Create(user)

	src := &model.DatabaseConnection{
		Name: "SQLite Source", Type: "sqlite", DatabaseName: ":memory:", CreatedBy: user.ID,
	}
	db.Create(src)

	dst := &model.DatabaseConnection{
		Name: "SQLite Dest", Type: "sqlite", DatabaseName: ":memory:", CreatedBy: user.ID,
	}
	db.Create(dst)

	job := &model.SyncJob{
		Name: "Integration Job", Status: "draft",
		SourceConnectionID:      src.ID,
		SourceTable:             "users",
		DestinationConnectionID: dst.ID,
		DestinationTable:        "users_backup",
		SyncMode:                "full",
		ScheduleType:            "interval",
		ScheduleConfig:          `{"value":60,"unit":"minutes"}`,
		Timezone:                "UTC",
		CreatedBy:               user.ID,
	}
	if err := db.Create(job).Error; err != nil {
		t.Fatalf("create job: %v", err)
	}
	if job.ID == [16]byte{} {
		t.Fatal("job ID not set after create")
	}

	var loaded model.SyncJob
	if err := db.Preload("SourceConnection").Preload("DestinationConnection").First(&loaded, "id = ?", job.ID).Error; err != nil {
		t.Fatalf("load job with relations: %v", err)
	}
	if loaded.SourceConnection == nil {
		t.Fatal("SourceConnection relation not loaded")
	}
	if loaded.DestinationConnection == nil {
		t.Fatal("DestinationConnection relation not loaded")
	}
}

func TestMain(m *testing.M) {
	cfg := config.Load()
	_ = cfg
	os.Exit(m.Run())
}
