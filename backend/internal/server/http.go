package server

import (
	"time"

	pb "typemaster/api/typemaster/v1"
	"typemaster/internal/conf"
	authmw "typemaster/internal/pkg/middleware"
	"typemaster/internal/service"

	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/transport/http"
)

// NewHTTPServer creates a new HTTP server.
func NewHTTPServer(c *conf.Config, authSvc *service.AuthService, textSvc *service.TextService, scoreSvc *service.ScoreService, logger log.Logger) *http.Server {
	var opts []http.ServerOption
	if c.GetBootstrap().GetServer().GetAddr() != "" {
		opts = append(opts, http.Address(c.GetBootstrap().GetServer().GetAddr()))
	}
	if c.GetBootstrap().GetServer().GetTimeout() != 0 {
		opts = append(opts, http.Timeout(time.Duration(c.GetBootstrap().GetServer().GetTimeout())*time.Second))
	}

	jwtSecret := c.GetBootstrap().GetAuth().GetJwtSecret()

	// Apply middleware via server option: recovery + JWT auth
	opts = append(opts, http.Middleware(
		recovery.Recovery(),
		authmw.JWTAuth(jwtSecret),
	))

	srv := http.NewServer(opts...)

	// Register service handlers
	pb.RegisterAuthServiceHTTPServer(srv, authSvc)
	pb.RegisterTextServiceHTTPServer(srv, textSvc)
	pb.RegisterScoreServiceHTTPServer(srv, scoreSvc)

	return srv
}

// NewApp creates a new Kratos application.
func NewApp(logger log.Logger, hs *http.Server) *kratos.App {
	return kratos.New(
		kratos.Logger(logger),
		kratos.Server(hs),
	)
}
