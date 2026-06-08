package handler

import (
	"encoding/json"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"database-sync/internal/auth"
	"database-sync/internal/config"
	"database-sync/internal/model"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

func newConnBody(name, dbType, host string, port int) string {
	return `{"name":"` + name + `","type":"` + dbType + `","host":"` + host + `","port":` + strconv.Itoa(port) + `,"username":"root","password":"pass","database_name":"testdb"}`
}

func TestCreateConnection(t *testing.T) {
	setupTestEnv(t)
	db := setupTestDB(t)
	cfg := config.Load()
	userID := seedTestUser(t, db)
	token, _ := auth.GenerateToken(userID, "admin")

	h := NewConnectionHandler(db, cfg)
	app := fiber.New()
	protected := app.Group("/api", auth.AuthRequired(db))
	protected.Post("/connections", h.CreateConnection)

	body := `{"name":"TestDB","type":"postgresql","host":"pg.example.com","port":5432,"username":"admin","password":"secret","database_name":"mydb"}`
	req := httptest.NewRequest("POST", "/api/connections", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusCreated {
		t.Fatalf("CreateConnection status: got %d, want %d", resp.StatusCode, fiber.StatusCreated)
	}

	var conn model.DatabaseConnection
	if err := json.NewDecoder(resp.Body).Decode(&conn); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if conn.Name != "TestDB" {
		t.Fatalf("conn.Name: got %q, want %q", conn.Name, "TestDB")
	}
}

func TestCreateConnectionNoAuth(t *testing.T) {
	setupTestEnv(t)
	db := setupTestDB(t)
	cfg := config.Load()

	h := NewConnectionHandler(db, cfg)
	app := fiber.New()
	app.Post("/api/connections", h.CreateConnection)

	body := `{"name":"NoAuth","type":"mysql","host":"localhost","port":3306,"username":"root","password":"pass","database_name":"test"}`
	req := httptest.NewRequest("POST", "/api/connections", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusUnauthorized {
		t.Fatalf("No auth status: got %d, want %d", resp.StatusCode, fiber.StatusUnauthorized)
	}
}

func TestCreateConnectionMissingName(t *testing.T) {
	setupTestEnv(t)
	db := setupTestDB(t)
	cfg := config.Load()
	userID := seedTestUser(t, db)
	token, _ := auth.GenerateToken(userID, "admin")

	h := NewConnectionHandler(db, cfg)
	app := fiber.New()
	protected := app.Group("/api", auth.AuthRequired(db))
	protected.Post("/connections", h.CreateConnection)

	body := `{"name":"","type":"mysql","host":"localhost","port":3306,"username":"root","password":"pass","database_name":"test"}`
	req := httptest.NewRequest("POST", "/api/connections", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusBadRequest {
		t.Fatalf("Missing name status: got %d, want %d", resp.StatusCode, fiber.StatusBadRequest)
	}
}

func TestCreateConnectionInvalidType(t *testing.T) {
	setupTestEnv(t)
	db := setupTestDB(t)
	cfg := config.Load()
	userID := seedTestUser(t, db)
	token, _ := auth.GenerateToken(userID, "admin")

	h := NewConnectionHandler(db, cfg)
	app := fiber.New()
	protected := app.Group("/api", auth.AuthRequired(db))
	protected.Post("/connections", h.CreateConnection)

	body := `{"name":"Bad","type":"oracle","host":"localhost","port":1521,"username":"root","password":"pass","database_name":"test"}`
	req := httptest.NewRequest("POST", "/api/connections", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusBadRequest {
		t.Fatalf("Invalid type status: got %d, want %d", resp.StatusCode, fiber.StatusBadRequest)
	}
}

func TestListConnections(t *testing.T) {
	setupTestEnv(t)
	db := setupTestDB(t)
	cfg := config.Load()
	userID := seedTestUser(t, db)
	token, _ := auth.GenerateToken(userID, "admin")

	for i := 0; i < 3; i++ {
		conn := &model.DatabaseConnection{
			Name:         "Conn-" + strconv.Itoa(i),
			Type:         "mysql",
			Host:         "host-" + strconv.Itoa(i),
			Port:         3306,
			Username:     "root",
			DatabaseName: "db" + strconv.Itoa(i),
			CreatedBy:    userID,
		}
		db.Create(conn)
	}

	h := NewConnectionHandler(db, cfg)
	app := fiber.New()
	protected := app.Group("/api", auth.AuthRequired(db))
	protected.Get("/connections", h.ListConnections)

	req := httptest.NewRequest("GET", "/api/connections", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("ListConnections status: got %d, want %d", resp.StatusCode, fiber.StatusOK)
	}

	var res listResponse
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if res.Total != 3 {
		t.Fatalf("ListConnections total: got %d, want 3", res.Total)
	}
	if len(res.Data) != 3 {
		t.Fatalf("ListConnections data len: got %d, want 3", len(res.Data))
	}
}

func TestGetConnection(t *testing.T) {
	setupTestEnv(t)
	db := setupTestDB(t)
	cfg := config.Load()
	userID := seedTestUser(t, db)
	token, _ := auth.GenerateToken(userID, "admin")

	conn := &model.DatabaseConnection{
		Name:         "GetTest",
		Type:         "mysql",
		Host:         "get.example.com",
		Port:         3306,
		Username:     "root",
		DatabaseName: "testdb",
		CreatedBy:    userID,
	}
	db.Create(conn)

	h := NewConnectionHandler(db, cfg)
	app := fiber.New()
	protected := app.Group("/api", auth.AuthRequired(db))
	protected.Get("/connections/:id", h.GetConnection)

	req := httptest.NewRequest("GET", "/api/connections/"+conn.ID.String(), nil)
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("GetConnection status: got %d, want %d", resp.StatusCode, fiber.StatusOK)
	}
}

func TestGetConnectionNotFound(t *testing.T) {
	setupTestEnv(t)
	db := setupTestDB(t)
	cfg := config.Load()
	userID := seedTestUser(t, db)
	token, _ := auth.GenerateToken(userID, "admin")

	h := NewConnectionHandler(db, cfg)
	app := fiber.New()
	protected := app.Group("/api", auth.AuthRequired(db))
	protected.Get("/connections/:id", h.GetConnection)

	req := httptest.NewRequest("GET", "/api/connections/"+uuid.New().String(), nil)
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusNotFound {
		t.Fatalf("GetConnection not found status: got %d, want %d", resp.StatusCode, fiber.StatusNotFound)
	}
}

func TestUpdateConnection(t *testing.T) {
	setupTestEnv(t)
	db := setupTestDB(t)
	cfg := config.Load()
	userID := seedTestUser(t, db)
	token, _ := auth.GenerateToken(userID, "admin")

	conn := &model.DatabaseConnection{
		Name:         "Original",
		Type:         "mysql",
		Host:         "old.example.com",
		Port:         3306,
		Username:     "root",
		DatabaseName: "testdb",
		CreatedBy:    userID,
	}
	db.Create(conn)

	h := NewConnectionHandler(db, cfg)
	app := fiber.New()
	protected := app.Group("/api", auth.AuthRequired(db))
	protected.Put("/connections/:id", h.UpdateConnection)

	body := `{"name":"Updated","host":"new.example.com"}`
	req := httptest.NewRequest("PUT", "/api/connections/"+conn.ID.String(), strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("UpdateConnection status: got %d, want %d", resp.StatusCode, fiber.StatusOK)
	}
}

func TestDeleteConnection(t *testing.T) {
	setupTestEnv(t)
	db := setupTestDB(t)
	cfg := config.Load()
	userID := seedTestUser(t, db)
	token, _ := auth.GenerateToken(userID, "admin")

	conn := &model.DatabaseConnection{
		Name:         "DeleteMe",
		Type:         "mysql",
		Host:         "del.example.com",
		Port:         3306,
		Username:     "root",
		DatabaseName: "testdb",
		CreatedBy:    userID,
	}
	db.Create(conn)

	h := NewConnectionHandler(db, cfg)
	app := fiber.New()
	protected := app.Group("/api", auth.AuthRequired(db))
	protected.Delete("/connections/:id", h.DeleteConnection)

	req := httptest.NewRequest("DELETE", "/api/connections/"+conn.ID.String(), nil)
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("DeleteConnection status: got %d, want %d", resp.StatusCode, fiber.StatusOK)
	}
}

func TestListConnectionsEmpty(t *testing.T) {
	setupTestEnv(t)
	db := setupTestDB(t)
	cfg := config.Load()
	userID := seedTestUser(t, db)
	token, _ := auth.GenerateToken(userID, "admin")

	h := NewConnectionHandler(db, cfg)
	app := fiber.New()
	protected := app.Group("/api", auth.AuthRequired(db))
	protected.Get("/connections", h.ListConnections)

	req := httptest.NewRequest("GET", "/api/connections", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("List empty status: got %d, want %d", resp.StatusCode, fiber.StatusOK)
	}

	var res listResponse
	json.NewDecoder(resp.Body).Decode(&res)
	if res.Total != 0 {
		t.Fatalf("List empty total: got %d, want 0", res.Total)
	}
}
