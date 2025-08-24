package validation

import (
	"fmt"
	"github.com/ahbey611/kratos-fiber-layout/pkg/response"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

// global validator instance
var Validate = validator.New()

// Validator interface
type Validator interface {
	Validate(ctx *fiber.Ctx) error
}

// FormatError format validation error
func FormatError(ctx *fiber.Ctx, err error, customErrorMsg map[string]string) error {
	if err == nil {
		return nil
	}

	if validationErrors, ok := err.(validator.ValidationErrors); ok {
		for _, e := range validationErrors {
			fieldTag := fmt.Sprintf("%s.%s", e.Field(), e.Tag())
			if msg, exists := customErrorMsg[fieldTag]; exists {
				return response.InvalidRequestParamsWithMessage(ctx, msg)
			}
		}
	}

	// if not found custom error message, return default error message
	return response.InvalidRequestParams(ctx)
}

// BindAndValidate bind and validate request
// support JSON and form-data
func bindAndValidate(ctx *fiber.Ctx, request Validator) error {
	// Fiber's BodyParser will parse JSON and form-data
	if err := ctx.BodyParser(request); err != nil {
		return response.InvalidRequestFormatWithMessage(ctx, err.Error())
	}

	// call validate method
	if err := request.Validate(ctx); err != nil {
		return err
	}

	return nil
}

// MustBindAndValidate bind and validate request, if error, return error response
// similar to Gin's ShouldBind, but handle response directly when error occurs
func MustBindAndValidate(ctx *fiber.Ctx, request Validator) error {
	if err := bindAndValidate(ctx, request); err != nil {
		return err
	}
	return nil
}
