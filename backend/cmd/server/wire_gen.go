package main

import (
	"typemaster/internal/biz"
	"typemaster/internal/conf"
	"typemaster/internal/data"
	"typemaster/internal/server"
	"typemaster/internal/service"

	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/log"
)

// wireApp is the generated wire injection entry point.
func wireApp(c *conf.Config, logger log.Logger) (*kratos.App, func(), error) {
	// Build data layer
	dataData, cleanupData, err := data.NewData(c, logger)
	if err != nil {
		return nil, nil, err
	}

	// Build repos
	userRepo := data.NewUserRepo(dataData)
	textRepo := data.NewTextRepo(dataData)
	scoreRepo := data.NewScoreRepo(dataData)

	// Build JWT config
	jwtCfg := provideJWTConfig(c)

	// Build usecases
	userUC := biz.NewUserUsecase(userRepo, jwtCfg, logger)
	textUC := biz.NewTextUsecase(textRepo, logger)
	scoreUC := biz.NewScoreUsecase(scoreRepo, logger)

	// Build services
	authSvc := service.NewAuthService(userUC, logger)
	textSvc := service.NewTextService(textUC, logger)
	scoreSvc := service.NewScoreService(scoreUC, logger)

	// Build server
	httpSrv := server.NewHTTPServer(c, authSvc, textSvc, scoreSvc, logger)

	// Build app
	app := server.NewApp(logger, httpSrv)

	return app, func() {
		cleanupData()
	}, nil
}

// provideJWTConfig extracts JWT config from conf.Config.
func provideJWTConfig(c *conf.Config) *biz.JWTConfig {
	return &biz.JWTConfig{
		Secret:      c.GetBootstrap().GetAuth().GetJwtSecret(),
		ExpireHours: int(c.GetBootstrap().GetAuth().GetExpireHours()),
	}
}
