package service

import (
	"context"
	"llab4/biz/dal/db"
	"llab4/biz/model/common"
	"llab4/biz/model/interact/comment"
	"llab4/pkg/errno"
	"llab4/pkg/utils"
	"strconv"

	"github.com/cloudwego/hertz/pkg/app"
	"google.golang.org/protobuf/proto"
)

type CommentService struct {
	ctx context.Context
	c   *app.RequestContext
}

func NewCommentService(ctx context.Context, c *app.RequestContext) *CommentService {
	return &CommentService{ctx: ctx, c: c}
}

func (*CommentService) PublishComment(vid string, uid, pid uint, content string) error {
	err := db.CommentVideo(vid, uid, pid, content)
	return err
}

func (*CommentService) ListComment(vid string, pid uint, ps, pn int32) (*comment.CommentListResponse, error) {
	//pid = 0 返回该视频下的一级评论
	//pid != 0 返回该评论下的所有回复
	comments, err := db.ListComment(vid, pid, ps, pn)
	if err != nil {
		return nil, err
	}
	var items []*common.Comment
	for _, item := range comments {
		items = append(items, &common.Comment{
			Id:        strconv.Itoa(int(item.ID)),
			UserId:    strconv.Itoa(int(item.Uid)),
			VideoId:   item.Vid,
			ParentId:  strconv.Itoa(int(item.Pid)),
			CreatedAt: item.CreatedAt.Format("2006-01-02 15:04:05"),
			DeletedAt: utils.ConvertDeletedAtToString(item.DeletedAt),
			UpdatedAt: item.UpdatedAt.Format("2006-01-02 15:04:05"),
			Content:   item.Content,
		})
	}
	return &comment.CommentListResponse{
		Base: &common.Base{Code: proto.Int32(errno.SuccessCode), Msg: errno.SuccessMsg},
		Data: &comment.CommentListResponse_Data{Items: items},
	}, nil
}

func (*CommentService) DeleteComment(uid, cid uint) error {
	return db.CommentDelete(cid, uid)
}
