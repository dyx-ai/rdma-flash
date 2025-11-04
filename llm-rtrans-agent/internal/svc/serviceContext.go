package svc

import (
	"LLMDownloader/llm-rtrans-agent/internal/config"
	"github.com/zeromicro/go-zero/core/stores/redis"
)

type ServiceContext struct {
	Config    config.Config
	RdsClient *redis.Redis
}

func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		Config:    c,
		RdsClient: redis.MustNewRedis(c.Cache),
	}
}
