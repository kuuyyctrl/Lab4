package db

import (
	"llab4/pkg/errno"
	"llab4/pkg/utils"

	"gorm.io/gorm"
)

type Comment struct {
	gorm.Model
	Vid     string
	Uid     uint
	Pid     uint
	Content string
}

// CommentVideo 发表评论：pid 为 0 表示一级评论，否则表示回复某条评论。
// 回复的所属视频和父级都从父评论推导
func CommentVideo(vid string, uid, pid uint, content string) error {
	if pid != 0 {
		var parent Comment
		if err := DB.Where("id = ?", pid).First(&parent).Error; err != nil {
			return errno.ParamErr
		}
		vid = parent.Vid
		// 回复一级评论时 pid 保持为该一级评论的 id，保持2层评论
		if parent.Pid != 0 {
			pid = parent.Pid
		}
	}
	if vid == "" {
		return errno.ParamErr
	}
	video, err := QueryVideoByVid(vid)
	if err != nil {
		return err
	}
	comment := &Comment{
		Vid:     vid,
		Uid:     uid,
		Pid:     pid,
		Content: content,
	}
	if err := DB.Create(comment).Error; err != nil {
		return err
	}
	return DB.Model(&Video{}).
		Where("id = ?", video.ID).
		UpdateColumn("comment_count", gorm.Expr("comment_count + 1")).Error
}

// ListComment 查询某视频下的一级评论（pid=0），或某条评论的回复（pid>0）
func ListComment(vid string, pid uint, ps int32, pn int32) ([]Comment, error) {
	var comments []Comment
	var t int64
	q := DB.Model(&Comment{})
	if pid > 0 {
		// 回复列表：评论 id 全局唯一，pid 足以定位，不依赖 vid
		q = q.Where("pid = ?", pid)
	} else {
		// 一级评论列表：pid 恒为 0，必须靠 vid 限定视频
		if vid == "" {
			return nil, errno.ParamErr
		}
		q = q.Where("vid = ? AND pid = ?", vid, pid)
	}
	if err := q.Count(&t).Error; err != nil {
		return nil, err
	}
	err := q.Session(&gorm.Session{}).
		Offset(utils.RightPn(int32(t), pn, ps)).Limit(int(ps)).
		Order("id ASC").Find(&comments).Error
	if err != nil {
		return nil, err
	}
	return comments, nil
}

// CommentDelete 按评论 id 删除，只能删自己的评论；
// 删除一级评论时会一并删除其下所有回复，并同步视频的评论数。
func CommentDelete(cid, uid uint) error {
	return DB.Transaction(func(tx *gorm.DB) error {
		var comment Comment
		if err := DB.Where("id = ? AND uid = ?", cid, uid).First(&comment).Error; err != nil {
			return errno.ServiceErr
		}
		n := int64(1)
		if comment.Pid == 0 {
			var replies int64
			if err := DB.Model(&Comment{}).Where("pid = ?", cid).Count(&replies).Error; err != nil {
				return err
			}
			if replies > 0 {
				if err := DB.Where("pid = ?", cid).Delete(&Comment{}).Error; err != nil {
					return err
				}
				n += replies
			}
		}
		if err := DB.Delete(&comment).Error; err != nil {
			return err
		}
		return DB.Model(&Video{}).
			Where("id = ? AND comment_count >= ?", comment.Vid, n).
			UpdateColumn("comment_count", gorm.Expr("comment_count - ?", n)).Error
	})

}
