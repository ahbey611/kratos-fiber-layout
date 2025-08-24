package greeting

import (
	"github.com/ahbey611/kratos-fiber-layout/pkg/validation"
	"github.com/gofiber/fiber/v2"
)

// Error messages mapping
var greetingErrorMsg = map[string]string{
	"Message.required": "message is required",
	"Message.min":      "message must be at least 1 characters long",
	"Message.max":      "message must be at most 100 characters long",
	"Id.required":      "id is required",
}

// CreateGreetingRequest create greeting request struct
type CreateGreetingRequest struct {
	Message string `json:"message" form:"message" validate:"required,min=2,max=4"`
}

// Validate validate request data
func (r *CreateGreetingRequest) Validate(ctx *fiber.Ctx) error {
	return validation.FormatError(ctx, validation.Validate.Struct(r), greetingErrorMsg)
}

// UpdateGreetingRequest update greeting request struct (for future extension)
type UpdateGreetingRequest struct {
	Id      string `json:"id" form:"id" validate:"required"`
	Message string `json:"message" form:"message" validate:"omitempty,min=1,max=100"`
}

// Validate validate request data
func (r *UpdateGreetingRequest) Validate(ctx *fiber.Ctx) error {
	return validation.FormatError(ctx, validation.Validate.Struct(r), greetingErrorMsg)
}
