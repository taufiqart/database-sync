package main

import (
	"log"
	"time"

	apperrors "database-sync/internal/errors"
	"database-sync/internal/auth"
	"database-sync/internal/config"
	"database-sync/internal/handler"
	"database-sync/internal/model"
	"database-sync/internal/scheduler"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

func main() {
	cfg := config.Load()

	db, err := gorm.Open(sqlite.Open(cfg.DSN()), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Warn),
	})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	if err := model.AutoMigrate(db); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	app := fiber.New(fiber.Config{
		AppName: "Database Sync Scheduler API",
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			msg := err.Error()

			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
				msg = e.Message
			} else if appErr, ok := err.(*apperrors.AppError); ok {
				code = appErr.Code
				msg = appErr.Message
			}

			c.Set(fiber.HeaderContentType, fiber.MIMETextPlainCharsetUTF8)
			return c.Status(code).SendString(msg)
		},
	})

	app.Use(recover.New())
	app.Use(limiter.New(limiter.Config{
		Max:        100,
		Expiration: 1 * time.Minute,
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"code":    429,
				"message": "too many requests",
			})
		},
	}))
	app.Use(cors.New(cors.Config{
		AllowOrigins: cfg.CORSOrigins,
		AllowHeaders: "Origin, Content-Type, Accept, Authorization",
		AllowMethods: "GET, POST, PUT, PATCH, DELETE, OPTIONS",
	}))
	app.Use(logger.New())

	// handlers
	authHandler := handler.NewAuthHandler(db, cfg)
	userHandler := handler.NewUserHandler(db)

	// SSE broker
	sseBroker := handler.NewSSEBroker()
	sseBroker.Start()

	// dashboard
	dashboardHandler := handler.NewDashboardHandler(db)
	sseHandler := handler.NewSSEHandler(sseBroker)

	// health
	app.Get("/healthz", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	// auth routes (public)
	app.Post("/api/auth/register", authHandler.Register)
	app.Post("/api/auth/login", authHandler.Login)

	// protected routes
	protected := app.Group("/api", auth.AuthRequired(db))
	protected.Post("/api/auth/logout", authHandler.Logout)
	protected.Post("/api/auth/refresh", authHandler.Refresh)
	protected.Post("/api/auth/sse-token", authHandler.SSEToken)

	// dashboard & sse (protected)
	protected.Get("/dashboard/stats", dashboardHandler.GetStats)
	protected.Get("/events", sseHandler.Stream)

	// connection routes (protected)
	connHandler := handler.NewConnectionHandler(db, cfg)
	protected.Get("/connections", connHandler.ListConnections)
	protected.Post("/connections", connHandler.CreateConnection)
	protected.Get("/connections/test", connHandler.TestConnectionBody)
	protected.Post("/connections/test", connHandler.TestConnectionBody)
	protected.Get("/connections/:id", connHandler.GetConnection)
	protected.Put("/connections/:id", connHandler.UpdateConnection)
	protected.Delete("/connections/:id", connHandler.DeleteConnection)
	protected.Post("/connections/:id/test", connHandler.TestSavedConnection)
	protected.Get("/connections/:id/tables", connHandler.ListTables)
	protected.Get("/connections/:id/tables/:table/columns", connHandler.ListTableColumns)

	// admin-only user management
	admin := protected.Group("/users", auth.RequireRole("admin"))
	// admin-only settings
	settingHandler := handler.NewSettingHandler(db)
	admin.Get("/settings", settingHandler.GetSettings)
	admin.Post("/settings", settingHandler.SaveSettings)

	// admin-only user management
	admin.Get("/", userHandler.ListUsers)
	admin.Get("/:id", userHandler.GetUser)
	admin.Post("/", userHandler.CreateUser)
	admin.Put("/:id", userHandler.UpdateUser)
	admin.Delete("/:id", userHandler.DeleteUser)

	// scheduler engine
	sched := scheduler.NewScheduler(db, cfg)
	if err := sched.Start(); err != nil {
		log.Fatalf("Failed to start scheduler: %v", err)
	}
	defer sched.Stop()

	// sync job routes (protected)
	jobHandler := handler.NewJobHandler(db, sched)
	execHandler := handler.NewExecutionHandler(db)

	// POST /api/jobs/schedule-preview must be defined before /api/jobs/:id
	protected.Post("/jobs/schedule-preview", jobHandler.SchedulePreview)
	protected.Get("/jobs", jobHandler.List)
	protected.Post("/jobs", jobHandler.Create)
	protected.Get("/jobs/:id", jobHandler.GetByID)
	protected.Put("/jobs/:id", jobHandler.Update)
	protected.Delete("/jobs/:id", jobHandler.Delete)
	protected.Patch("/jobs/:id/toggle", jobHandler.Toggle)
	protected.Post("/jobs/:id/clone", jobHandler.Clone)
	protected.Post("/jobs/:id/run-now", jobHandler.RunNow)
	protected.Get("/jobs/:id/next-runs", jobHandler.NextRuns)
	protected.Get("/jobs/:id/executions", execHandler.ListByJob)
	protected.Get("/executions", execHandler.ListAll)
	protected.Get("/executions/:id", execHandler.GetByID)
	protected.Post("/executions/:id/cancel", execHandler.Cancel)

	log.Printf("Server starting on port %s", cfg.ServerPort)
	if err := app.Listen(":" + cfg.ServerPort); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
