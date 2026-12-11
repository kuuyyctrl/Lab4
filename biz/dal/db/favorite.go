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

func FavoriteChange(uid uint, vid string, action string) error {
	rdFavorite := redis.Favorite{}
	key := strings.Join([]string{strconv.Itoa(int(uid)), "like"}, ":")
	if !rdFavorite.CheckUser(key) {
		var vids []string
		err := DB.Model(&Favorite{}).Where("uid = ? AND action = ?", uid, "1").Pluck("vid", &vids).Error
		if err != nil {
			return err
		}
		rdFavorite.AddLikes(key, vids)
	}
	if rdFavorite.CheckLike(key, vid) {
		if action == "2" {
			err := DB.Model(Favorite{}).Where("uid = ? AND vid = ?", uid, vid).UpdateColumn("action", action).Error
			if err != nil {
				return err
			}
			rdFavorite.RemoveLike(key, vid)
			err = DB.Model(Video{}).Where("id = ? AND like_count > 0", vid).UpdateColumn("like_count", gorm.Expr("like_count - ?", 1)).Error
			return err
		}
		return nil
	}
	if action == "1" {
		var count int64
		DB.Model(&Favorite{}).Where("uid = ? AND vid = ?", uid, vid).Count(&count)
		var err error
		if count == 0 {
			err = DB.Create(&Favorite{
				Uid:    uid,
				Action: action,
				Vid:    vid,
			}).Error
		} else {
			err = DB.Model(&Favorite{}).Where("uid = ? AND vid = ?", uid, vid).UpdateColumn("action", action).Error
		}
		if err != nil {
			return err
		}
		rdFavorite.AddLike(key, vid)
		err = DB.Model(Video{}).Where("id = ?", vid).UpdateColumn("like_count", gorm.Expr("like_count + ?", 1)).Error
		return err
	}
	return nil
}

func GetLikeVids(uid uint) ([]string, error) {
	var vids []string
	rdFavorite := redis.Favorite{}
	key := strings.Join([]string{strconv.Itoa(int(uid)), "like"}, ":")
	if !rdFavorite.CheckUser(key) {
		err := DB.Model(&Favorite{}).Where("uid = ? AND action = ?", uid, "1").Pluck("vid", &vids).Error
		if err != nil {
			return nil, err
		}
		rdFavorite.AddLikes(key, vids)
	} else {
		vids = rdFavorite.GetLikes(key)
	}
	return vids, nil
}
