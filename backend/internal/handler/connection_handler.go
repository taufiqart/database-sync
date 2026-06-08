package handler

import (
	"fmt"
	"strings"
	"time"

	"database-sync/internal/auth"
	"database-sync/internal/config"
	dbdriver "database-sync/internal/database"
	"database-sync/internal/model"
	"database-sync/internal/repository"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ConnectionHandler struct {
	cfg  *config.Config
	repo *repository.ConnectionRepo
}

func NewConnectionHandler(db *gorm.DB, cfg *config.Config) *ConnectionHandler {
	return &ConnectionHandler{
		cfg:  cfg,
		repo: repository.NewConnectionRepo(db),
	}
}

// --- Request / Response types ---

type createConnectionRequest struct {
	Name         string `json:"name"`
	Type         string `json:"type"`
	Host         string `json:"host"`
	Port         int    `json:"port"`
	Username     string `json:"username"`
	Password     string `json:"password"`
	DatabaseName string `json:"database_name"`
	SSLEnabled   bool   `json:"ssl_enabled"`
	UseSSH       bool   `json:"use_ssh"`
	SSHHost      string `json:"ssh_host"`
	SSHPort      int    `json:"ssh_port"`
	SSHUser      string `json:"ssh_user"`
	SSHPassword  string `json:"ssh_password"`
	SSHKey       string `json:"ssh_key"`
}

type updateConnectionRequest struct {
	Name         *string `json:"name"`
	Type         *string `json:"type"`
	Host         *string `json:"host"`
	Port         *int    `json:"port"`
	Username     *string `json:"username"`
	Password     *string `json:"password"`
	DatabaseName *string `json:"database_name"`
	SSLEnabled   *bool   `json:"ssl_enabled"`
	UseSSH       *bool   `json:"use_ssh"`
	SSHHost      *string `json:"ssh_host"`
	SSHPort      *int    `json:"ssh_port"`
	SSHUser      *string `json:"ssh_user"`
	SSHPassword  *string `json:"ssh_password"`
	SSHKey       *string `json:"ssh_key"`
}

type testConnectionRequest struct {
	Type         string `json:"type"`
	Host         string `json:"host"`
	Port         int    `json:"port"`
	Username     string `json:"username"`
	Password     string `json:"password"`
	DatabaseName string `json:"database_name"`
	SSLEnabled   bool   `json:"ssl_enabled"`
	UseSSH       bool   `json:"use_ssh"`
	SSHHost      string `json:"ssh_host"`
	SSHPort      int    `json:"ssh_port"`
	SSHUser      string `json:"ssh_user"`
	SSHPassword  string `json:"ssh_password"`
	SSHKey       string `json:"ssh_key"`
}

type listResponse struct {
	Data       []model.DatabaseConnection `json:"data"`
	Total      int64                      `json:"total"`
	Page       int                        `json:"page"`
	PerPage    int                        `json:"per_page"`
	TotalPages int                        `json:"total_pages"`
}

// --- Routes ---

// ListConnections GET /api/connections
func (h *ConnectionHandler) ListConnections(c *fiber.Ctx) error {
	claims := auth.GetUser(c)
	page := c.QueryInt("page", 1)
	perPage := c.QueryInt("per_page", 20)
	connType := c.Query("type")

	opts := repository.ListOptions{
		Page:    page,
		PerPage: perPage,
		Type:    connType,
	}

	if claims == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "unauthorized"})
	}
	if claims.Role != "admin" {
		opts.UserID = claims.UserID
	}

	result, err := h.repo.List(opts)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	return c.JSON(listResponse{
		Data:       result.Data,
		Total:      result.Total,
		Page:       result.Page,
		PerPage:    result.PerPage,
		TotalPages: result.TotalPages,
	})
}

// CreateConnection POST /api/connections
func (h *ConnectionHandler) CreateConnection(c *fiber.Ctx) error {
	var req createConnectionRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	req.Name = strings.TrimSpace(req.Name)
	req.Type = strings.TrimSpace(req.Type)
	if req.Name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "name required"})
	}
	if !validType(req.Type) {
		return badType(c)
	}
	if req.Type != "sqlite" && req.Host == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "host required"})
	}

	claims := auth.GetUser(c)
	if claims == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "unauthorized"})
	}

	encrypted, err := dbdriver.Encrypt(req.Password, h.cfg.EncryptionKey)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("encrypt: %v", err),
		})
	}

	conn := model.DatabaseConnection{
		Name:              req.Name,
		Type:              req.Type,
		Host:              req.Host,
		Port:              req.Port,
		Username:          req.Username,
		PasswordEncrypted: encrypted,
		DatabaseName:      req.DatabaseName,
		SSLEnabled:        req.SSLEnabled,
		UseSSH:            req.UseSSH,
		SSHHost:           req.SSHHost,
		SSHPort:           req.SSHPort,
		SSHUser:           req.SSHUser,
		Status:            "unknown",
		CreatedBy:         claims.UserID,
	}

	if req.UseSSH {
		if req.SSHPassword != "" {
			sshEnc, err := dbdriver.Encrypt(req.SSHPassword, h.cfg.EncryptionKey)
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"error": fmt.Sprintf("encrypt ssh password: %v", err),
				})
			}
			conn.SSHPasswordEncrypted = sshEnc
		}
		if req.SSHKey != "" {
			keyEnc, err := dbdriver.Encrypt(req.SSHKey, h.cfg.EncryptionKey)
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"error": fmt.Sprintf("encrypt ssh key: %v", err),
				})
			}
			conn.SSHKeyEncrypted = keyEnc
		}
	}

	if err := h.repo.Create(&conn); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("create: %v", err),
		})
	}

	h.audit(c, claims.UserID, "create", "connection", conn.ID.String(), nil)

	return c.Status(fiber.StatusCreated).JSON(conn)
}

// GetConnection GET /api/connections/:id
func (h *ConnectionHandler) GetConnection(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}
	conn, err := h.resolve(id, c)
	if err != nil {
		return err
	}
	return c.JSON(conn)
}

// UpdateConnection PUT /api/connections/:id
func (h *ConnectionHandler) UpdateConnection(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}
	conn, err := h.resolve(id, c)
	if err != nil {
		return err
	}

	var req updateConnectionRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	if req.Name != nil {
		conn.Name = strings.TrimSpace(*req.Name)
	}
	if req.Type != nil {
		if !validType(*req.Type) {
			return badType(c)
		}
		conn.Type = *req.Type
	}
	if req.Host != nil {
		conn.Host = *req.Host
	}
	if req.Port != nil {
		conn.Port = *req.Port
	}
	if req.Username != nil {
		conn.Username = *req.Username
	}
	if req.Password != nil && *req.Password != "" {
		enc, err := dbdriver.Encrypt(*req.Password, h.cfg.EncryptionKey)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": fmt.Sprintf("encrypt: %v", err),
			})
		}
		conn.PasswordEncrypted = enc
	}
	if req.DatabaseName != nil {
		conn.DatabaseName = *req.DatabaseName
	}
	if req.SSLEnabled != nil {
		conn.SSLEnabled = *req.SSLEnabled
	}
	if req.UseSSH != nil {
		conn.UseSSH = *req.UseSSH
	}
	if req.SSHHost != nil {
		conn.SSHHost = *req.SSHHost
	}
	if req.SSHPort != nil {
		conn.SSHPort = *req.SSHPort
	}
	if req.SSHUser != nil {
		conn.SSHUser = *req.SSHUser
	}
	if req.SSHPassword != nil && *req.SSHPassword != "" {
		sshEnc, err := dbdriver.Encrypt(*req.SSHPassword, h.cfg.EncryptionKey)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": fmt.Sprintf("encrypt ssh password: %v", err),
			})
		}
		conn.SSHPasswordEncrypted = sshEnc
	}
	if req.SSHKey != nil && *req.SSHKey != "" {
		keyEnc, err := dbdriver.Encrypt(*req.SSHKey, h.cfg.EncryptionKey)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": fmt.Sprintf("encrypt ssh key: %v", err),
			})
		}
		conn.SSHKeyEncrypted = keyEnc
	}

	if err := h.repo.Update(conn); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("update: %v", err),
		})
	}

	claims := auth.GetUser(c)
	h.audit(c, claims.UserID, "update", "connection", conn.ID.String(), nil)

	return c.JSON(conn)
}

// DeleteConnection DELETE /api/connections/:id
func (h *ConnectionHandler) DeleteConnection(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}
	conn, err := h.resolve(id, c)
	if err != nil {
		return err
	}

	if err := h.repo.Delete(conn); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("delete: %v", err),
		})
	}

	claims := auth.GetUser(c)
	h.audit(c, claims.UserID, "delete", "connection", conn.ID.String(), nil)

	return c.JSON(fiber.Map{"message": "deleted"})
}

// TestConnectionBody POST /api/connections/test — creds in body, no save
func (h *ConnectionHandler) TestConnectionBody(c *fiber.Ctx) error {
	var req testConnectionRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	req.Type = strings.TrimSpace(req.Type)
	if !validType(req.Type) {
		return badType(c)
	}

	conn := &model.DatabaseConnection{
		Type:         req.Type,
		Host:         req.Host,
		Port:         req.Port,
		Username:     req.Username,
		DatabaseName: req.DatabaseName,
		SSLEnabled:   req.SSLEnabled,
		UseSSH:       req.UseSSH,
		SSHHost:      req.SSHHost,
		SSHPort:      req.SSHPort,
		SSHUser:      req.SSHUser,
	}

	start := time.Now()
	err := dbdriver.TestConnectionDirect(conn, req.Password, req.SSHPassword, req.SSHKey)
	elapsed := time.Since(start).Milliseconds()

	status := "success"
	msg := "connection successful"
	if err != nil {
		status = "error"
		msg = err.Error()
	}

	return c.JSON(fiber.Map{
		"status":     status,
		"message":    msg,
		"latency_ms": elapsed,
	})
}

// TestSavedConnection POST /api/connections/:id/test — test saved, update status
func (h *ConnectionHandler) TestSavedConnection(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}
	conn, err := h.resolve(id, c)
	if err != nil {
		return err
	}

	start := time.Now()
	err = dbdriver.TestConnection(conn, h.cfg.EncryptionKey)
	elapsed := time.Since(start).Milliseconds()

	status := "online"
	msg := "connection successful"
	if err != nil {
		status = "error"
		msg = err.Error()
	}

	if updateErr := h.repo.UpdateStatus(conn.ID, status); updateErr != nil {
		fmt.Printf("update status: %v\n", updateErr)
	}

	claims := auth.GetUser(c)
	h.audit(c, claims.UserID, "test", "connection", conn.ID.String(), &msg)

	return c.JSON(fiber.Map{
		"status":     status,
		"message":    msg,
		"latency_ms": elapsed,
	})
}

// ListTables GET /api/connections/:id/tables — fetch tables/collections from saved connection
func (h *ConnectionHandler) ListTables(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}
	conn, err := h.resolve(id, c)
	if err != nil {
		return err
	}

	tables, err := dbdriver.FetchTables(conn, h.cfg.EncryptionKey)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("fetch tables: %v", err),
		})
	}

	return c.JSON(tables)
}

// ListTableColumns GET /api/connections/:id/tables/:table/columns — fetch columns for a table
func (h *ConnectionHandler) ListTableColumns(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}
	table := c.Params("table")
	if table == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "table required"})
	}
	conn, err := h.resolve(id, c)
	if err != nil {
		return err
	}

	cols, err := dbdriver.FetchTableColumns(conn, table, h.cfg.EncryptionKey)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("fetch columns: %v", err),
		})
	}

	return c.JSON(cols)
}

// --- helpers ---

func (h *ConnectionHandler) resolve(id uuid.UUID, c *fiber.Ctx) (*model.DatabaseConnection, error) {
	claims := auth.GetUser(c)
	if claims == nil {
		return nil, c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "unauthorized"})
	}

	var conn *model.DatabaseConnection
	var err error
	if claims.Role == "admin" {
		conn, err = h.repo.FindByID(id)
	} else {
		conn, err = h.repo.FindByIDAndUser(id, claims.UserID)
	}
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "not found"})
		}
		return nil, c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}
	return conn, nil
}

func (h *ConnectionHandler) audit(c *fiber.Ctx, userID uuid.UUID, action, resource, resourceID string, detail *string) {
	h.repo.CreateAuditLog(userID, action, resource, resourceID, detail, c.IP())
}

func validType(t string) bool {
	switch t {
	case "mysql", "postgresql", "mongodb", "sqlite":
		return true
	}
	return false
}

func badType(c *fiber.Ctx) error {
	return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
		"error": "type must be mysql, postgresql, mongodb, or sqlite",
	})
}
