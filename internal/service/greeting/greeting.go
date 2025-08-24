package service

import (
	biz "github.com/ahbey611/kratos-fiber-layout/internal/biz/greeting"
	dto "github.com/ahbey611/kratos-fiber-layout/internal/dto/greeting"
	"github.com/ahbey611/kratos-fiber-layout/pkg/enums"
	"github.com/ahbey611/kratos-fiber-layout/pkg/logger"
	"github.com/ahbey611/kratos-fiber-layout/pkg/response"
	"github.com/ahbey611/kratos-fiber-layout/pkg/validation"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type GreetingService struct {
	au     *biz.GreetingUseCase
	logger *logger.ModuleLogger
}

func NewGreetingService(au *biz.GreetingUseCase, logger *logger.LoggerManager) *GreetingService {
	return &GreetingService{au: au, logger: logger.GetLogger("greeting")}
}

func (s *GreetingService) CreateGreeting(ctx *fiber.Ctx) error {

	var request dto.CreateGreetingRequest

	// use the validation.MustBindAndValidate to bind and validate the request
	if err := validation.MustBindAndValidate(ctx, &request); err != nil {
		return err
	}

	greetingVo, err := s.au.CreateGreeting(ctx, request.Message)
	if err != nil {
		return response.ErrorWithEnum(ctx, enums.CREATE_GREETING_FAILED)
	}

	greetingDto := dto.ConvertToGreetingDto(greetingVo)

	return response.SuccessWithEnum(ctx, enums.CREATE_GREETING_SUCCESS, greetingDto)
}

func (s *GreetingService) GetGreetingById(ctx *fiber.Ctx) error {

	uuid, err := uuid.Parse(ctx.Params("id"))
	if err != nil {
		return response.ErrorWithEnum(ctx, enums.INVALID_UUID_FORMAT)
	}

	greetingVo, err := s.au.GetGreeting(ctx, uuid)
	if err != nil {
		return err
	}

	if greetingVo == nil {
		return err
	}

	greetingDto := dto.ConvertToGreetingDto(greetingVo)

	return response.SuccessWithEnum(ctx, enums.GET_GREETING_SUCCESS, greetingDto)
}

func (s *GreetingService) GetAllGreetings(ctx *fiber.Ctx) error {
	greetings, err := s.au.GetAllGreetings(ctx)
	if err != nil {
		return response.ErrorWithEnum(ctx, enums.GET_ALL_GREETINGS_FAILED)
	}

	greetingsDto := dto.ConvertToGreetingDtoList(greetings)

	return response.SuccessWithEnum(ctx, enums.GET_ALL_GREETINGS_SUCCESS, greetingsDto)
}

func (s *GreetingService) UpdateGreeting(ctx *fiber.Ctx) error {
	uuid, err := uuid.Parse(ctx.Params("id"))
	if err != nil {
		return response.ErrorWithEnum(ctx, enums.INVALID_UUID_FORMAT)
	}

	var request dto.UpdateGreetingRequest
	request.Id = uuid.String()

	if err = validation.MustBindAndValidate(ctx, &request); err != nil {
		return err
	}

	greetingVo, err := s.au.UpdateGreeting(ctx, &request)
	if err != nil {
		return response.ErrorWithEnum(ctx, enums.UPDATE_GREETING_FAILED)
	}

	if greetingVo == nil {
		return response.ErrorWithEnum(ctx, enums.UPDATE_GREETING_FAILED)
	}

	greetingDto := dto.ConvertToGreetingDto(greetingVo)

	return response.SuccessWithEnum(ctx, enums.UPDATE_GREETING_SUCCESS, greetingDto)
}

func (s *GreetingService) DeleteGreeting(ctx *fiber.Ctx) error {
	uuid, err := uuid.Parse(ctx.Params("id"))
	if err != nil {
		return response.ErrorWithEnum(ctx, enums.INVALID_UUID_FORMAT)
	}

	if err := s.au.DeleteGreeting(ctx, uuid); err != nil {
		return response.ErrorWithEnum(ctx, enums.DELETE_GREETING_FAILED)
	}

	return response.SuccessWithEnum(ctx, enums.DELETE_GREETING_SUCCESS, nil)
}
