package user

import (
	"CA_Portal_backend/database"
	"CA_Portal_backend/models"
	"CA_Portal_backend/utils"
	"context"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func SetReferral(c *fiber.Ctx) error {
	username, status, authErr := utils.ExtractBearerUsername(c)
	if authErr != nil {
		return c.Status(status).JSON(fiber.Map{"message": authErr.Error()})
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	db, err := database.Connect()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": err.Error()})
	}

	type Request struct {
		ReferralCode string `json:"referral_code,omitempty" bson:"referral_code,omitempty" binding:"required"`
		Username     string `json:"username,omitempty" bson:"username,omitempty" binding:"required"`
	}

	body := new(Request)
	if err := c.BodyParser(body); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error":   err.Error(),
			"message": "Failed to parse JSON Body",
		})
	}

	code := body.ReferralCode
	index := strings.Index(code, "_ca_")
	if index == -1 {
		return c.Status(400).JSON(fiber.Map{
			"error":   "Invalid Referral Code",
			"message": "Referral Code does not match the required format",
		})
	}
	ca_id := code[index+4:]
	filter := bson.D{{Key: "ca_id", Value: ca_id}}

	if body.Username != "" && strings.TrimSpace(strings.ToLower(body.Username)) != username {
		return c.Status(403).JSON(fiber.Map{"message": "Cannot update another account"})
	}
	currentUserFilter := bson.D{{Key: "username", Value: username}}
	currentUser := new(models.User)
	if err := db.Collection("users").FindOne(ctx, currentUserFilter).Decode(currentUser); err != nil {
		return c.Status(404).JSON(fiber.Map{"message": "User not found"})
	}
	if currentUser.IsReferred {
		return c.Status(400).JSON(fiber.Map{"message": "Referral has already been applied"})
	}
	if currentUser.CA_ID == ca_id {
		return c.Status(400).JSON(fiber.Map{"message": "Cannot use your own referral code"})
	}

	update := bson.D{{Key: "$inc", Value: bson.D{{Key: "referral_count", Value: 1}}}}
	user := new(models.User)
	err = db.Collection("users").FindOneAndUpdate(
		ctx,
		filter,
		update,
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(user)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{
			"error":   err.Error(),
			"message": "Referrer not found",
		})
	}

	updateReferred := bson.D{{Key: "$set", Value: bson.D{
		{Key: "is_referred", Value: true},
		{Key: "referred_by", Value: ca_id},
	}}}
	_, err = db.Collection("users").UpdateOne(ctx, currentUserFilter, updateReferred)
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error":   err.Error(),
			"message": "Failed to set Referral status",
		})
	}

	return c.JSON(fiber.Map{
		"message":       "Updated Referral Successfully",
		"referral_code": body.ReferralCode,
	})
}
