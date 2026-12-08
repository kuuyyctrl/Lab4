package service

import (
	"context"
	"fmt"
	"io"
	"llab4/biz/dal/db"
	"llab4/biz/model/basic/video"
	"llab4/biz/model/common"
	"llab4/pkg/errno"
	"mime/multipart"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/cloudwego/hertz/pkg/app"
	"google.golang.org/protobuf/proto"
)

type VideoService struct {
	ctx context.Context
	c   *app.RequestContext
}

func NewVideoService(ctx context.Context, c *app.RequestContext) *VideoService {
	return &VideoService{ctx: ctx, c: c}
}

func (*VideoService) VideoPublish(file *multipart.FileHeader, uid uint, title, description string) (err error) {
	ext := strings.ToLower(filepath.Ext(file.Filename))
	filename := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)

	dst := filepath.Join("storage/video", filename)
	src, _ := file.Open()
	defer src.Close()
	out, _ := os.Create(dst)
	defer out.Close()
	_, err = io.Copy(out, src)

	//
	err = db.CreateVideo(uid, dst, title, description)
	return err
}

func (*VideoService) VideoList(uid uint, ps, pn int32) (*video.VideoListResponse, error) {
	DBvideos, total, err := db.QueryVideosByUid(uid, ps, pn)
	if err != nil {
		return nil, err
	}
	var items []*common.Video
	for _, video := range DBvideos {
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
	return &video.VideoListResponse{
		Base: &common.Base{Code: proto.Int32(errno.SuccessCode), Msg: errno.SuccessMsg},
		Data: &video.VideoData{
			Items: items,
			Total: total,
		},
	}, nil
}

func (*VideoService) ListPopular(ps, pn int32) (*video.VideoPopularResponse, error) {
	videos, err := db.ListPopularVideos(ps, pn)
	if err != nil {
		return nil, err
	}
	var items []*common.Video
	for _, item := range videos {
		items = append(items, &common.Video{
			Id:           item.ID,
			UserId:       strconv.Itoa(int(item.Uid)),
			VideoUrl:     item.VideoUrl,
			CoverUrl:     item.CoverUrl,
			Title:        item.Title,
			Description:  item.Description,
			VisitCount:   int32(item.VisitCount),
			LikeCount:    int32(item.LikeCount),
			CommentCount: int32(item.CommentCount),
			CreatedAt:    item.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt:    item.UpdatedAt.Format("2006-01-02 15:04:05"),
		})
	}
	return &video.VideoPopularResponse{
		Base: &common.Base{
			Code: proto.Int32(errno.SuccessCode),
			Msg:  errno.SuccessMsg,
		},
		Data: &video.VideoPopularResponse_Data{
			Items: items,
		},
	}, nil
}

func (*VideoService) VideoSearch(key string, ps, pn int32, fd, td int64, username string) (*video.VideoSearchResponse, error) {
	// 查user 返回uid uid里查
	uids, err := db.LikeUser(username)
	if err != nil {
		return nil, err
	}
	videos, total, err := db.SearchVideos(key, ps, pn, fd, td, uids)
	if err != nil {
		return nil, err
	}
	var items []*common.Video
	for _, item := range videos {
		items = append(items, &common.Video{
			Id:           item.ID,
			UserId:       strconv.Itoa(int(item.Uid)),
			VideoUrl:     item.VideoUrl,
			CoverUrl:     item.CoverUrl,
			Title:        item.Title,
			Description:  item.Description,
			VisitCount:   int32(item.VisitCount),
			LikeCount:    int32(item.LikeCount),
			CommentCount: int32(item.CommentCount),
			CreatedAt:    item.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt:    item.UpdatedAt.Format("2006-01-02 15:04:05"),
		})
	}
	return &video.VideoSearchResponse{
		Base: &common.Base{
			Code: proto.Int32(errno.SuccessCode),
			Msg:  errno.SuccessMsg,
		},
		Data: &video.VideoData{
			Items: items,
			Total: total,
		},
	}, nil
}
