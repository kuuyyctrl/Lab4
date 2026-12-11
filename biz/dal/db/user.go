package db

import (
	"gorm.io/gorm"
)

type User struct {
	gorm.Model
	Username  string `gorm:"unique"`
	Password  string `json:"password"`
	AvatarUrl string `json:"avatar_url"`
}

func QueryUserByUsername(userName string) (*User, error) {
	var user User
	if err := DB.Where("username = ?", userName).Find(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func QueryUserByUid(uid uint) (*User, error) {
	var user User
	if err := DB.Where("id = ?", uid).Find(&user).Error; err != nil {
		return nil, err
	}
	return &user, nil
}

func CreateUser(username, password string) error {
	user := User{
		Username: username,
		Password: password,
	}
	err := DB.Create(&user).Error
	return err
}

func UpdateAvatar(uid uint, file string) error {
	user, err := QueryUserByUid(uid)
	if err != nil {
		return err
	}
	user.AvatarUrl = file
	err = DB.Model(user).Update("avatar_url", file).Error
	return err
}

func UserExists(uid uint) bool {
	var count int64
	if err := DB.Where("id = ?", uid).Count(&count).Error; err != nil {
		return false
	}
	if count > 0 {
		return true
	}
	return false
}

func LikeUser(username string) ([]uint, error) {
	var uids []uint
	like := "%" + username + "%"
	err := DB.Model(&User{}).Where("username LIKE ?", like).Pluck("id", &uids).Error
	if err != nil {
		return nil, err
	}
	return uids, nil
}
