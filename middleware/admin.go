package middleware

import (
	"CA_Portal_backend/config"
	"CA_Portal_backend/utils"
	"strings"

	"github.com/gofiber/fiber/v2"
)

// RequireAdmin denies access unless an authenticated account is explicitly allowed.
// Only add existing, organizer-controlled accounts to ADMIN_USERNAMES.
func RequireAdmin(c *fiber.Ctx) error {
	username, status, err := utils.ExtractBearerUsername(c)
	if err != nil {
		return c.Status(status).JSON(fiber.Map{"message": err.Error()})
	}
	for _, allowed := range strings.Split(config.Config("ADMIN_USERNAMES"), ",") {
		if allowed = strings.ToLower(strings.TrimSpace(allowed)); allowed != "" && allowed == username {
			return c.Next()
		}
	}
	return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"message": "Administrator access required"})
}
