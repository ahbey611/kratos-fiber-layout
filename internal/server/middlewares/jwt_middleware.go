package middlewares

import (
	"strings"

	"github.com/ahbey611/kratos-fiber-layout/pkg/enums"
	"github.com/ahbey611/kratos-fiber-layout/pkg/response"
	"github.com/gofiber/fiber/v2"
)

func JwtMiddleware(c *fiber.Ctx) error {

	token := c.Get("Authorization")

	if token == "" {
		return response.ErrorWithEnum(c, enums.UNAUTHORIZED)
	}

	token = strings.Replace(token, "Bearer ", "", 1)

	if token == "" {
		return response.ErrorWithEnum(c, enums.UNAUTHORIZED)
	}

	if token != "123456" {
		return response.ErrorWithEnum(c, enums.UNAUTHORIZED)
	}

	return c.Next()
}
