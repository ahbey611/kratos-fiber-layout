package enums

import "github.com/gofiber/fiber/v2"

// ResponseCode type
type ResponseCode struct {
	Code       string `json:"code"`
	Message    string `json:"message"`
	HttpStatus int    `json:"http_status"`
	IsSuccess  bool   `json:"is_success"`
}

// String -> code
func (rc ResponseCode) String() string {
	return rc.Code
}

// GetMessage -> message
func (rc ResponseCode) GetMessage() string {
	return rc.Message
}

// GetHttpStatus -> http_status (200, 400, 500, etc.)
func (rc ResponseCode) GetHttpStatus() int {
	return rc.HttpStatus
}

// IsSuccessful -> is_success (true, false)
func (rc ResponseCode) IsSuccessful() bool {
	return rc.IsSuccess
}

// Equals -> equals (true, false)
func (rc ResponseCode) Equals(other ResponseCode) bool {
	return rc.Code == other.Code
}

// Predefined response codes
var (
	SUCCESS = ResponseCode{
		Code:       "SUCCESS",
		Message:    "Request processed successfully",
		HttpStatus: fiber.StatusOK,
		IsSuccess:  true,
	}

	BAD_REQUEST = ResponseCode{
		Code:       "BAD_REQUEST",
		Message:    "Bad request",
		HttpStatus: fiber.StatusBadRequest,
		IsSuccess:  false,
	}

	INVALID_REQUEST_PARAMS = ResponseCode{
		Code:       "INVALID_REQUEST_PARAMS",
		Message:    "Invalid request parameters",
		HttpStatus: fiber.StatusBadRequest,
		IsSuccess:  false,
	}

	INVALID_REQUEST_FORMAT = ResponseCode{
		Code:       "INVALID_REQUEST_FORMAT",
		Message:    "Invalid request format",
		HttpStatus: fiber.StatusBadRequest,
		IsSuccess:  false,
	}

	INTERNAL_SERVER_ERROR = ResponseCode{
		Code:       "INTERNAL_SERVER_ERROR",
		Message:    "Internal server error",
		HttpStatus: fiber.StatusInternalServerError,
		IsSuccess:  false,
	}

	NOT_FOUND = ResponseCode{
		Code:       "NOT_FOUND",
		Message:    "Resource not found",
		HttpStatus: fiber.StatusNotFound,
		IsSuccess:  false,
	}

	BUSINESS_ERROR = ResponseCode{
		Code:       "BUSINESS_ERROR",
		Message:    "Business processing error",
		HttpStatus: fiber.StatusBadRequest,
		IsSuccess:  false,
	}

	UNAUTHORIZED = ResponseCode{
		Code:       "UNAUTHORIZED",
		Message:    "Unauthorized access",
		HttpStatus: fiber.StatusUnauthorized,
		IsSuccess:  false,
	}

	FORBIDDEN = ResponseCode{
		Code:       "FORBIDDEN",
		Message:    "Forbidden access",
		HttpStatus: fiber.StatusForbidden,
		IsSuccess:  false,
	}

	INVALID_UUID_FORMAT = ResponseCode{
		Code:       "INVALID_UUID_FORMAT",
		Message:    "Invalid UUID format",
		HttpStatus: fiber.StatusBadRequest,
		IsSuccess:  false,
	}
)

// GetResponseCodeByCode -> get response code by code
func GetResponseCodeByCode(code string) *ResponseCode {
	switch code {
	case "SUCCESS":
		return &SUCCESS
	case "INVALID_REQUEST_PARAMS":
		return &INVALID_REQUEST_PARAMS
	case "INVALID_REQUEST_FORMAT":
		return &INVALID_REQUEST_FORMAT
	case "INTERNAL_SERVER_ERROR":
		return &INTERNAL_SERVER_ERROR
	case "NOT_FOUND":
		return &NOT_FOUND
	case "BUSINESS_ERROR":
		return &BUSINESS_ERROR
	case "UNAUTHORIZED":
		return &UNAUTHORIZED
	case "FORBIDDEN":
		return &FORBIDDEN
	default:
		return &INTERNAL_SERVER_ERROR
	}
}

// GetAllResponseCodes -> get all response codes
func GetAllResponseCodes() []ResponseCode {
	return []ResponseCode{
		SUCCESS,
		INVALID_REQUEST_PARAMS,
		INVALID_REQUEST_FORMAT,
		INTERNAL_SERVER_ERROR,
		NOT_FOUND,
		BUSINESS_ERROR,
		UNAUTHORIZED,
		FORBIDDEN,
	}
}
