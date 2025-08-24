package enums

import "github.com/gofiber/fiber/v2"

var (
	GET_GREETING_SUCCESS = ResponseCode{
		Code:       "GET_GREETING_SUCCESS",
		Message:    "Get greeting successfully",
		HttpStatus: fiber.StatusOK,
		IsSuccess:  true,
	}

	GET_ALL_GREETINGS_SUCCESS = ResponseCode{
		Code:       "GET_ALL_GREETINGS_SUCCESS",
		Message:    "Get all greetings successfully",
		HttpStatus: fiber.StatusOK,
		IsSuccess:  true,
	}

	GET_GREETING_FAILED = ResponseCode{
		Code:       "GET_GREETING_FAILED",
		Message:    "Get greeting failed",
		HttpStatus: fiber.StatusInternalServerError,
		IsSuccess:  false,
	}

	GET_ALL_GREETINGS_FAILED = ResponseCode{
		Code:       "GET_ALL_GREETINGS_FAILED",
		Message:    "Get all greetings failed",
		HttpStatus: fiber.StatusInternalServerError,
		IsSuccess:  false,
	}

	CREATE_GREETING_SUCCESS = ResponseCode{
		Code:       "CREATE_GREETING_SUCCESS",
		Message:    "Create greeting successfully",
		HttpStatus: fiber.StatusOK,
		IsSuccess:  true,
	}

	CREATE_GREETING_FAILED = ResponseCode{
		Code:       "CREATE_GREETING_FAILED",
		Message:    "Create greeting failed",
		HttpStatus: fiber.StatusInternalServerError,
		IsSuccess:  false,
	}

	UPDATE_GREETING_FAILED = ResponseCode{
		Code:       "UPDATE_GREETING_FAILED",
		Message:    "Update greeting failed",
		HttpStatus: fiber.StatusInternalServerError,
		IsSuccess:  false,
	}

	UPDATE_GREETING_SUCCESS = ResponseCode{
		Code:       "UPDATE_GREETING_SUCCESS",
		Message:    "Update greeting successfully",
		HttpStatus: fiber.StatusOK,
		IsSuccess:  true,
	}

	GREETING_NOT_FOUND = ResponseCode{
		Code:       "GREETING_NOT_FOUND",
		Message:    "Greeting not found",
		HttpStatus: fiber.StatusNotFound,
		IsSuccess:  false,
	}

	UPDATE_GREETING_NOT_FOUND = ResponseCode{
		Code:       "UPDATE_GREETING_NOT_FOUND",
		Message:    "Update greeting not found",
		HttpStatus: fiber.StatusNotFound,
		IsSuccess:  false,
	}

	DELETE_GREETING_SUCCESS = ResponseCode{
		Code:       "DELETE_GREETING_SUCCESS",
		Message:    "Delete greeting successfully",
		HttpStatus: fiber.StatusOK,
		IsSuccess:  true,
	}

	DELETE_GREETING_NOT_FOUND = ResponseCode{
		Code:       "DELETE_GREETING_NOT_FOUND",
		Message:    "Delete greeting not found",
		HttpStatus: fiber.StatusNotFound,
		IsSuccess:  false,
	}

	DELETE_GREETING_FAILED = ResponseCode{
		Code:       "DELETE_GREETING_FAILED",
		Message:    "Delete greeting failed",
		HttpStatus: fiber.StatusInternalServerError,
		IsSuccess:  false,
	}
)
