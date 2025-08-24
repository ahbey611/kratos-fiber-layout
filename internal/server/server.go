package server

import (
	"time"

	"github.com/ahbey611/kratos-fiber-layout/internal/server/routers"
	service "github.com/ahbey611/kratos-fiber-layout/internal/service/greeting"
	"github.com/ahbey611/kratos-fiber-layout/pkg/config"
	customLogger "github.com/ahbey611/kratos-fiber-layout/pkg/logger"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"
	"github.com/google/wire"
)

var ProviderSet = wire.NewSet(NewHttpServer)

func NewHttpServer(serverCfg *config.ServerConfig, greetingService *service.GreetingService, manager *customLogger.LoggerManager) *fiber.App {
	// Get server logger
	serverLogger := customLogger.GetLogger(manager, "server")

	app := fiber.New(fiber.Config{
		ReadTimeout:  serverCfg.ReadTimeout,
		WriteTimeout: serverCfg.WriteTimeout,
		IdleTimeout:  serverCfg.IdleTimeout,
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
			}

			// Log error with request context
			requestID := c.Locals("requestid")

			serverLogger.WithFields(map[string]interface{}{
				"request_id": requestID,
				"method":     c.Method(),
				"path":       c.Path(),
				"status":     code,
			}).Errorf("Request error: %v", err)

			return c.Status(code).JSON(fiber.Map{
				/* "error": fiber.Map{
					"code":    code,
					"message": err.Error(),
				}, */
				"code":       code,
				"message":    err.Error(),
				"request_id": requestID,
				"data":       nil,
				"success":    false,
				"timestamp":  time.Now().Format(time.RFC3339),
			})
		},
	})

	app.Use(requestid.New())

	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,HEAD,PUT,DELETE,PATCH,OPTIONS",
		AllowHeaders: "Origin,Content-Type,Accept,Authorization",
	}))

	app.Use(recover.New())

	// Custom logger middleware using our logger system
	app.Use(func(c *fiber.Ctx) error {
		start := time.Now()

		// Process request
		err := c.Next()

		// Log request completion
		requestID := c.Locals("requestid")
		latency := time.Since(start)

		logEntry := serverLogger.WithFields(map[string]interface{}{
			"request_id": requestID,
			"method":     c.Method(),
			"path":       c.Path(),
			"status":     c.Response().StatusCode(),
			"latency":    latency.String(),
			"ip":         c.IP(),
			"user_agent": c.Get("User-Agent"),
		})

		if err != nil {
			logEntry.Errorf("Request completed with error: %v", err)
		} else {
			logEntry.Info("Request completed")
		}

		return err
	})

	apiV1 := app.Group("/api/v1")

	apiV1.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"message": "Kratos Fiber Layout API v1.0",
			"status":  "running",
		})
	})

	routers.GreetingRouter(app, greetingService)

	return app
}
