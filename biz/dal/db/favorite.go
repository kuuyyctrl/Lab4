package db

import (
	"llab4/biz/mw/redis"
	"strconv"
	"strings"

	"gorm.io/gorm"
)

type Favorite struct {
	gorm.Model
	Uid    uint   `gorm:"index:idx_uid_action,priority:1"`
	Action string `gorm:"index:idx_uid_action,priority:2"`
	Vid    string `gorm:"index:idx_uid_action,priority:3"` //覆盖索引不回表
}

func FavoriteChange(uid uint, vid string, action string) {
	rdFavorite := redis.Favorite{}
	key := strings.Join([]string{strconv.Itoa(int(uid)), vid}, ":")
	if !rdFavorite.CheckLike(key) {
		var count int64
		DB.Model(&Favorite{}).Where("uid = ? AND vid = ?", uid, vid).Count(&count)
		if count == 0 {
			DB.Create(&Favorite{Uid: uid, Vid: vid, Action: action})
			if action == "1" {
				DB.Model(Video{}).Where("id = ?", vid).UpdateColumn("like_count", gorm.Expr("like_count + 1"))
			}
		} else {
			var oriFavorite Favorite
			DB.Where("uid = ? AND vid = ?", uid, vid).Find(&oriFavorite)
			if oriFavorite.Action != action {
				if action == "1" {
					DB.Model(Video{}).Where("id = ?", vid).UpdateColumn("like_count", gorm.Expr("like_count + 1"))

				} else {
					DB.Model(Video{}).Where("id = ?", vid).UpdateColumn("like_count", gorm.Expr("like_count + 1"))
				}
				DB.Model(&Favorite{}).Where("uid = ? AND vid = ?", uid, vid).Update("action", action)
				rdFavorite.AddLike(key, action)
			}
		}
	} else {
		if action != rdFavorite.GetLike(key) {
			var oriFavorite Favorite
			DB.Where("uid = ? AND vid = ?", uid, vid).Find(&oriFavorite)
			if action == "1" {
				DB.Model(Video{}).Where("id = ?", vid).UpdateColumn("like_count", gorm.Expr("like_count + 1"))
			} else {
				DB.Model(Video{}).Where("id = ?", vid).UpdateColumn("like_count", gorm.Expr("like_count + 1"))
			}
			DB.Model(&oriFavorite).Update("action", action)
			rdFavorite.AddLike(key, action)
		}
	}
}

func GetLikeVids(uid uint) ([]string, error) {
	var vids []string
	err := DB.Model(&Favorite{}).Where("uid = ? AND action = ?", uid, "1").Order("created_at DESC").Pluck("vid", &vids).Error
	if err != nil {
		return nil, err
	}
	return vids, nil
}
