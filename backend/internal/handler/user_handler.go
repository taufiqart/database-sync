package handler

import (
	"strings"

	"database-sync/internal/auth"
	apperrors "database-sync/internal/errors"
	"database-sync/internal/model"
	"database-sync/internal/repository"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type UserHandler struct {
	db   *gorm.DB
	repo *repository.UserRepository
}

func NewUserHandler(db *gorm.DB) *UserHandler {
	return &UserHandler{
		db:   db,
		repo: repository.NewUserRepository(db),
	}
}

type createUserRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	FullName string `json:"full_name"`
	Role     string `json:"role"`
}

type updateUserRequest struct {
	Email    *string `json:"email,omitempty"`
	FullName *string `json:"full_name,omitempty"`
	Role     *string `json:"role,omitempty"`
	IsActive *bool   `json:"is_active,omitempty"`
}

func (h *UserHandler) ListUsers(c *fiber.Ctx) error {
	users, err := h.repo.List()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(apperrors.ErrInternal)
	}

	resp := make([]userResponse, 0, len(users))
	for _, u := range users {
		resp = append(resp, userResponse{
			ID:       u.ID,
			Email:    u.Email,
			FullName: u.FullName,
			Role:     u.Role,
		})
	}

	return c.JSON(resp)
}

func (h *UserHandler) GetUser(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(apperrors.NewBadRequest("invalid user id"))
	}

	user, err := h.repo.FindByID(id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(apperrors.ErrNotFound)
	}

	return c.JSON(userResponse{
		ID:       user.ID,
		Email:    user.Email,
		FullName: user.FullName,
		Role:     user.Role,
	})
}

func (h *UserHandler) CreateUser(c *fiber.Ctx) error {
	var req createUserRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(apperrors.NewBadRequest("invalid request body"))
	}

	req.Email = strings.TrimSpace(strings.ToLower(req.Email))
	req.FullName = strings.TrimSpace(req.FullName)

	if req.Email == "" || req.Password == "" {
		return c.Status(fiber.StatusBadRequest).JSON(apperrors.NewBadRequest("email and password required"))
	}
	if err := validatePassword(req.Password); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(err)
	}

	if req.Role == "" {
		req.Role = "viewer"
	}
	validRoles := map[string]bool{"admin": true, "editor": true, "viewer": true}
	if !validRoles[req.Role] {
		return c.Status(fiber.StatusBadRequest).JSON(apperrors.NewBadRequest("invalid role, must be admin, editor, or viewer"))
	}

	existing, _ := h.repo.FindByEmail(req.Email)
	if existing != nil {
		return c.Status(fiber.StatusConflict).JSON(apperrors.ErrConflict)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), 10)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(apperrors.ErrInternal)
	}

	user := &model.User{
		Email:        req.Email,
		PasswordHash: string(hash),
		FullName:     req.FullName,
		Role:         req.Role,
		IsActive:     true,
	}

	if err := h.repo.Create(user); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(apperrors.ErrInternal)
	}

	claims := auth.GetUser(c)
	if claims != nil {
		h.logAudit(claims.UserID, "admin_create_user", "user", user.ID.String(), "Admin created user: "+user.Email, c.IP())
	}

	return c.Status(fiber.StatusCreated).JSON(userResponse{
		ID:       user.ID,
		Email:    user.Email,
		FullName: user.FullName,
		Role:     user.Role,
	})
}

func (h *UserHandler) UpdateUser(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(apperrors.NewBadRequest("invalid user id"))
	}

	user, err := h.repo.FindByID(id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(apperrors.ErrNotFound)
	}

	var req updateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(apperrors.NewBadRequest("invalid request body"))
	}

	if req.Email != nil {
		email := strings.TrimSpace(strings.ToLower(*req.Email))
		// check uniqueness
		if email != user.Email {
			existing, _ := h.repo.FindByEmail(email)
			if existing != nil {
				return c.Status(fiber.StatusConflict).JSON(apperrors.ErrConflict)
			}
		}
		user.Email = email
	}
	if req.FullName != nil {
		user.FullName = strings.TrimSpace(*req.FullName)
	}
	if req.Role != nil {
		validRoles := map[string]bool{"admin": true, "editor": true, "viewer": true}
		if !validRoles[*req.Role] {
			return c.Status(fiber.StatusBadRequest).JSON(apperrors.NewBadRequest("invalid role"))
		}
		user.Role = *req.Role
	}
	if req.IsActive != nil {
		user.IsActive = *req.IsActive
	}

	if err := h.repo.Update(user); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(apperrors.ErrInternal)
	}

	claims := auth.GetUser(c)
	if claims != nil {
		h.logAudit(claims.UserID, "admin_update_user", "user", user.ID.String(), "Admin updated user: "+user.Email, c.IP())
	}

	return c.JSON(userResponse{
		ID:       user.ID,
		Email:    user.Email,
		FullName: user.FullName,
		Role:     user.Role,
	})
}

func (h *UserHandler) DeleteUser(c *fiber.Ctx) error {
	id, err := uuid.Parse(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(apperrors.NewBadRequest("invalid user id"))
	}

	// prevent self-deletion
	claims := auth.GetUser(c)
	if claims != nil && claims.UserID == id {
		return c.Status(fiber.StatusBadRequest).JSON(apperrors.NewBadRequest("cannot delete yourself"))
	}

	if err := h.repo.Delete(id); err != nil {
		return c.Status(fiber.StatusNotFound).JSON(apperrors.ErrNotFound)
	}

	if claims != nil {
		h.logAudit(claims.UserID, "admin_delete_user", "user", id.String(), "Admin deleted user", c.IP())
	}

	return c.SendStatus(fiber.StatusNoContent)
}

func (h *UserHandler) logAudit(userID uuid.UUID, action, resource, resourceID, detail, ip string) {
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
