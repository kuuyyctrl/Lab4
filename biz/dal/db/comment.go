package db

import (
	"math"

	"gorm.io/gorm"
)

type Comment struct {
	gorm.Model
	Vid     string
	Uid     uint
	Pid     uint
	Content string
}

func CommentVideo(vid string, uid, pid uint, content string) error {
	var video *Video
	video, err := QueryVideoByVid(vid)
	if err != nil {
		return err
	}
	comment := &Comment{
		Vid:     vid,
		Uid:     uid,
		Content: content,
	}
	if pid != 0 {
		comment.Pid = pid
	}
	err = DB.Create(comment).Error
	if err != nil {
		return err
	}
	_ = DB.Model(&Video{}).
		Where("id = ?", video.ID).
		Update("comment_count", gorm.Expr("comment_count + 1"))
	return nil
}

func ListCommentsByVid(vid string, pid uint, ps int32, pn int32) ([]Comment, error) {
	var comments []Comment
	var t int64
	var err error
	if pid == 0 {
		DB.Model(&Comment{}).Where("vid = ?", vid).Count(&t)
		total := int32(t)
		if (pn-1)*ps >= total {
			pn = int32(math.Ceil(float64(total) / float64(ps)))
		}
		err = DB.Model(&Comment{}).Where("vid = ?", vid).Offset(int((pn - 1) * ps)).Limit(int(ps)).Find(&comments).Error
	} else {
		DB.Model(&Comment{}).Where("vid = ? AND pid = ?", vid, pid).Count(&t)
		total := int32(t)
		if (pn-1)*ps >= total {
			pn = int32(math.Ceil(float64(total) / float64(ps)))
		}
		err = DB.Model(&Comment{}).Where("vid = ? AND pid = ?", vid, pid).Offset(int((pn - 1) * ps)).Limit(int(ps)).Find(&comments).Error
	}
	if err != nil {
		return nil, err
	}
	return comments, nil
}

func CommentDelete(vid string, uid uint, pid uint) error {
	err := DB.Model(&Comment{}).Where("vid = ? AND uid = ? AND pid = ?", vid, uid, pid).Delete(&Comment{}).Error
	return err
}
