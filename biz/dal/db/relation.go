package db

import (
	"fmt"
	"llab4/pkg/utils"

	"gorm.io/gorm"
)

type Follows struct {
	gorm.Model
	UserId     uint
	FollowerId uint
	Follower   User `gorm:"foreignKey:FollowerId"`
	Followee   User `gorm:"foreignKey:UserId"`
}

//redis使用set列表先查缓存列表DB填入，再Follow添加

func Follow(uid uint, toId uint) (err error) {
	var count int64
	DB.Where("UserId = ? and FollowerId = ?", toId, uid).Count(&count)
	if count > 0 {
		return fmt.Errorf("已关注")
	}
	return DB.Create(&Follows{
		UserId:     toId,
		FollowerId: uid,
	}).Error
}

func Unfollow(uid uint, toId uint) (err error) {
	var count int64
	DB.Model(&Follows{}).Where("UserId = ? and FollowerId = ?", toId, uid).Count(&count)
	if count == 0 {
		return fmt.Errorf("未关注")
	}
	return DB.Delete(&Follows{
		UserId:     toId,
		FollowerId: uid,
	}).Error
}

func FollowerList(uid uint, ps, pn int32) ([]Follows, int32, error) {
	var items []Follows
	var t int64
	err := DB.Model(&Follows{}).Where("UserId = ?", uid).Count(&t).Error
	if err != nil {
		return nil, 0, err
	}
	total := int32(t)
	offset := utils.RightPn(total, pn, ps)
	err = DB.Preload("FollowerId").Where("UserId = ?", uid).Offset(offset).Limit(int(ps)).Find(&items).Error
	return items, total, nil
}

func FolloweeList(uid uint, ps, pn int32) ([]Follows, int32, error) {
	var items []Follows
	var t int64
	err := DB.Model(&Follows{}).Where("FollowerId = ?", uid).Count(&t).Error
	if err != nil {
		return nil, 0, err
	}
	total := int32(t)
	offset := utils.RightPn(total, pn, ps)
	err = DB.Preload("UserId").Where("FollowerId = ?", uid).Offset(offset).Limit(int(ps)).Find(&items).Error
	if err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

// FriendsList 从关注列表出发求好友（互关），返回好友信息和总数
func FriendsList(uid uint, ps, pn int32) ([]User, int32, error) {
	var users []User
	var t int64

	// f: 我关注的人；b: 对方是否也关注我
	base := DB.Table("follows AS f").
		Joins("JOIN follows AS b ON b.user_id = f.follower_id AND b.follower_id = f.user_id").
		Where("f.follower_id = ? AND f.deleted_at IS NULL AND b.deleted_at IS NULL", uid)

	if err := base.Session(&gorm.Session{}).Count(&t).Error; err != nil {
		return nil, 0, err
	}
	total := int32(t)
	offset := utils.RightPn(total, pn, ps)
	err := base.Session(&gorm.Session{}).
		Joins("JOIN user AS u ON u.id = f.user_id").
		Select("u.id, u.username, u.avatar_url").
		Order("f.created_at DESC").
		Offset(offset).Limit(int(ps)).
		Scan(&users).Error
	if err != nil {
		return nil, 0, err
	}
	return users, total, nil
}
