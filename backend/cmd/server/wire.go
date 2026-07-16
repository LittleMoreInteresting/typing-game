//go:build wireinject
// +build wireinject

package main

import (
	"typemaster/internal/biz"
	"typemaster/internal/conf"
	"typemaster/internal/data"
	"typemaster/internal/server"
	"typemaster/internal/service"

	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"
)

// wireApp is the wire injection entry point.
func wireApp(c *conf.Config, logger log.Logger) (*kratos.App, func(), error) {
	panic(wire.Build(
		data.ProviderSet,
		biz.ProviderSet,
		service.ProviderSet,
		server.ProviderSet,
		provideJWTConfig,
	))
}

// provideJWTConfig extracts JWT config from conf.Config.
func provideJWTConfig(c *conf.Config) *biz.JWTConfig {
	return &biz.JWTConfig{
		Secret:      c.GetBootstrap().GetAuth().GetJwtSecret(),
		ExpireHours: int(c.GetBootstrap().GetAuth().GetExpireHours()),
	}
}
