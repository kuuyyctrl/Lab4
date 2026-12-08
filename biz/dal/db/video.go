package db

import (
	"llab4/pkg/errno"
	"llab4/pkg/snowflake"
	"llab4/pkg/utils"
	"math"
	"time"

	"gorm.io/gorm"
)

type Video struct {
	ID           string `gorm:"primaryKey;type:varchar(64)"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    gorm.DeletedAt `gorm:"index"`
	User         User           `gorm:"foreignkey:Uid"`
	Uid          uint           `gorm:"not null"`
	VideoUrl     string
	CoverUrl     string
	Title        string
	Description  string
	VisitCount   uint `gorm:"index:idx_visit_count"`
	LikeCount    uint
	CommentCount uint
}

func CreateVideo(uid uint, path, title, description string) error {
	user, err := QueryUserByUid(uid)
	if err != nil {
		return err
	}
	if *user == (User{}) {
		return errno.UserIsNotExistErr
	}
	id, err := snowflake.Sf.NextID()
	if err != nil {
		return err
	}
	var video = Video{
		ID:          id,
		User:        *user,
		Uid:         uid,
		VideoUrl:    path,
		Title:       title,
		Description: description,
	}

	err = DB.Create(&video).Error
	if err != nil {
		return err
	}
	return nil
}

func QueryVideosByUid(uid uint, ps, pn int32) ([]Video, int32, error) {
	var videos []Video
	var t int64
	err := DB.Model(Video{}).Where("uid = ?", uid).Find(&videos).Count(&t).Error
	if err != nil {
		return nil, 0, err
	}
	total := int32(t)
	if (pn-1)*ps >= total {
		pn = int32(math.Ceil(float64(total) / float64(ps)))
	}
	err = DB.Model(Video{}).Where("uid = ?", uid).Offset(int((pn - 1) * ps)).Limit(int(ps)).Find(&videos).Error
	if err != nil {
		return nil, 0, err
	}
	return videos, total, nil
}

func QueryVideosByVid(vids []string, ps, pn int32) ([]Video, error) {
	var videos []Video
	var err error
	total := len(vids)
	if total > 0 {
		var start, end int
		if (pn-1)*ps >= int32(total) {
			pn = int32(math.Ceil(float64(total) / float64(ps)))

		}
		start = int((pn - 1) * ps)
		end = start + int(ps)
		err = DB.Where("id IN ?", vids[start:end]).Find(&videos).Error
	}
	if err != nil {
		return nil, err
	}
	return videos, nil
}

func QueryVideoByVid(vid string) (*Video, error) {
	var video Video
	err := DB.Where("uid = ?", vid).First(&video).Error
	if err != nil {
		return nil, err
	}
	return &video, nil
}

func ListPopularVideos(ps, pn int32) ([]Video, error) {
	var videos []Video
	offset := int((pn - 1) * ps)
	err := DB.Model(Video{}).Order("visit_count DESC").Offset(offset).Limit(int(ps)).Find(&videos).Error
	if err != nil {
		return nil, err
	}
	return videos, nil
}

func SearchVideos(keyword string, ps, pn int32, fd, td int64, uids []uint) ([]Video, int32, error) {
	var videos []Video
	var t int64
	var total int32
	like := "%" + keyword + "%"

	q := DB.Model(&Video{}).Where("title LIKE ? OR description LIKE ?", like, like)
	if len(uids) > 0 {
		q = q.Where("uid IN ?", uids)
	}
	if fd != 0 {
		q = q.Where("created_at >= ?", time.Unix(fd, 0))
	}
	if td != 0 {
		q = q.Where("created_at <= ?", time.Unix(td, 0))
	}

	if err := q.Count(&t).Error; err != nil {
		return nil, 0, err
	}
	total = int32(t)

	if err := q.Order("created_at DESC").Offset(utils.RightPn(total, pn, ps)).Limit(int(ps)).Find(&videos).Error; err != nil {
		return nil, 0, err
	}

	return videos, total, nil
}
