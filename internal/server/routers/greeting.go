package routers

import (
	"github.com/ahbey611/kratos-fiber-layout/internal/server/middlewares"
	service "github.com/ahbey611/kratos-fiber-layout/internal/service/greeting"
	"github.com/gofiber/fiber/v2"
)

func GreetingRouter(app *fiber.App, greetingService *service.GreetingService) {

	apiV1 := app.Group("/api/v1")
	greetingV1 := apiV1.Group("/greeting")

	greetingV1.Use(middlewares.JwtMiddleware)

	greetingV1.Post("/", greetingService.CreateGreeting)
	greetingV1.Get("/:id", greetingService.GetGreetingById)
	greetingV1.Get("/", greetingService.GetAllGreetings)
	greetingV1.Put("/:id", greetingService.UpdateGreeting)
	greetingV1.Delete("/:id", greetingService.DeleteGreeting)
}
