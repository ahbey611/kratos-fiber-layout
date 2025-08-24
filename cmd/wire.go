//go:build wireinject
// +build wireinject

// The build tag makes sure the stub is not built in the final build.

package main

import (
	"github.com/ahbey611/kratos-fiber-layout/internal/biz"
	"github.com/ahbey611/kratos-fiber-layout/internal/domain/repo"
	"github.com/ahbey611/kratos-fiber-layout/internal/server"
	"github.com/ahbey611/kratos-fiber-layout/internal/service"
	"github.com/ahbey611/kratos-fiber-layout/pkg/config"
	"github.com/ahbey611/kratos-fiber-layout/pkg/data"
	"github.com/ahbey611/kratos-fiber-layout/pkg/logger"
	"github.com/gofiber/fiber/v2"
	"github.com/google/wire"
)

func wireApp(serverCfg *config.ServerConfig, dbCfg *config.DatabaseConfig, loggerManager *logger.LoggerManager) (*fiber.App, error) {
	panic(wire.Build(
		data.ProviderSet,
		repo.ProviderSet,
		biz.ProviderSet,
		service.ProviderSet,
		server.ProviderSet,
	))
}
