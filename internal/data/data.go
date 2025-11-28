package data

import (
	"qasys/internal/conf"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/wire"
)

// ProviderSet is data providers.
var ProviderSet = wire.NewSet(NewData, NewQuestionRepo)

// Data 数据层
type Data struct {
	// 后期可以添加数据库连接、Redis 连接等
	// db  *gorm.DB
	// rdb *redis.Client
}

// NewData 创建数据层实例
func NewData(c *conf.Data, logger log.Logger) (*Data, func(), error) {
	cleanup := func() {
		log.NewHelper(logger).Info("closing the data resources")
	}
	return &Data{}, cleanup, nil
}
