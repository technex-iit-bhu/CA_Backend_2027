package user

import (
	"CA_Portal_backend/database"
	"CA_Portal_backend/models"
	"CA_Portal_backend/services"
	"CA_Portal_backend/utils"
	"context"
	"encoding/json"
	"errors"
	"net/mail"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type registerRequest struct {
	Name           string          `json:"name"`
	Username       string          `json:"username"`
	Email          string          `json:"email"`
	Password       string          `json:"password"`
	PhoneNumber    string          `json:"phoneNumber"`
	Phone          string          `json:"phone"`
	WhatsappNumber string          `json:"whatsappNumber"`
	Whatsapp       string          `json:"whatsapp"`
	Institute      string          `json:"institute"`
	Branch         string          `json:"branch"`
	Year           json.RawMessage `json:"year"`
	City           string          `json:"city"`
	PostalCode     string          `json:"postal_code"`
	Postal         string          `json:"postal"`
	PinCode        string          `json:"pin_code"`
	Pin            string          `json:"pin"`
	WhyChooseYou   string          `json:"why_choose_you"`
	WhyChooseCamel string          `json:"whyChooseYou"`
	WereCA         *bool           `json:"were_ca"`
	WereCACamel    *bool           `json:"wereCA"`
	ReferralCode   string          `json:"referral_code"`
	ReferralCamel  string          `json:"referralCode"`
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		trimmed := strings.TrimSpace(v)
		if trimmed != "" {
			return trimmed
		}
	}
	return ""
}

func parseFlexibleYear(raw json.RawMessage) int {
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" || trimmed == "null" {
		return 0
	}
	var asInt int
	if err := json.Unmarshal(raw, &asInt); err == nil {
		return asInt
	}
	var asStr string
	if err := json.Unmarshal(raw, &asStr); err == nil {
		if parsed, convErr := strconv.Atoi(strings.TrimSpace(asStr)); convErr == nil {
			return parsed
		}
	}
	return 0
}

func CreateUser(c *fiber.Ctx) error {
	req := new(registerRequest)
	if err := c.BodyParser(req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error":   err.Error(),
			"message": "Failed to parse JSON Body",
		})
	}

	username := strings.TrimSpace(strings.ToLower(req.Username))
	email := strings.TrimSpace(strings.ToLower(req.Email))
	name := strings.TrimSpace(req.Name)
	phone := firstNonEmpty(req.PhoneNumber, req.Phone)
	whatsapp := firstNonEmpty(req.WhatsappNumber, req.Whatsapp, phone)
	institute := strings.TrimSpace(req.Institute)
	postal := firstNonEmpty(req.PostalCode, req.Postal)
	pin := firstNonEmpty(req.PinCode, req.Pin)
	whyChooseYou := firstNonEmpty(req.WhyChooseYou, req.WhyChooseCamel)
	incomingReferral := firstNonEmpty(req.ReferralCode, req.ReferralCamel)

	wereCA := false
	if req.WereCA != nil {
		wereCA = *req.WereCA
	} else if req.WereCACamel != nil {
		wereCA = *req.WereCACamel
	}

	if name == "" || username == "" || email == "" || phone == "" || institute == "" {
		return c.Status(400).JSON(fiber.Map{
			"message": "Name, username, email, phone, and institute are required.",
		})
	}
	address, emailErr := mail.ParseAddress(email)
	if !regexp.MustCompile(`^[a-z0-9_]{3,20}$`).MatchString(username) || emailErr != nil || address.Address != email ||
		!regexp.MustCompile(`^[0-9]{10}$`).MatchString(phone) || !regexp.MustCompile(`^[0-9]{10}$`).MatchString(whatsapp) {
		return c.Status(400).JSON(fiber.Map{"message": "Use a valid email, a 3–20 character username, and 10-digit phone numbers."})
	}
	if len(req.Password) > 72 {
		return c.Status(400).JSON(fiber.Map{"message": "Password must be at most 72 bytes."})
	}

	if !utils.IsSafe(req.Password) {
		return c.Status(400).JSON(fiber.Map{
			"error":   "Password is not safe!!",
			"message": "Password must contain at least 8 characters, 1 uppercase & 1 lowercase letter, 1 number and 1 special character",
		})
	}

	// Validate session configuration before saving an account.
	token, err := utils.SerialiseUser(username)
	if err != nil {
		return c.Status(503).JSON(fiber.Map{"message": "Registration is temporarily unavailable"})
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	db, err := database.Connect()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{"message": err.Error()})
	}

	collection := db.Collection("users")

	var existingUser models.User
	if err = collection.FindOne(ctx, bson.D{{Key: "username", Value: username}}).Decode(&existingUser); err == nil {
		return c.Status(400).JSON(fiber.Map{
			"message": "Username already exists!!",
		})
	} else if !errors.Is(err, mongo.ErrNoDocuments) {
		return c.Status(503).JSON(fiber.Map{"message": "Unable to check account availability"})
	}

	if err = collection.FindOne(ctx, bson.D{{Key: "email", Value: email}}).Decode(&existingUser); err == nil {
		return c.Status(400).JSON(fiber.Map{
			"message": "Email already exists!!",
		})
	} else if !errors.Is(err, mongo.ErrNoDocuments) {
		return c.Status(503).JSON(fiber.Map{"message": "Unable to check account availability"})
	}

	if err = collection.FindOne(ctx, bson.D{{Key: "phoneNumber", Value: phone}}).Decode(&existingUser); err == nil {
		return c.Status(400).JSON(fiber.Map{
			"message": "Phone number already exists!!",
		})
	} else if !errors.Is(err, mongo.ErrNoDocuments) {
		return c.Status(503).JSON(fiber.Map{"message": "Unable to check account availability"})
	}

	now := time.Now()
	user := models.User{
		Name:           name,
		Username:       username,
		Email:          email,
		Password:       utils.HashPassword(req.Password),
		PhoneNumber:    phone,
		WhatsappNumber: whatsapp,
		Institute:      institute,
		Branch:         strings.TrimSpace(req.Branch),
		Year:           parseFlexibleYear(req.Year),
		City:           strings.TrimSpace(req.City),
		Postal_address: postal,
		Pin_code:       pin,
		WhyChooseYou:   whyChooseYou,
		WereCA:         wereCA,
		Points:         0,
		ReferralCount:  0,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	user.CA_ID = utils.GenerateCAID(user)
	user.ReferralCode = utils.GetReferralCode(user)

	var referrerID primitive.ObjectID
	if incomingReferral != "" {
		var refFilter bson.D
		if idx := strings.Index(incomingReferral, "_ca_"); idx != -1 {
			caID := strings.TrimSpace(incomingReferral[idx+4:])
			refFilter = bson.D{{Key: "ca_id", Value: caID}}
		} else {
			refFilter = bson.D{{Key: "referral_code", Value: incomingReferral}}
		}

		var referrer models.User
		if err := collection.FindOne(ctx, refFilter).Decode(&referrer); err != nil {
			return c.Status(400).JSON(fiber.Map{
				"message": "Referral code not found",
			})
		}
		referrerID = referrer.ID
		user.IsReferred = true
		user.ReferredBy = referrer.CA_ID
	}

	r, err := collection.InsertOne(ctx, user)
	if err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return c.Status(409).JSON(fiber.Map{"message": "Username, email, or phone number already exists"})
		}
		return c.Status(500).JSON(fiber.Map{
			"error":   err.Error(),
			"message": "Failed to create user!!",
		})
	}

	if oid, ok := r.InsertedID.(primitive.ObjectID); ok {
		user.ID = oid
	}

	if !referrerID.IsZero() {
		_, _ = collection.UpdateOne(
			ctx,
			bson.D{{Key: "_id", Value: referrerID}},
			bson.D{{Key: "$inc", Value: bson.D{{Key: "referral_count", Value: 1}}}},
		)
	}

	rank, tasksDone := services.GetUserRankAndTasks(ctx, db, user)
	return c.Status(201).JSON(fiber.Map{
		"id":      r.InsertedID,
		"token":   token,
		"user":    services.FormatUserPayload(user, rank, tasksDone),
		"message": "User created successfully",
	})
}
