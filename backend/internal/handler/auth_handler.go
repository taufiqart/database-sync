package handler

import (
	"net/mail"
	"strings"
	"time"
	"unicode"

	"database-sync/internal/auth"
	"database-sync/internal/config"
	apperrors "database-sync/internal/errors"
	"database-sync/internal/model"
	"database-sync/internal/repository"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthHandler struct {
	db  *gorm.DB
	cfg *config.Config
	repo *repository.UserRepository
}

func NewAuthHandler(db *gorm.DB, cfg *config.Config) *AuthHandler {
	return &AuthHandler{
		db:  db,
		cfg: cfg,
		repo: repository.NewUserRepository(db),
	}
}

type registerRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	FullName string `json:"full_name"`
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type authResponse struct {
	Token string      `json:"token"`
	User  userResponse `json:"user"`
}

type userResponse struct {
	ID       uuid.UUID `json:"id"`
	Email    string    `json:"email"`
	FullName string    `json:"full_name"`
	Role     string    `json:"role"`
}

func (h *AuthHandler) Register(c *fiber.Ctx) error {
	var req registerRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(apperrors.NewBadRequest("invalid request body"))
	}

	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	req.FullName = strings.TrimSpace(req.FullName)

	if err := validateRegister(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(err)
	}

	existing, _ := h.repo.FindByEmail(req.Email)
	if existing != nil {
		return c.Status(fiber.StatusConflict).JSON(apperrors.ErrConflict)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), 10)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(apperrors.ErrInternal)
	}

	var userCount int64
	h.db.Model(&model.User{}).Count(&userCount)

	role := "viewer"
	if userCount == 0 {
		role = "admin"
	}

	user := &model.User{
		Email:        req.Email,
		PasswordHash: string(hash),
		FullName:     req.FullName,
		Role:         role,
		IsActive:     true,
	}

	if err := h.repo.Create(user); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(apperrors.ErrInternal)
	}

	token, err := auth.GenerateToken(user.ID, user.Role)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(apperrors.ErrInternal)
	}

	h.logAudit(user.ID, "register", "user", user.ID.String(), "User registered", c.IP())

	return c.Status(fiber.StatusCreated).JSON(authResponse{
		Token: token,
		User: userResponse{
			ID:       user.ID,
			Email:    user.Email,
			FullName: user.FullName,
			Role:     user.Role,
		},
	})
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req loginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(apperrors.NewBadRequest("invalid request body"))
	}

	req.Email = strings.TrimSpace(strings.ToLower(req.Email))

	if req.Email == "" || req.Password == "" {
		return c.Status(fiber.StatusBadRequest).JSON(apperrors.NewBadRequest("email and password required"))
	}

	if h.repo.IsLockedOut(req.Email) {
		remaining := h.repo.GetLockoutRemaining(req.Email)
		h.logAudit(uuid.Nil, "login_locked", "user", req.Email, "Account locked: "+remaining.String(), c.IP())
		return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
			"code":    429,
			"message": "account temporarily locked due to too many failed attempts",
			"retry_after_seconds": int(remaining.Seconds()),
		})
	}

	user, err := h.repo.FindByEmail(req.Email)
	if err != nil {
		h.repo.RecordFailedAttempt(req.Email)
		h.logAudit(uuid.Nil, "login_failed", "user", req.Email, "invalid email", c.IP())
		return c.Status(fiber.StatusUnauthorized).JSON(apperrors.ErrUnauthorized)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		h.repo.RecordFailedAttempt(req.Email)
		h.logAudit(user.ID, "login_failed", "user", user.ID.String(), "invalid password", c.IP())
		return c.Status(fiber.StatusUnauthorized).JSON(apperrors.ErrUnauthorized)
	}

	if !user.IsActive {
		return c.Status(fiber.StatusForbidden).JSON(apperrors.ErrForbidden)
	}

	// success — clear failed attempts
	h.repo.ClearAttempts(req.Email)

	// update last login
	now := time.Now()
	user.LastLoginAt = &now
	h.db.Model(user).Update("last_login_at", &now)

	token, err := auth.GenerateToken(user.ID, user.Role)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(apperrors.ErrInternal)
	}

	h.logAudit(user.ID, "login", "user", user.ID.String(), "User logged in", c.IP())

	return c.JSON(authResponse{
		Token: token,
		User: userResponse{
			ID:       user.ID,
			Email:    user.Email,
			FullName: user.FullName,
			Role:     user.Role,
		},
	})
}

func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	claims := auth.GetUser(c)
	if claims != nil {
		h.logAudit(claims.UserID, "logout", "user", claims.UserID.String(), "User logged out", c.IP())
	}
	return c.JSON(fiber.Map{"message": "logged out successfully"})
}

func (h *AuthHandler) SSEToken(c *fiber.Ctx) error {
	claims := auth.GetUser(c)
	if claims == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(apperrors.ErrUnauthorized)
	}

	token, err := auth.GenerateSSEToken(claims.UserID)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(apperrors.ErrInternal)
	}

	return c.JSON(fiber.Map{"token": token})
}

func (h *AuthHandler) Refresh(c *fiber.Ctx) error {
	claims := auth.GetUser(c)
	if claims == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(apperrors.ErrUnauthorized)
	}

	// verify user still exists and is active
	user, err := h.repo.FindByID(claims.UserID)
	if err != nil || !user.IsActive {
		return c.Status(fiber.StatusUnauthorized).JSON(apperrors.ErrUnauthorized)
	}

	token, err := auth.GenerateToken(user.ID, user.Role)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(apperrors.ErrInternal)
	}

	return c.JSON(fiber.Map{"token": token})
}

// helpers

func validateRegister(req registerRequest) *apperrors.AppError {
	if req.Email == "" {
		return apperrors.NewBadRequest("email is required")
	}
	if _, err := mail.ParseAddress(req.Email); err != nil {
		return apperrors.NewBadRequest("invalid email format")
	}
	if err := validatePassword(req.Password); err != nil {
		return err
	}
	return nil
}

func validatePassword(password string) *apperrors.AppError {
	if len(password) < 8 {
		return apperrors.NewBadRequest("password must be at least 8 characters")
	}
	hasLetter := false
	hasNumber := false
	for _, ch := range password {
		if unicode.IsLetter(ch) {
			hasLetter = true
		}
		if unicode.IsDigit(ch) {
			hasNumber = true
		}
	}
	if !hasLetter || !hasNumber {
		return apperrors.NewBadRequest("password must contain at least one letter and one number")
	}
	return nil
}

func (h *AuthHandler) logAudit(userID uuid.UUID, action, resource, resourceID, detail, ip string) {
	d := detail
	h.db.Create(&model.AuditLog{
		UserID:     userID,
		Action:     action,
		Resource:   resource,
		ResourceID: resourceID,
		Detail:     &d,
		IP:         ip,
	})
}
