//go:build wireinject
// +build wireinject

// The build tag makes sure the stub is not built in the final build.
package main

import (
	"github.com/google/wire"
	"github.com/syralon/reddy/internal/config"
	"github.com/syralon/reddy/internal/server"
	"github.com/syralon/reddy/internal/service"
	"github.com/syralon/reddy/pkg/framework"
)

//// initApp init kratos application.
//func initApp(*conf.Server, *conf.Data, log.Logger) (*kratos.App, func(), error) {
//	panic(wire.Build(server.ProviderSet, data.ProviderSet, biz.ProviderSet, service.ProviderSet, newApp))
//}

func initApp(c *config.Config) (*framework.App, func(), error) {
	panic(wire.Build(
		server.ProviderSet,
		service.ProviderSet,
		newRedisClient,
		newAuthorizeServiceClient,
		newApp,
	))
}
