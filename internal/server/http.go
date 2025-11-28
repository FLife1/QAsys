package server

import (
	"time"

	"qasys/internal/conf"
	"qasys/internal/service"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/logging"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/transport/http"
)

// NewHTTPServer 创建 HTTP 服务器
func NewHTTPServer(c *conf.Server, qaService *service.QAService, logger log.Logger) *http.Server {
	var opts = []http.ServerOption{
		http.Middleware(
			recovery.Recovery(),
			logging.Server(logger),
		),
	}

	if c.HTTP.Addr != "" {
		opts = append(opts, http.Address(c.HTTP.Addr))
	}
	if c.HTTP.Timeout != "" {
		timeout, _ := time.ParseDuration(c.HTTP.Timeout)
		opts = append(opts, http.Timeout(timeout))
	}

	srv := http.NewServer(opts...)

	// 注册路由
	qaService.RegisterHTTPServer(srv)

	return srv
}
