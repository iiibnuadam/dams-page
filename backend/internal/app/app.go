package app

import (
	"context"
	"fmt"
	"time"

	"cv-landing-page-backend/internal/config"
	"cv-landing-page-backend/internal/db"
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

	statusPage := func(c *fiber.Ctx) error {
		dbStatus := "Connected"
		dbOk := true
		if cfg.MongoURI == "" {
			dbStatus = "Not configured"
			dbOk = false
		} else if database, err := db.GetDatabase(cfg.MongoURI); err != nil {
			dbStatus = "Unavailable"
			dbOk = false
		} else {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			if err := database.Client().Ping(ctx, nil); err != nil {
				dbStatus = "Ping failed"
				dbOk = false
			}
		}

		dbBadgeColor := "#10B981"
		if !dbOk {
			dbBadgeColor = "#F59E0B"
		}

		nowUTC := time.Now().UTC().Format("2006-01-02 15:04:05 UTC")
		html := fmt.Sprintf(`<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>CV Landing Page API</title>
  <style>
    * { box-sizing: border-box; margin: 0; padding: 0; }
    body {
      min-height: 100dvh;
      background: #09090B;
      color: #FAFAFA;
      font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Inter, Roboto, sans-serif;
      display: flex;
      align-items: center;
      justify-content: center;
      padding: 20px;
      line-height: 1.5;
    }
    .card {
      width: 100%%;
      max-width: 560px;
      background: #121212;
      border: 1px solid #27272A;
      border-radius: 12px;
      padding: 28px;
    }
    .status-row {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 12px;
      flex-wrap: wrap;
      margin-bottom: 18px;
    }
    .badge {
      display: inline-flex;
      align-items: center;
      gap: 8px;
      padding: 5px 10px;
      border-radius: 6px;
      background: #1C1C1C;
      border: 1px solid #27272A;
      font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
      font-size: 12px;
      color: #FAFAFA;
    }
    .dot {
      width: 8px;
      height: 8px;
      border-radius: 999px;
      background: #10B981;
      display: inline-block;
    }
    h1 {
      font-size: 22px;
      font-weight: 700;
      letter-spacing: -0.02em;
      margin-bottom: 6px;
    }
    .subtitle {
      font-size: 14px;
      color: #A3A3A3;
      margin-bottom: 22px;
    }
    .meta {
      display: grid;
      grid-template-columns: repeat(2, minmax(0, 1fr));
      gap: 10px;
      margin-bottom: 22px;
    }
    .meta-box {
      background: #1C1C1C;
      border: 1px solid #27272A;
      border-radius: 8px;
      padding: 12px;
    }
    .meta-label {
      font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
      font-size: 11px;
      color: #A3A3A3;
      text-transform: uppercase;
      margin-bottom: 4px;
    }
    .meta-val {
      font-size: 13px;
      font-weight: 600;
      color: #FAFAFA;
      display: flex;
      align-items: center;
      gap: 6px;
    }
    .endpoints-title {
      font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
      font-size: 11px;
      color: #A3A3A3;
      text-transform: uppercase;
      margin-bottom: 10px;
    }
    .endpoints {
      display: flex;
      flex-direction: column;
      gap: 8px;
    }
    a.ep {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 12px;
      min-height: 44px;
      padding: 10px 14px;
      border-radius: 8px;
      background: #09090B;
      border: 1px solid #27272A;
      color: #FAFAFA;
      text-decoration: none;
      font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
      font-size: 13px;
      transition: border-color 0.15s ease, background 0.15s ease;
    }
    a.ep:hover, a.ep:focus-visible {
      border-color: #10B981;
      background: #1C1C1C;
      outline: none;
    }
    .method {
      color: #10B981;
      font-weight: 600;
      margin-right: 8px;
    }
    .desc {
      color: #A3A3A3;
      font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
      font-size: 12px;
    }
    .footer {
      margin-top: 20px;
      padding-top: 14px;
      border-top: 1px solid #27272A;
      display: flex;
      justify-content: space-between;
      gap: 8px;
      flex-wrap: wrap;
      font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
      font-size: 11px;
      color: #A3A3A3;
    }
    @media (max-width: 480px) {
      .card { padding: 20px; }
      .meta { grid-template-columns: 1fr; }
      a.ep { flex-direction: column; align-items: flex-start; gap: 4px; }
    }
  </style>
</head>
<body>
  <main class="card">
    <div class="status-row">
      <div class="badge"><span class="dot"></span>API Active</div>
      <span class="badge">Go Fiber</span>
    </div>
    <h1>CV Landing Page API</h1>
    <p class="subtitle">Backend service for portfolio CMS content, authentication, media storage, and multi-template PDF CV generation.</p>

    <div class="meta">
      <div class="meta-box">
        <div class="meta-label">Database</div>
        <div class="meta-val">
          <span class="dot" style="background:%s;"></span>
          <span>%s</span>
        </div>
      </div>
      <div class="meta-box">
        <div class="meta-label">PDF Templates</div>
        <div class="meta-val">3 available (ATS default)</div>
      </div>
    </div>

    <div class="endpoints-title">Public Endpoints</div>
    <nav class="endpoints" aria-label="Public API endpoints">
      <a class="ep" href="/api/health">
        <span><span class="method">GET</span>/api/health</span>
        <span class="desc">Health JSON</span>
      </a>
      <a class="ep" href="/api/cv/templates">
        <span><span class="method">GET</span>/api/cv/templates</span>
        <span class="desc">CV templates</span>
      </a>
      <a class="ep" href="/api/cv/download?template=ats-clean&amp;lang=en">
        <span><span class="method">GET</span>/api/cv/download</span>
        <span class="desc">Download ATS PDF</span>
      </a>
      <a class="ep" href="/api/cms/hero">
        <span><span class="method">GET</span>/api/cms/hero</span>
        <span class="desc">CMS hero data</span>
      </a>
    </nav>

    <div class="footer">
      <span>cv-landing-page-backend</span>
      <span>%s</span>
    </div>
  </main>
</body>
</html>`, dbBadgeColor, dbStatus, nowUTC)

		c.Set("Content-Type", "text/html; charset=utf-8")
		return c.SendString(html)
	}

	app.Get("/", statusPage)
	app.Get("/api/index", statusPage)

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
	cv.Post("/presets/public", requireAuth, cvHandler.SetPublicPreset)
	cv.Delete("/presets", requireAuth, cvHandler.DeletePreset)
	cv.Delete("/presets/:id", requireAuth, cvHandler.DeletePreset)

	return app
}
