package handler

import (
	"CA_Portal_backend/config"
	"CA_Portal_backend/database"
	"context"
	"time"

	"github.com/gofiber/fiber/v2"
)

func Health(c *fiber.Ctx) error {
	if config.Config("JWT_SECRET") == "" {
		return c.Status(503).JSON(fiber.Map{"status": "unavailable"})
	}
	db, err := database.Connect()
	if err == nil {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		err = db.Client().Ping(ctx, nil)
	}
	if err != nil {
		return c.Status(503).JSON(fiber.Map{"status": "unavailable"})
	}
	return c.JSON(fiber.Map{"status": "ok"})
}
