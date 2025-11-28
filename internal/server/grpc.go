package server

import (
	"time"

	"qasys/internal/conf"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/logging"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/transport/grpc"
)

// NewGRPCServer 创建 gRPC 服务器
// MVP 阶段暂时不注册 gRPC 服务，后期可以添加
func NewGRPCServer(c *conf.Server, logger log.Logger) *grpc.Server {
	var opts = []grpc.ServerOption{
		grpc.Middleware(
			recovery.Recovery(),
			logging.Server(logger),
		),
	}

	if c.GRPC.Addr != "" {
		opts = append(opts, grpc.Address(c.GRPC.Addr))
	}
	if c.GRPC.Timeout != "" {
		timeout, _ := time.ParseDuration(c.GRPC.Timeout)
		opts = append(opts, grpc.Timeout(timeout))
	}

	srv := grpc.NewServer(opts...)

	// 后期可以在这里注册 gRPC 服务
	// pb.RegisterQAServiceServer(srv, qaService)

	return srv
}
