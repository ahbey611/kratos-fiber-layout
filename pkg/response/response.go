package response

import (
	"github.com/ahbey611/kratos-fiber-layout/pkg/datetime"
	"github.com/ahbey611/kratos-fiber-layout/pkg/enums"
	"github.com/ahbey611/kratos-fiber-layout/pkg/utils"
	"github.com/gofiber/fiber/v2"
)

type Response struct {
	Message   string      `json:"message"`
	Code      string      `json:"code"`
	Success   bool        `json:"success"`
	Status    int         `json:"status"`
	Data      interface{} `json:"data"`
	RequestId string      `json:"request_id"`
	Timestamp string      `json:"timestamp"`
}

// unified response template
func template(ctx *fiber.Ctx, isSuccess bool, httpCode int, bizCode string, message string, data interface{}) error {
	response := Response{
		Message:   message,
		Code:      bizCode,
		Success:   isSuccess,
		Status:    httpCode,
		Data:      data,
		RequestId: utils.GetRequestID(ctx),
		Timestamp: datetime.NowString(),
	}
	return ctx.Status(httpCode).
		JSON(response)
}

// default success response
func Success(ctx *fiber.Ctx, data interface{}) error {
	responseCode := enums.SUCCESS
	return template(ctx, responseCode.IsSuccessful(), responseCode.GetHttpStatus(), responseCode.String(), responseCode.GetMessage(), data)
}

// success with enum
func SuccessWithEnum(ctx *fiber.Ctx, responseCode enums.ResponseCode, data interface{}) error {
	return template(ctx, responseCode.IsSuccessful(), responseCode.GetHttpStatus(), responseCode.String(), responseCode.GetMessage(), data)
}

// use enum but custom message
func SuccessWithMessage(ctx *fiber.Ctx, message string, data interface{}) error {
	responseCode := enums.SUCCESS
	return template(ctx, responseCode.IsSuccessful(), responseCode.GetHttpStatus(), responseCode.String(), message, data)
}

// use enum and custom message
func SuccessWithEnumMessage(ctx *fiber.Ctx, responseCode enums.ResponseCode, message string, data interface{}) error {
	return template(ctx, responseCode.IsSuccessful(), responseCode.GetHttpStatus(), responseCode.String(), message, data)
}

// custom success response
func SuccessCustom(ctx *fiber.Ctx, bizCode string, message string, data interface{}) error {
	return template(ctx, true, fiber.StatusOK, bizCode, message, data)
}

// default error response
func Error(ctx *fiber.Ctx) error {
	responseCode := enums.INTERNAL_SERVER_ERROR
	return template(ctx, responseCode.IsSuccessful(), responseCode.GetHttpStatus(), responseCode.String(), responseCode.GetMessage(), nil)
}

// error with enum
func ErrorWithEnum(ctx *fiber.Ctx, responseCode enums.ResponseCode) error {
	return template(ctx, responseCode.IsSuccessful(), responseCode.GetHttpStatus(), responseCode.String(), responseCode.GetMessage(), nil)
}

// error with enum and custom message
func ErrorWithEnumMessage(ctx *fiber.Ctx, responseCode enums.ResponseCode, message string) error {
	return template(ctx, responseCode.IsSuccessful(), responseCode.GetHttpStatus(), responseCode.String(), message, nil)
}

// custom error response
func ErrorCustom(ctx *fiber.Ctx, httpCode int, bizCode string, message string) error {
	return template(ctx, false, httpCode, bizCode, message, nil)
}

// default bad request
func BadRequest(ctx *fiber.Ctx) error {
	responseCode := enums.BAD_REQUEST
	return template(ctx, responseCode.IsSuccessful(), responseCode.GetHttpStatus(), responseCode.String(), responseCode.GetMessage(), nil)
}

// bad request with custom message
func BadRequestWithMessage(ctx *fiber.Ctx, message string) error {
	responseCode := enums.BAD_REQUEST
	return template(ctx, responseCode.IsSuccessful(), responseCode.GetHttpStatus(), responseCode.String(), message, nil)
}

// default invalid request params
func InvalidRequestParams(ctx *fiber.Ctx) error {
	responseCode := enums.INVALID_REQUEST_PARAMS
	return template(ctx, responseCode.IsSuccessful(), responseCode.GetHttpStatus(), responseCode.String(), responseCode.GetMessage(), nil)
}

// invalid request params with custom message
func InvalidRequestParamsWithMessage(ctx *fiber.Ctx, message string) error {
	responseCode := enums.INVALID_REQUEST_PARAMS
	return template(ctx, responseCode.IsSuccessful(), responseCode.GetHttpStatus(), responseCode.String(), message, nil)
}

// default invalid request format
func InvalidRequestFormat(ctx *fiber.Ctx) error {
	responseCode := enums.INVALID_REQUEST_FORMAT
	return template(ctx, responseCode.IsSuccessful(), responseCode.GetHttpStatus(), responseCode.String(), responseCode.GetMessage(), nil)
}

// invalid request format with custom message
func InvalidRequestFormatWithMessage(ctx *fiber.Ctx, message string) error {
	responseCode := enums.INVALID_REQUEST_FORMAT
	return template(ctx, responseCode.IsSuccessful(), responseCode.GetHttpStatus(), responseCode.String(), message, nil)
}

// default not found
func NotFound(ctx *fiber.Ctx) error {
	responseCode := enums.NOT_FOUND
	return template(ctx, responseCode.IsSuccessful(), responseCode.GetHttpStatus(), responseCode.String(), responseCode.GetMessage(), nil)
}

// not found with custom message
func NotFoundWithMessage(ctx *fiber.Ctx, message string) error {
	responseCode := enums.NOT_FOUND
	return template(ctx, responseCode.IsSuccessful(), responseCode.GetHttpStatus(), responseCode.String(), message, nil)
}
