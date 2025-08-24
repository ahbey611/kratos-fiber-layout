package utils

import "github.com/gofiber/fiber/v2"

func GetRequestID(ctx *fiber.Ctx) string {
	requestID := ctx.Locals("requestid")
	if requestID == nil {
		requestID = ""
	}
	return requestID.(string)
}
