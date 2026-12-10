package handlers

import (
	"context"
	"fmt"
	"strings"
	"time"

	"cv-landing-page-backend/internal/config"
	"cv-landing-page-backend/internal/db"
	"cv-landing-page-backend/internal/models"
	"cv-landing-page-backend/internal/pdf"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type CVHandler struct {
	cfg      *config.Config
	validate *validator.Validate
}

func NewCVHandler(cfg *config.Config) *CVHandler {
	return &CVHandler{
		cfg:      cfg,
		validate: validator.New(),
	}
}

func (h *CVHandler) Templates(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"default":   models.TemplateATSClean,
		"templates": models.AvailableTemplates(),
	})
}

// Download serves the landing-page CV: the preset marked public in the admin, or the full CV if none is.
func (h *CVHandler) Download(c *fiber.Ctx) error {
	var req models.CVGenerateRequest
	if database, err := db.GetDatabase(h.cfg.MongoURI); err == nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		var preset models.CVPreset
		if database.Collection("CvPresets").FindOne(ctx, bson.M{"isPublic": true}).Decode(&preset) == nil {
			req = preset.Config
		}
	}
	if t := c.Query("template"); t != "" {
		req.Template = t
	}
	if req.Template == "" {
		req.Template = models.TemplateATSClean
	}
	req.Lang = c.Query("lang", "en")
	return h.renderAndSend(c, req)
}

func (h *CVHandler) Generate(c *fiber.Ctx) error {
	var req models.CVGenerateRequest
	if len(c.Body()) > 0 {
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
		}
	}
	if req.Template == "" {
		req.Template = models.TemplateATSClean
	}
	if req.Lang == "" {
		req.Lang = "en"
	}
	return h.renderAndSend(c, req)
}

func (h *CVHandler) renderAndSend(c *fiber.Ctx, req models.CVGenerateRequest) error {
	cvData, err := h.buildCVData(req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to load CV data",
			"details": err.Error(),
		})
	}

	pdfBytes, err := pdf.GenerateCV(req.Template, cvData)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error":   "Failed to generate PDF",
			"details": err.Error(),
		})
	}

	safeName := strings.ReplaceAll(strings.TrimSpace(cvData.Name), " ", "_")
	if safeName == "" {
		safeName = "CV"
	}
	filename := fmt.Sprintf("%s_CV_%s_%s.pdf", safeName, req.Template, strings.ToUpper(cvData.Lang))

	c.Set("Content-Type", "application/pdf")
	c.Set("Content-Disposition", fmt.Sprintf(`inline; filename="%s"`, filename))
	c.Set("Cache-Control", "no-store")
	return c.Send(pdfBytes)
}

func (h *CVHandler) buildCVData(req models.CVGenerateRequest) (models.CVData, error) {
	lang := "en"
	if strings.EqualFold(req.Lang, "id") {
		lang = "id"
	}

	sections := models.DefaultCVSections()
	if req.Sections != nil {
		sections = *req.Sections
	}

	database, err := db.GetDatabase(h.cfg.MongoURI)
	if err != nil {
		return models.CVData{}, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()

	var (
		hero    models.HeroSection
		work    models.WorkExperienceSection
		edu     models.EducationAndAwardsSection
		proj    models.ProjectsSection
		contact models.ContactSection
	)

	_ = database.Collection("Hero").FindOne(ctx, bson.M{}).Decode(&hero)
	_ = database.Collection("WorkExperience").FindOne(ctx, bson.M{}).Decode(&work)
	_ = database.Collection("EducationAndAwards").FindOne(ctx, bson.M{}).Decode(&edu)
	_ = database.Collection("Projects").FindOne(ctx, bson.M{}).Decode(&proj)
	_ = database.Collection("Contact").FindOne(ctx, bson.M{}).Decode(&contact)

	pickLoc := func(l models.LocalizedString) string {
		if lang == "id" && strings.TrimSpace(l.ID) != "" {
			return l.ID
		}
		if strings.TrimSpace(l.EN) != "" {
			return l.EN
		}
		return l.ID
	}

	name := pickLoc(hero.Name)
	if name == "" {
		name = "Ibnu Adam"
	}

	headline := strings.TrimSpace(req.HeadlineOverride)
	if headline == "" && len(hero.Tags) > 0 {
		headline = strings.Join(hero.Tags, " | ")
	}

	summary := strings.TrimSpace(req.SummaryOverride)
	if summary == "" {
		summary = pickLoc(hero.Description)
	}

	skills := hero.Skills
	if len(req.SelectedSkills) > 0 {
		skills = req.SelectedSkills
	}

	// Experiences (optional index filter, with EN/ID fallback)
	expIndices := indexSet(req.SelectedExperiences)
	experiences := make([]models.ExperienceLocale, 0, len(work.Experiences))
	for i, item := range work.Experiences {
		if len(expIndices) > 0 && !expIndices[i] {
			continue
		}
		if lang == "id" && strings.TrimSpace(item.ID.Position) != "" {
			experiences = append(experiences, item.ID)
		} else if strings.TrimSpace(item.EN.Position) != "" {
			experiences = append(experiences, item.EN)
		} else if strings.TrimSpace(item.ID.Position) != "" {
			experiences = append(experiences, item.ID)
		}
	}

	// Projects (optional index filter, with EN/ID fallback)
	projIndices := indexSet(req.SelectedProjects)
	projects := make([]models.ProjectLocale, 0, len(proj.Items))
	for i, item := range proj.Items {
		if len(projIndices) > 0 && !projIndices[i] {
			continue
		}
		if lang == "id" && strings.TrimSpace(item.ID.Title) != "" {
			projects = append(projects, item.ID)
		} else if strings.TrimSpace(item.EN.Title) != "" {
			projects = append(projects, item.EN)
		} else if strings.TrimSpace(item.ID.Title) != "" {
			projects = append(projects, item.ID)
		}
	}

	education := make([]models.EducationLocale, 0, len(edu.Education))
	for _, item := range edu.Education {
		if lang == "id" && strings.TrimSpace(item.ID.Institution) != "" {
			education = append(education, item.ID)
		} else if strings.TrimSpace(item.EN.Institution) != "" {
			education = append(education, item.EN)
		} else if strings.TrimSpace(item.ID.Institution) != "" {
			education = append(education, item.ID)
		}
	}

	awards := make([]models.AwardLocale, 0, len(edu.Awards))
	for _, item := range edu.Awards {
		if lang == "id" && strings.TrimSpace(item.ID.Title) != "" {
			awards = append(awards, item.ID)
		} else if strings.TrimSpace(item.EN.Title) != "" {
			awards = append(awards, item.EN)
		} else if strings.TrimSpace(item.ID.Title) != "" {
			awards = append(awards, item.ID)
		}
	}

	orgs := make([]models.OrganizationLocale, 0, len(edu.Organizations))
	for _, item := range edu.Organizations {
		if lang == "id" && strings.TrimSpace(item.ID.Role) != "" {
			orgs = append(orgs, item.ID)
		} else if strings.TrimSpace(item.EN.Role) != "" {
			orgs = append(orgs, item.EN)
		} else if strings.TrimSpace(item.ID.Role) != "" {
			orgs = append(orgs, item.ID)
		}
	}

	location := strings.TrimSpace(req.Location)
	if location == "" {
		location = "Jakarta, Indonesia"
	}

	return models.CVData{
		Name:          name,
		Headline:      headline,
		Summary:       summary,
		Email:         contact.Email,
		Phone:         strings.TrimSpace(req.Phone),
		Location:      location,
		Website:       strings.TrimSpace(req.Website),
		Socials:       contact.Socials,
		Skills:        skills,
		Experiences:   experiences,
		Projects:      projects,
		Education:     education,
		Awards:        awards,
		Organizations: orgs,
		Lang:          lang,
		Sections:      sections,
	}, nil
}

func indexSet(indices []int) map[int]bool {
	if len(indices) == 0 {
		return nil
	}
	m := make(map[int]bool, len(indices))
	for _, idx := range indices {
		m[idx] = true
	}
	return m
}

// --- Presets CRUD (MongoDB collection: CvPresets) ---

func (h *CVHandler) ListPresets(c *fiber.Ctx) error {
	database, err := db.GetDatabase(h.cfg.MongoURI)
	if err != nil {
		return c.JSON([]models.CVPreset{})
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	opts := options.Find().SetSort(bson.D{{Key: "updatedAt", Value: -1}})
	cursor, err := database.Collection("CvPresets").Find(ctx, bson.M{}, opts)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to fetch presets"})
	}
	defer cursor.Close(ctx)

	var presets []models.CVPreset
	if err := cursor.All(ctx, &presets); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to decode presets"})
	}
	if presets == nil {
		presets = []models.CVPreset{}
	}

	return c.JSON(presets)
}

func (h *CVHandler) CreatePreset(c *fiber.Ctx) error {
	var preset models.CVPreset
	if err := c.BodyParser(&preset); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}
	if err := h.validate.Struct(preset); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Validation failed", "details": err.Error()})
	}

	database, err := db.GetDatabase(h.cfg.MongoURI)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Database not configured"})
	}

	now := time.Now()
	preset.ID = primitive.NewObjectID()
	preset.CreatedAt = now
	preset.UpdatedAt = now
	if preset.Config.Template == "" {
		preset.Config.Template = models.TemplateATSClean
	}
	if preset.Config.Lang == "" {
		preset.Config.Lang = "en"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if _, err := database.Collection("CvPresets").InsertOne(ctx, preset); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to save preset"})
	}

	return c.Status(fiber.StatusCreated).JSON(preset)
}

// SetPublicPreset marks one preset as the landing-page download ({"id": ""} clears it).
func (h *CVHandler) SetPublicPreset(c *fiber.Ctx) error {
	var body struct {
		ID string `json:"id"`
	}
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}
	var objID primitive.ObjectID
	if body.ID != "" {
		id, err := primitive.ObjectIDFromHex(body.ID)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid preset ID"})
		}
		objID = id
	}

	database, err := db.GetDatabase(h.cfg.MongoURI)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Database not configured"})
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	coll := database.Collection("CvPresets")
	if body.ID != "" {
		res, err := coll.UpdateOne(ctx, bson.M{"_id": objID}, bson.M{"$set": bson.M{"isPublic": true}})
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to update preset"})
		}
		if res.MatchedCount == 0 {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Preset not found"})
		}
	}
	// ponytail: two writes without a transaction; a crash between them leaves two public presets and FindOne picks one.
	if _, err := coll.UpdateMany(ctx, bson.M{"_id": bson.M{"$ne": objID}}, bson.M{"$set": bson.M{"isPublic": false}}); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to update presets"})
	}
	return c.JSON(fiber.Map{"success": true, "id": body.ID})
}

func (h *CVHandler) DeletePreset(c *fiber.Ctx) error {
	idHex := c.Params("id")
	if idHex == "" {
		idHex = c.Query("id")
	}
	objID, err := primitive.ObjectIDFromHex(idHex)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid preset ID"})
	}

	database, err := db.GetDatabase(h.cfg.MongoURI)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Database not configured"})
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	res, err := database.Collection("CvPresets").DeleteOne(ctx, bson.M{"_id": objID})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to delete preset"})
	}
	if res.DeletedCount == 0 {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "Preset not found"})
	}

	return c.JSON(fiber.Map{"success": true})
}
