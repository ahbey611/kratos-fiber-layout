package biz

import (
	"context"
	"errors"

	"github.com/ahbey611/kratos-fiber-layout/internal/domain/entity/ent"
	dto "github.com/ahbey611/kratos-fiber-layout/internal/dto/greeting"
	vo "github.com/ahbey611/kratos-fiber-layout/internal/vo/greeting"
	"github.com/ahbey611/kratos-fiber-layout/pkg/enums"
	"github.com/ahbey611/kratos-fiber-layout/pkg/logger"
	"github.com/ahbey611/kratos-fiber-layout/pkg/response"
	"github.com/go-redis/redis/v8"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type GreetingUseCase struct {
	pgClient *ent.Client
	redisCli redis.Cmdable
	repo     GreetingRepo
	logger   *logger.ModuleLogger
}

func NewGreetingUseCase(pgClient *ent.Client, redisCli redis.Cmdable, repo GreetingRepo, loggerManager *logger.LoggerManager) *GreetingUseCase {
	return &GreetingUseCase{
		pgClient: pgClient,
		redisCli: redisCli,
		repo:     repo,
		logger:   loggerManager.GetLogger("greeting"),
	}
}

type GreetingRepo interface {
	Create(ctx context.Context, message string) (*ent.Greeting, error)
	GetById(ctx context.Context, id uuid.UUID) (*ent.Greeting, error)
	GetAll(ctx context.Context) ([]*ent.Greeting, error)
	UpdateMessageById(ctx context.Context, id uuid.UUID, message string) (*ent.Greeting, error)
	DeleteById(ctx context.Context, id uuid.UUID) error
}

func (au *GreetingUseCase) CreateGreeting(ctx *fiber.Ctx, message string) (*vo.GreetingVo, error) {

	greeting, err := au.repo.Create(ctx.Context(), message)
	if err != nil {
		au.logger.WithAll(ctx, map[string]interface{}{
			"message": message,
			"error":   err.Error(),
		}).Error("Failed to create greeting in repository")
		return nil, err
	}

	au.logger.WithAll(ctx, map[string]interface{}{
		"greeting_id": greeting.ID.String(),
	}).Info("Successfully created greeting")

	return vo.ConvertToGreetingVo(greeting), nil
}

func (au *GreetingUseCase) GetGreeting(ctx *fiber.Ctx, id uuid.UUID) (*vo.GreetingVo, error) {

	au.logger.WithAll(ctx, map[string]interface{}{
		"greeting_id": id.String(),
	}).Info("GetGreeting use case called")

	greeting, err := au.repo.GetById(ctx.Context(), id)
	if err != nil {
		if ent.IsNotFound(err) {
			au.logger.WithAll(ctx, map[string]interface{}{
				"greeting_id": id.String(),
			}).Error("Greeting not found")
			return nil, response.ErrorWithEnum(ctx, enums.GREETING_NOT_FOUND)
		}
		au.logger.WithAll(ctx, map[string]interface{}{
			"greeting_id": id.String(),
			"error":       err.Error(),
		}).Error("Failed to get greeting from repository")
		return nil, err
	}

	au.logger.WithAll(ctx, map[string]interface{}{
		"greeting_id": id.String(),
		"message":     greeting.Message,
	}).Info("Successfully retrieved greeting")

	return vo.ConvertToGreetingVo(greeting), nil
}

func (au *GreetingUseCase) GetAllGreetings(ctx *fiber.Ctx) ([]*vo.GreetingVo, error) {
	greetings, err := au.repo.GetAll(ctx.Context())
	if err != nil {
		return nil, err
	}
	return vo.ConvertToGreetingVoList(greetings), nil
}

func (au *GreetingUseCase) UpdateGreeting(ctx *fiber.Ctx, req *dto.UpdateGreetingRequest) (*vo.GreetingVo, error) {

	id, err := uuid.Parse(req.Id)
	if err != nil {
		return nil, response.InvalidRequestFormat(ctx)
	}

	greeting, err := au.repo.UpdateMessageById(ctx.Context(), id, req.Message)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, response.ErrorWithEnum(ctx, enums.UPDATE_GREETING_NOT_FOUND)
		}
		return nil, response.ErrorWithEnum(ctx, enums.UPDATE_GREETING_FAILED)
	}

	return vo.ConvertToGreetingVo(greeting), nil
}

func (au *GreetingUseCase) TestGreetingLogger(ctx *fiber.Ctx) {
	au.logger.WithAll(ctx, map[string]interface{}{
		"greeting_id": "123",
	}).Info("TestGreetingLogger1")

	err := errors.New("test error")
	au.logger.WithAll(ctx, map[string]interface{}{
		"error": err.Error(),
	}).Error("TestGreetingLogger2")

	au.logger.WithAll(ctx, nil).Info("TestGreetingLogger3")
}

func (au *GreetingUseCase) DeleteGreeting(ctx *fiber.Ctx, id uuid.UUID) error {
	if err := au.repo.DeleteById(ctx.Context(), id); err != nil {
		if ent.IsNotFound(err) {
			return response.ErrorWithEnum(ctx, enums.GREETING_NOT_FOUND)
		}
		return response.ErrorWithEnum(ctx, enums.DELETE_GREETING_FAILED)
	}
	return response.SuccessWithEnum(ctx, enums.DELETE_GREETING_SUCCESS, nil)
}
