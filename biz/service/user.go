package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"llab4/biz/dal/db"
	"llab4/pkg/errno"
	"llab4/pkg/utils"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/cloudwego/hertz/pkg/app"
)

type UserService struct {
	ctx context.Context
	c   *app.RequestContext
}

func NewUserService(ctx context.Context, c *app.RequestContext) *UserService {
	return &UserService{ctx, c}
}

func (u *UserService) UserRegister(username, password string) error {
	user, err := db.QueryUserByUsername(username)
	if err != nil {
		return err
	}
	if *user != (db.User{}) {
		return errno.UserAlreadyExistErr
	}
	cryPassword, err := utils.SetPassword(password)
	if err != nil {
		return err
	}
	if err = db.CreateUser(username, cryPassword); err != nil {
		return err
	}
	return nil
}

func (u *UserService) UserLogin(username, password string) (uint, error) {
	user, err := db.QueryUserByUsername(username)
	if err != nil {
		return 0, errno.UserIsNotExistErr
	}
	if utils.CheckPassword(user.Password, password) {
		return user.ID, nil
	}
	return 0, errors.New("username or password is wrong")
}

func (u *UserService) UserInfo(uid uint) (*db.User, error) {
	user, err := db.QueryUserByUid(uid)
	if err != nil {
		return nil, err
	}
	if *user == (db.User{}) {
		return nil, errno.UserIsNotExistErr
	}
	return user, nil
}

func (u *UserService) UserUploadAvatar(uid uint, file *multipart.FileHeader) error {
	//删除旧图片+上传图片+更新数据库ava链接
	ext := strings.ToLower(filepath.Ext(file.Filename))
	filename := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)

	//删除原头像

	//上传
	dst := filepath.Join("storage/img", filename)
	src, _ := file.Open()
	defer src.Close()
	out, _ := os.Create(dst)
	defer out.Close()
	io.Copy(out, src)

	//update avatar_url
	if err := db.UpdateAvatar(uid, dst); err != nil {
		return err
	}
	return nil
}
