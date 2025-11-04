package config

import (
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/rest"
)

type Config struct {
	rest.RestConf
	IBDev  string
	IPInfo struct {
		Client string
		Server string
	}
	DataDir struct {
		Client string
		Server string
	}
	Cache redis.RedisConf
}
