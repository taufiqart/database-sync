package auth

import (
	"strings"

	apperrors "database-sync/internal/errors"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

const claimsKey = "auth"

func AuthRequired(db *gorm.DB) fiber.Handler {
	return func(c *fiber.Ctx) error {
		token := c.Get("Authorization")
		if token == "" {
			token = c.Query("token") // support SSE/EventSource (cannot set headers)
		}
		if token == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(apperrors.ErrUnauthorized)
		}

		// Handle "Bearer <token>" format
		if strings.HasPrefix(strings.ToLower(token), "bearer ") {
			token = strings.TrimSpace(token[7:])
		}

		claims, err := ValidateToken(token)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(apperrors.ErrUnauthorized)
		}

		// Verify user still exists, is active, and not soft-deleted in the database
		// This prevents deleted or deactivated users from using old tokens
		var count int64
		db.Table("users").
			Where("id = ? AND is_active = ? AND deleted_at IS NULL", claims.UserID, true).
			Count(&count)

		if count == 0 {
			return c.Status(fiber.StatusUnauthorized).JSON(apperrors.ErrUnauthorized)
		}

		c.Locals(claimsKey, claims)
		return c.Next()
	}
}

func RequireRole(roles ...string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		claims, ok := c.Locals(claimsKey).(*Claims)
		if !ok {
			return c.Status(fiber.StatusForbidden).JSON(apperrors.ErrForbidden)
		}
		for _, role := range roles {
			if claims.Role == role {
				return c.Next()
			}
		}
		return c.Status(fiber.StatusForbidden).JSON(apperrors.ErrForbidden)
	}
}

func GetUser(c *fiber.Ctx) *Claims {
	claims, _ := c.Locals(claimsKey).(*Claims)
	return claims
}


