package handler

import (
	apperrors "database-sync/internal/errors"
	"database-sync/internal/repository"
	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type SettingHandler struct {
	repo *repository.SettingRepository
}

func NewSettingHandler(db *gorm.DB) *SettingHandler {
	return &SettingHandler{
		repo: repository.NewSettingRepository(db),
	}
}

func (h *SettingHandler) GetSettings(c *fiber.Ctx) error {
	settings, err := h.repo.GetAll()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(apperrors.ErrInternal)
	}

	result := make(map[string]string)
	for _, s := range settings {
		result[s.Key] = s.Value
	}

	return c.JSON(result)
}

func (h *SettingHandler) SaveSettings(c *fiber.Ctx) error {
	var req map[string]string
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(apperrors.NewBadRequest("invalid request body"))
	}

	// Only allow known settings keys
	allowedKeys := map[string]bool{
		"discord_webhook":       true,
		"telegram_bot_token":    true,
		"telegram_chat_id":      true,
		"smtp_host":            true,
		"smtp_port":            true,
		"smtp_user":            true,
		"smtp_pass":            true,
		"smtp_from":            true,
	}

	for k, v := range req {
		if !allowedKeys[k] {
			return c.Status(fiber.StatusBadRequest).JSON(apperrors.NewBadRequest("unknown setting key: " + k))
		}
		if err := h.repo.Set(k, v); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(apperrors.ErrInternal)
		}
	}

	return c.JSON(fiber.Map{"message": "settings saved successfully"})
}
