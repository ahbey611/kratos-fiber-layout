package service

import (
	greetingService "github.com/ahbey611/kratos-fiber-layout/internal/service/greeting"
	"github.com/google/wire"
)

var ProviderSet = wire.NewSet(
	greetingService.NewGreetingService,
)
