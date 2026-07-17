package server

import (
	stdhttp "net/http"
	"time"

	pb "typemaster/api/typemaster/v1"
	"typemaster/internal/biz"
	"typemaster/internal/conf"
	authmw "typemaster/internal/pkg/middleware"
	"typemaster/internal/service"

	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/transport/http"
)

// corsMiddleware injects CORS headers and handles preflight OPTIONS requests.
func corsMiddleware(next stdhttp.Handler) stdhttp.Handler {
	return stdhttp.HandlerFunc(func(w stdhttp.ResponseWriter, r *stdhttp.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == stdhttp.MethodOptions {
			w.WriteHeader(stdhttp.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// NewHTTPServer creates a new HTTP server.
// The JWT secret comes from jwtCfg (single source of truth, env-overridable),
// not from conf directly.
func NewHTTPServer(c *conf.Config, jwtCfg *biz.JWTConfig, authSvc *service.AuthService, textSvc *service.TextService, scoreSvc *service.ScoreService, logger log.Logger) *http.Server {
	var opts []http.ServerOption
	if c.GetBootstrap().GetServer().GetAddr() != "" {
		opts = append(opts, http.Address(c.GetBootstrap().GetServer().GetAddr()))
	}
	if c.GetBootstrap().GetServer().GetTimeout() != 0 {
		opts = append(opts, http.Timeout(time.Duration(c.GetBootstrap().GetServer().GetTimeout())*time.Second))
	}

	// Apply middleware via server option: recovery + JWT auth
	opts = append(opts, http.Middleware(
		recovery.Recovery(),
		authmw.JWTAuth(jwtCfg.Secret),
	))

	// CORS filter (runs at HTTP layer, before route matching)
	opts = append(opts, http.Filter(corsMiddleware))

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
