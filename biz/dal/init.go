package dal

import (
	"llab4/biz/dal/db"
	"llab4/biz/mw/redis"
)

func Init() {
	db.Init()
	redis.InitRedis()
}
