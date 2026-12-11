package redis

import (
	"context"

	"github.com/redis/go-redis/v9"
)

var ctx = context.Background()

func add(c *redis.Client, k, v string) {
	c.SAdd(ctx, k, v)
	c.Expire(ctx, k, expireTime)
}

func remove(c *redis.Client, k, v string) {
	c.SRem(ctx, k, v)
	c.Expire(ctx, k, expireTime)
}

func exist(c *redis.Client, k string) bool {
	ex := c.Exists(ctx, k).Val()
	if ex == 1 {
		c.Expire(ctx, k, expireTime)
	}
	return ex == 1
}
