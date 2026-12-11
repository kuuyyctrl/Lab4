package service

import (
	"context"
	"fmt"
	"llab4/biz/dal/db"
	"llab4/biz/model/common"
	"llab4/biz/model/interact/favorite"
	"llab4/pkg/errno"
	"strconv"

	"github.com/cloudwego/hertz/pkg/app"
	"google.golang.org/protobuf/proto"
)

type FavoriteService struct {
	ctx context.Context
	c   *app.RequestContext
}

func NewFavoriteService(ctx context.Context, c *app.RequestContext) *FavoriteService {
	return &FavoriteService{ctx: ctx, c: c}
}

func (*FavoriteService) FavoriteAction(uid uint, vid, action string) error {
	//favorite表查询点赞状态 + video表更新like_count
	if action != "1" && action != "2" {
		return fmt.Errorf("invalid action")
	}
	err := db.FavoriteChange(uid, vid, action)
	return err
}

func (*FavoriteService) UserFavoriteList(uid uint, ps, pn int32) (*favorite.LikeListResponse, error) {
	vids, err := db.GetLikeVids(uid)
	if err != nil {
		return nil, err
	}
	videos, err := db.QueryVideosByVid(vids, ps, pn)
	if err != nil {
		return nil, err
	}
	var items []*common.Video
	for _, video := range videos {
		items = append(items, &common.Video{
			Id:           video.ID,
			UserId:       strconv.Itoa(int(uid)),
			VideoUrl:     video.VideoUrl,
			CoverUrl:     video.CoverUrl,
			Title:        video.Title,
			Description:  video.Description,
			VisitCount:   int32(video.VisitCount),
			LikeCount:    int32(video.LikeCount),
			CommentCount: int32(video.CommentCount),
			CreatedAt:    video.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt:    video.UpdatedAt.Format("2006-01-02 15:04:05"),
		})
	}
	return &favorite.LikeListResponse{
		Base: &common.Base{Code: proto.Int32(errno.SuccessCode), Msg: errno.SuccessMsg},
		Data: &favorite.LikeListResponse_Data{
			Items: items,
		},
	}, nil
}
