package redis

import (
	"context"

	"github.com/redis/go-redis/v9"
)

var ctx = context.Background()

func set(c *redis.Client, k, v string) {
	c.Set(ctx, k, v, expireTime)
}

func get(c *redis.Client, k string) string {
	if exists(c, k) {
		return c.Get(ctx, k).Val()
	}
	return ""
}

func exists(c *redis.Client, k string) bool {
	n, err := c.Exists(ctx, k).Result()
	if n == 0 || err != nil {
		return false
	}
	c.Expire(ctx, k, expireTime)
	return true
}
