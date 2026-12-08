package redis

type Favorite struct {
}

func (f *Favorite) AddLike(key string, action string) {
	set(RedisFavorite, key, action)
	return
}

func (f *Favorite) CheckLike(key string) bool {
	return exists(RedisFavorite, key)
}

func (f *Favorite) GetLike(key string) string {
	return get(RedisFavorite, key)
}
