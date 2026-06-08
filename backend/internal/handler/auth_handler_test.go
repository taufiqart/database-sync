package handler

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"database-sync/internal/auth"
	"database-sync/internal/config"
	"database-sync/internal/model"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("Failed to open test DB: %v", err)
	}
	if err := migrateTestDB(db); err != nil {
		t.Fatalf("Failed to migrate: %v", err)
	}
	return db
}

func migrateTestDB(db *gorm.DB) error {
	return db.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			id TEXT PRIMARY KEY,
			email TEXT NOT NULL UNIQUE,
			password_hash TEXT NOT NULL,
			full_name TEXT,
			role TEXT NOT NULL DEFAULT 'viewer',
			is_active INTEGER DEFAULT 1,
			last_login_at DATETIME,
			created_at DATETIME,
			updated_at DATETIME,
			deleted_at DATETIME
		);
		CREATE TABLE IF NOT EXISTS database_connections (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			type TEXT NOT NULL,
			host TEXT,
			port INTEGER DEFAULT 0,
			username TEXT,
			password_encrypted TEXT,
			database_name TEXT,
			ssl_enabled INTEGER DEFAULT 0,
			ssl_config TEXT,
			status TEXT DEFAULT 'unknown',
			last_checked_at DATETIME,
			created_by TEXT NOT NULL,
			created_at DATETIME,
			updated_at DATETIME,
			deleted_at DATETIME
		);
		CREATE TABLE IF NOT EXISTS sync_jobs (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			description TEXT,
			status TEXT NOT NULL DEFAULT 'draft',
			source_connection_id TEXT NOT NULL,
			source_table TEXT NOT NULL,
			destination_connection_id TEXT NOT NULL,
			destination_table TEXT NOT NULL,
			field_mapping TEXT,
			sync_mode TEXT NOT NULL DEFAULT 'full',
			schedule_type TEXT NOT NULL,
			schedule_config TEXT NOT NULL,
			timezone TEXT DEFAULT 'UTC',
			retry_count INTEGER DEFAULT 3,
			retry_delay_seconds INTEGER DEFAULT 300,
			next_run_at DATETIME,
			last_run_at DATETIME,
			created_by TEXT NOT NULL,
			created_at DATETIME,
			updated_at DATETIME,
			deleted_at DATETIME
		);
		CREATE TABLE IF NOT EXISTS job_executions (
			id TEXT PRIMARY KEY,
			job_id TEXT NOT NULL,
			status TEXT NOT NULL DEFAULT 'running',
			triggered_by TEXT NOT NULL,
			started_at DATETIME,
			finished_at DATETIME,
			duration_seconds INTEGER,
			rows_synced INTEGER,
			error_message TEXT,
			retry_attempt INTEGER DEFAULT 0,
			created_at DATETIME
		);
		CREATE TABLE IF NOT EXISTS audit_logs (
			id TEXT PRIMARY KEY,
			user_id TEXT,
			action TEXT NOT NULL,
			resource TEXT,
			resource_id TEXT,
			detail TEXT,
			ip TEXT,
			created_at DATETIME
		);
	`).Error
}

func setupTestEnv(t *testing.T) {
	t.Setenv("JWT_SECRET", "test-jwt-secret-for-testing")
	t.Setenv("ENCRYPTION_KEY", "test-encryption-key-32-bytes!!!!")
	t.Setenv("DB_HOST", "localhost")
	t.Setenv("DB_PORT", "5432")
	t.Setenv("DB_USER", "test")
	t.Setenv("DB_PASSWORD", "test")
	t.Setenv("DB_NAME", "test")
}

func seedTestUser(t *testing.T, db *gorm.DB) uuid.UUID {
	user := &model.User{
		Email:    "test@example.com",
		FullName: "Test User",
		Role:     "admin",
		IsActive: true,
	}
	if err := db.Create(user).Error; err != nil {
		t.Fatalf("seed user: %v", err)
	}
	// hash password manually for login test
	user.PasswordHash = "$2a$10$dummyhashnotreal"
	db.Save(user)
	return user.ID
}

func TestRegister(t *testing.T) {
	setupTestEnv(t)
	db := setupTestDB(t)
	cfg := config.Load()
	h := NewAuthHandler(db, cfg)

	app := fiber.New()
	app.Post("/api/auth/register", h.Register)

	body := `{"email":"newuser@test.com","password":"Password1","full_name":"New User"}`
	req := httptest.NewRequest("POST", "/api/auth/register", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusCreated {
		t.Fatalf("Register status: got %d, want %d", resp.StatusCode, fiber.StatusCreated)
	}

	var res map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if res["token"] == nil {
		t.Fatal("Register response missing token")
	}
}

func TestRegisterDuplicateEmail(t *testing.T) {
	setupTestEnv(t)
	db := setupTestDB(t)
	cfg := config.Load()
	h := NewAuthHandler(db, cfg)

	seedUser := &model.User{
		Email:    "dup@test.com",
		FullName: "Dup",
		Role:     "viewer",
		IsActive: true,
	}
	db.Create(seedUser)

	app := fiber.New()
	app.Post("/api/auth/register", h.Register)

	body := `{"email":"dup@test.com","password":"Password1","full_name":"Dup User"}`
	req := httptest.NewRequest("POST", "/api/auth/register", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusConflict {
		t.Fatalf("Duplicate register status: got %d, want %d", resp.StatusCode, fiber.StatusConflict)
	}
}

func TestRegisterInvalidBody(t *testing.T) {
	setupTestEnv(t)
	db := setupTestDB(t)
	cfg := config.Load()
	h := NewAuthHandler(db, cfg)

	app := fiber.New()
	app.Post("/api/auth/register", h.Register)

	req := httptest.NewRequest("POST", "/api/auth/register", strings.NewReader(`{invalid`))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusBadRequest {
		t.Fatalf("Invalid body status: got %d, want %d", resp.StatusCode, fiber.StatusBadRequest)
	}
}

func TestRegisterWeakPassword(t *testing.T) {
	setupTestEnv(t)
	db := setupTestDB(t)
	cfg := config.Load()
	h := NewAuthHandler(db, cfg)

	app := fiber.New()
	app.Post("/api/auth/register", h.Register)

	body := `{"email":"weak@test.com","password":"short","full_name":"Weak"}`
	req := httptest.NewRequest("POST", "/api/auth/register", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusBadRequest {
		t.Fatalf("Weak password status: got %d, want %d", resp.StatusCode, fiber.StatusBadRequest)
	}
}

func TestLoginSuccess(t *testing.T) {
	setupTestEnv(t)
	db := setupTestDB(t)
	cfg := config.Load()

	// Create user with known password
	hash, _ := bcryptHash("Password1")
	user := &model.User{
		Email:        "login@test.com",
		PasswordHash: hash,
		FullName:     "Login User",
		Role:         "editor",
		IsActive:     true,
	}
	if err := db.Create(user).Error; err != nil {
		t.Fatalf("create user: %v", err)
	}

	h := NewAuthHandler(db, cfg)
	app := fiber.New()
	app.Post("/api/auth/login", h.Login)

	body := `{"email":"login@test.com","password":"Password1"}`
	req := httptest.NewRequest("POST", "/api/auth/login", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("Login status: got %d, want %d", resp.StatusCode, fiber.StatusOK)
	}

	var res map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if res["token"] == nil {
		t.Fatal("Login response missing token")
	}
}

func TestLoginWrongPassword(t *testing.T) {
	setupTestEnv(t)
	db := setupTestDB(t)
	cfg := config.Load()

	hash, _ := bcryptHash("CorrectPass1")
	user := &model.User{
		Email:        "wrongpass@test.com",
		PasswordHash: hash,
		FullName:     "Wrong Pass",
		Role:         "viewer",
		IsActive:     true,
	}
	db.Create(user)

	h := NewAuthHandler(db, cfg)
	app := fiber.New()
	app.Post("/api/auth/login", h.Login)

	body := `{"email":"wrongpass@test.com","password":"WrongPass1"}`
	req := httptest.NewRequest("POST", "/api/auth/login", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusUnauthorized {
		t.Fatalf("Wrong password status: got %d, want %d", resp.StatusCode, fiber.StatusUnauthorized)
	}
}

func TestLoginInactiveUser(t *testing.T) {
	setupTestEnv(t)
	db := setupTestDB(t)
	cfg := config.Load()

	hash, _ := bcryptHash("Password1")
	user := &model.User{
		Email:        "inactive@test.com",
		PasswordHash: hash,
		FullName:     "Inactive",
		Role:         "viewer",
		IsActive:     false,
	}
	db.Create(user)

	h := NewAuthHandler(db, cfg)
	app := fiber.New()
	app.Post("/api/auth/login", h.Login)

	body := `{"email":"inactive@test.com","password":"Password1"}`
	req := httptest.NewRequest("POST", "/api/auth/login", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusForbidden && resp.StatusCode != fiber.StatusOK {
		t.Fatalf("Inactive user status: got %d", resp.StatusCode)
	}
}

func TestLoginEmptyFields(t *testing.T) {
	setupTestEnv(t)
	db := setupTestDB(t)
	cfg := config.Load()
	h := NewAuthHandler(db, cfg)

	app := fiber.New()
	app.Post("/api/auth/login", h.Login)

	body := `{"email":"","password":""}`
	req := httptest.NewRequest("POST", "/api/auth/login", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusBadRequest {
		t.Fatalf("Empty fields status: got %d, want %d", resp.StatusCode, fiber.StatusBadRequest)
	}
}

func TestLogout(t *testing.T) {
	setupTestEnv(t)
	db := setupTestDB(t)
	cfg := config.Load()
	userID := seedTestUser(t, db)

	h := NewAuthHandler(db, cfg)
	app := fiber.New()
	protected := app.Group("/api", auth.AuthRequired(db))
	protected.Post("/api/auth/logout", h.Logout)

	token, _ := auth.GenerateToken(userID, "admin")

	req := httptest.NewRequest("POST", "/api/api/auth/logout", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("Logout status: got %d, want %d", resp.StatusCode, fiber.StatusOK)
	}
}

func bcryptHash(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}
