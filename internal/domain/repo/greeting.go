package repo

import (
	"context"

	biz "github.com/ahbey611/kratos-fiber-layout/internal/biz/greeting"
	"github.com/ahbey611/kratos-fiber-layout/internal/domain/entity/ent"
	"github.com/ahbey611/kratos-fiber-layout/internal/domain/entity/ent/greeting"
	"github.com/google/uuid"
	"github.com/google/wire"

	"github.com/ahbey611/kratos-fiber-layout/pkg/data"
	"github.com/ahbey611/kratos-fiber-layout/pkg/logger"
)

var ProviderSet = wire.NewSet(NewGreetingRepo)

var _ biz.GreetingRepo = (*greetingRepo)(nil)

type greetingRepo struct {
	data   *data.Data
	logger *logger.ModuleLogger
}

func NewGreetingRepo(data *data.Data, loggerManager *logger.LoggerManager) biz.GreetingRepo {
	return &greetingRepo{data: data, logger: loggerManager.GetLogger("greeting")}
}

// Create implements biz.GreetingRepo.
func (gr *greetingRepo) Create(ctx context.Context, message string) (*ent.Greeting, error) {

	greeting, err := gr.data.PgClient.Greeting.Create().SetMessage(message).Save(ctx)
	if err != nil {
		return nil, err
	}

	return greeting, nil
}

// GetByID implements biz.GreetingRepo.
func (gr *greetingRepo) GetById(ctx context.Context, id uuid.UUID) (*ent.Greeting, error) {
	greeting, err := gr.data.PgClient.Greeting.Query().Where(greeting.IDEQ(id)).First(ctx)
	if err != nil {
		return nil, err
	}

	return greeting, nil
}

func (gr *greetingRepo) GetAll(ctx context.Context) ([]*ent.Greeting, error) {
	greetings, err := gr.data.PgClient.Greeting.Query().All(ctx)
	if err != nil {
		return nil, err
	}

	return greetings, nil
}

func (gr *greetingRepo) UpdateMessageById(ctx context.Context, id uuid.UUID, message string) (*ent.Greeting, error) {
	greeting, err := gr.data.PgClient.Greeting.UpdateOneID(id).SetMessage(message).Save(ctx)

	if err != nil {
		return nil, err
	}

	return greeting, nil
}

func (gr *greetingRepo) DeleteById(ctx context.Context, id uuid.UUID) error {
	return gr.data.PgClient.Greeting.DeleteOneID(id).Exec(ctx)
}
