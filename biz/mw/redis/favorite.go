package redis

import "context"

type Favorite struct {
}

func (f *Favorite) AddLikes(key string, vids []string) {
	if len(vids) == 0 {
		// 空集合也要塞个哨兵，否则 key 不存在，下次还是 miss（永久打 DB）
		RedisFavorite.SAdd(ctx, key, "__empty__")
	} else {
		members := make([]interface{}, len(vids))
		for i, v := range vids {
			members[i] = v
		}
		RedisFavorite.SAdd(ctx, key, members...)
	}
	RedisFavorite.Expire(ctx, key, expireTime)
}

func (f *Favorite) CheckUser(key string) bool {
	return exist(RedisFavorite, key)
}

func (f *Favorite) AddLike(key, vid string) {
	add(RedisFavorite, key, vid)
}

func (f *Favorite) RemoveLike(key string, vid string) {
	remove(RedisFavorite, key, vid)
}

func (f *Favorite) CheckLike(key, vid string) bool {
	return RedisFavorite.SIsMember(ctx, key, vid).Val()
}

func (f *Favorite) GetLikes(key string) []string {
	all, err := RedisFavorite.SMembers(ctx, key).Result()
	if err != nil {
		return nil
	}
	vids := make([]string, 0, len(all))
	for _, v := range all {
		if v != "__empty__" {
			vids = append(vids, v)
		}
	}
	RedisFavorite.Expire(context.Background(), key, expireTime)
	return vids
}
