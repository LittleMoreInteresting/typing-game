//go:build wireinject
// +build wireinject

package main

import (
	"errors"
	"os"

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
// JWT_SECRET env var takes precedence over the config file, so secrets can be
// injected at runtime instead of being committed or baked into images.
// Keep in sync with the copy in wire_gen.go.
func provideJWTConfig(c *conf.Config) (*biz.JWTConfig, error) {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = c.GetBootstrap().GetAuth().GetJwtSecret()
	}
	if secret == "" {
		return nil, errors.New("jwt secret is empty: set the JWT_SECRET env var or bootstrap.auth.jwt_secret in config.yaml")
	}
	expireHours := int(c.GetBootstrap().GetAuth().GetExpireHours())
	if expireHours <= 0 {
		expireHours = 24
	}
	return &biz.JWTConfig{
		Secret:      secret,
		ExpireHours: expireHours,
	}, nil
}
