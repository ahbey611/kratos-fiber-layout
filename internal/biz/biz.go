package biz

import (
	greetingBiz "github.com/ahbey611/kratos-fiber-layout/internal/biz/greeting"
	"github.com/google/wire"
)

var ProviderSet = wire.NewSet(
	greetingBiz.NewGreetingUseCase,
)
