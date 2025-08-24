package greeting

import (
	"time"

	"github.com/ahbey611/kratos-fiber-layout/internal/domain/entity/ent"
	"github.com/google/uuid"
)

type GreetingVo struct {
	ID        uuid.UUID `json:"id"`
	Message   string    `json:"message"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func ConvertToGreetingVo(g *ent.Greeting) *GreetingVo {
	return &GreetingVo{
		ID:        g.ID,
		Message:   g.Message,
		CreatedAt: g.CreatedAt,
		UpdatedAt: g.UpdatedAt,
	}
}

func ConvertToGreetingVoList(greetings []*ent.Greeting) []*GreetingVo {
	var bizGreetings []*GreetingVo
	for _, g := range greetings {
		bizGreetings = append(bizGreetings, ConvertToGreetingVo(g))
	}
	return bizGreetings
}
