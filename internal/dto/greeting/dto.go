package greeting

import (
	vo "github.com/ahbey611/kratos-fiber-layout/internal/vo/greeting"
	"github.com/ahbey611/kratos-fiber-layout/pkg/datetime"
)

type GreetingDto struct {
	ID        string `json:"id"`
	Message   string `json:"message"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

func ConvertToGreetingDto(g *vo.GreetingVo) *GreetingDto {
	return &GreetingDto{
		ID:        g.ID.String(),
		Message:   g.Message,
		CreatedAt: datetime.FormatRFC3339(g.CreatedAt),
		UpdatedAt: datetime.FormatRFC3339(g.UpdatedAt),
	}
}

func ConvertToGreetingDtoList(greetings []*vo.GreetingVo) []*GreetingDto {
	var dtoGreetings []*GreetingDto
	for _, g := range greetings {
		dtoGreetings = append(dtoGreetings, ConvertToGreetingDto(g))
	}
	return dtoGreetings
}
