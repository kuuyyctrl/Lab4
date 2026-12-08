package redis

import (
	"llab4/pkg/constants"
	"time"

	"github.com/redis/go-redis/v9"
)

var (
	expireTime    = time.Hour * 1
	RedisFavorite *redis.Client
)

func InitRedis() {
	RedisFavorite = redis.NewClient(&redis.Options{
		Addr: constants.RedisAddr,
		DB:   0,
	})
}
