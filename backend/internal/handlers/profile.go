package handlers

import (
	"context"
	"time"

	"cv-landing-page-backend/internal/config"
	"cv-landing-page-backend/internal/db"
	"cv-landing-page-backend/internal/middleware"
	"cv-landing-page-backend/internal/models"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"golang.org/x/crypto/bcrypt"
)

type ProfileHandler struct {
	cfg      *config.Config
	validate *validator.Validate
}

func NewProfileHandler(cfg *config.Config) *ProfileHandler {
	return &ProfileHandler{
		cfg:      cfg,
		validate: validator.New(),
	}
}

func (h *ProfileHandler) UpdateProfile(c *fiber.Ctx) error {
	claims, ok := c.Locals("user").(*middleware.UserClaims)
	if !ok || claims == nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "Unauthorized"})
	}

	var req models.ProfileUpdateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if err := h.validate.Struct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Validation failed",
			"details": err.Error(),
		})
	}

	database, err := db.GetDatabase(h.cfg.MongoURI)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Database not configured"})
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	filter := bson.M{"email": claims.Email}
	if claims.Email == "" {
		filter = bson.M{"username": claims.Username}
	}

	var user models.User
	if err := database.Collection("users").FindOne(ctx, filter).Decode(&user); err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "User not found"})
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.CurrentPassword)); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Incorrect current password"})
	}

	updateFields := bson.M{
		"name":      req.Name,
		"updatedAt": time.Now(),
	}

	if req.NewPassword != "" {
		hashed, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), 12)
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to hash password"})
		}
		updateFields["password"] = string(hashed)
	}

	if _, err := database.Collection("users").UpdateOne(ctx, bson.M{"_id": user.ID}, bson.M{"$set": updateFields}); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to update profile"})
	}

	user.Name = req.Name
	if tokenStr, err := signUserToken(h.cfg.JWTSecret, user); err == nil {
		setAuthCookie(c, tokenStr, h.cfg.CookieSecure)
	}

	return c.JSON(fiber.Map{
		"message": "Profile updated successfully",
		"user": fiber.Map{
			"id":       user.ID.Hex(),
			"username": user.Username,
			"name":     user.Name,
			"email":    user.Email,
			"role":     user.Role,
		},
	})
}
