package user

import (
	"CA_Portal_backend/database"
	"CA_Portal_backend/models"
	"CA_Portal_backend/services"
	"CA_Portal_backend/utils"
	"context"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func UpdateUserDetails(c *fiber.Ctx) error {
	username, status, err := utils.ExtractBearerUsername(c)
	if err != nil {
		return c.Status(status).JSON(fiber.Map{"message": err.Error()})
	}
	// Only profile fields are writable. Account identity, passwords, points and
	// referral state are managed by their dedicated endpoints or the server.
	var req struct {
		Username  string  `json:"username"`
		Name      *string `json:"name"`
		Whatsapp  *string `json:"whatsappNumber"`
		Institute *string `json:"institute"`
		City      *string `json:"city"`
		Postal    *string `json:"postal_code"`
		Pin       *string `json:"pin_code"`
		Why       *string `json:"why_choose_you"`
		Branch    *string `json:"branch"`
		Year      *int    `json:"year"`
		WereCA    *bool   `json:"were_ca"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{"message": "Invalid request body"})
	}
	if req.Username != "" && strings.ToLower(strings.TrimSpace(req.Username)) != username {
		return c.Status(403).JSON(fiber.Map{"message": "Cannot update another account"})
	}
	update := bson.M{"updatedAt": time.Now()}
	fields := map[string]*string{
		"name": req.Name, "whatsappNumber": req.Whatsapp, "institute": req.Institute,
		"city": req.City, "postal_code": req.Postal, "pin_code": req.Pin,
		"why_choose_you": req.Why, "branch": req.Branch,
	}
	for key, value := range fields {
		if value != nil {
			update[key] = strings.TrimSpace(*value)
		}
	}
	if req.Year != nil {
		update["year"] = *req.Year
	}
	if req.WereCA != nil {
		update["were_ca"] = *req.WereCA
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	db, err := database.Connect()
	if err != nil {
		return c.Status(503).JSON(fiber.Map{"message": "Database unavailable"})
	}
	var user models.User
	err = db.Collection("users").FindOneAndUpdate(ctx, bson.M{"username": username},
		bson.M{"$set": update}, options.FindOneAndUpdate().SetReturnDocument(options.After)).Decode(&user)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": "Unable to update profile"})
	}
	rank, tasks := services.GetUserRankAndTasks(ctx, db, user)
	return c.JSON(fiber.Map{"message": "User updated successfully", "user": services.FormatUserPayload(user, rank, tasks)})
}
