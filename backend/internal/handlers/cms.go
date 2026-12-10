package handlers

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"cv-landing-page-backend/internal/config"
	"cv-landing-page-backend/internal/db"
	"cv-landing-page-backend/internal/models"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type CMSHandler struct {
	cfg      *config.Config
	validate *validator.Validate
}

func NewCMSHandler(cfg *config.Config) *CMSHandler {
	return &CMSHandler{
		cfg:      cfg,
		validate: validator.New(),
	}
}

func collectionForSection(section string) string {
	if section == "" {
		return ""
	}
	return strings.ToUpper(section[:1]) + section[1:]
}

func newSectionPayload(section string) (any, bool) {
	switch section {
	case "nav":
		return &models.NavSection{}, true
	case "hero":
		return &models.HeroSection{}, true
	case "workExperience":
		return &models.WorkExperienceSection{}, true
	case "educationAndAwards":
		return &models.EducationAndAwardsSection{}, true
	case "projects":
		return &models.ProjectsSection{}, true
	case "contact":
		return &models.ContactSection{}, true
	case "footer":
		return &models.FooterSection{}, true
	case "settings":
		return &models.SettingsSection{}, true
	default:
		return nil, false
	}
}

func (h *CMSHandler) GetSection(c *fiber.Ctx) error {
	section := c.Params("section")
	if _, ok := newSectionPayload(section); !ok {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid section"})
	}

	database, err := db.GetDatabase(h.cfg.MongoURI)
	if err != nil {
		return c.JSON(fiber.Map{})
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var result bson.M
	err = database.Collection(collectionForSection(section)).FindOne(ctx, bson.M{}).Decode(&result)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.JSON(fiber.Map{})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch section"})
	}

	return c.JSON(result)
}

func (h *CMSHandler) UpsertSection(c *fiber.Ctx) error {
	section := c.Params("section")
	payload, ok := newSectionPayload(section)
	if !ok {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid section"})
	}

	if err := json.Unmarshal(c.Body(), payload); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error":   "Invalid JSON payload",
			"details": err.Error(),
		})
	}

	if err := h.validate.Struct(payload); err != nil {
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

	opts := options.FindOneAndUpdate().
		SetUpsert(true).
		SetReturnDocument(options.After)

	var updated bson.M
	err = database.Collection(collectionForSection(section)).FindOneAndUpdate(
		ctx,
		bson.M{},
		bson.M{"$set": payload},
		opts,
	).Decode(&updated)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to save section"})
	}

	return c.JSON(updated)
}
