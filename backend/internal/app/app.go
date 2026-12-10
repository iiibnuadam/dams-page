package app

import (
	"cv-landing-page-backend/internal/config"
	"cv-landing-page-backend/internal/handlers"
	"cv-landing-page-backend/internal/middleware"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
)

func New(cfg *config.Config) *fiber.App {
	app := fiber.New(fiber.Config{
		AppName:   "CV Landing Page API",
		BodyLimit: 10 * 1024 * 1024, // 10MB for media uploads
	})

	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins:     cfg.CORSOrigins,
		AllowHeaders:     "Origin, Content-Type, Accept, Authorization",
		AllowMethods:     "GET, POST, PUT, DELETE, OPTIONS",
		AllowCredentials: true,
	}))

	authHandler := handlers.NewAuthHandler(cfg)
	cmsHandler := handlers.NewCMSHandler(cfg)
	profileHandler := handlers.NewProfileHandler(cfg)
	mediaHandler := handlers.NewMediaHandler(cfg)
	cvHandler := handlers.NewCVHandler(cfg)

	requireAuth := middleware.RequireAuth(cfg.JWTSecret)

	app.Get("/api/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status":  "ok",
			"service": "cv-landing-page-backend",
		})
	})

	// Auth routes
	auth := app.Group("/api/auth")
	auth.Post("/login", authHandler.Login)
	auth.Post("/logout", authHandler.Logout)
	auth.Get("/me", authHandler.Me)

	// CMS routes
	cms := app.Group("/api/cms")
	cms.Get("/:section", cmsHandler.GetSection)
	cms.Post("/:section", requireAuth, cmsHandler.UpsertSection)

	// Profile routes
	app.Put("/api/profile", requireAuth, profileHandler.UpdateProfile)

	// Media routes (Vercel Blob REST API)
	media := app.Group("/api/media", requireAuth)
	media.Get("/", mediaHandler.List)
	media.Post("/", mediaHandler.Upload)
	media.Delete("/", mediaHandler.Delete)

	// CV Generator routes
	cv := app.Group("/api/cv")
	cv.Get("/templates", cvHandler.Templates)
	cv.Get("/download", cvHandler.Download)
	cv.Post("/generate", cvHandler.Generate)
	cv.Get("/presets", requireAuth, cvHandler.ListPresets)
	cv.Post("/presets", requireAuth, cvHandler.CreatePreset)
	cv.Delete("/presets/:id", requireAuth, cvHandler.DeletePreset)

	return app
}
