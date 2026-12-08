package service

import (
	"context"
	"llab4/biz/dal/db"
	"llab4/biz/model/common"
	"llab4/biz/model/interact/relation"
	"llab4/pkg/errno"
	"strconv"

	"github.com/cloudwego/hertz/pkg/app"
	"google.golang.org/protobuf/proto"
)

type RelationService struct {
	ctx context.Context
	c   *app.RequestContext
}

func NewRelationService(ctx context.Context, c *app.RequestContext) *RelationService {
	return &RelationService{ctx, c}
}

func (*RelationService) FollowAction(uid, toId uint, action int32) error {
	if !db.UserExists(toId) {
		return errno.UserIsNotExistErr
	}
	if action == 0 {
		if err := db.Follow(uid, toId); err != nil {
			return err
		}
	}
	if action == 1 {
		if err := db.Unfollow(uid, toId); err != nil {
			return err
		}
	} else {
		return errno.ServiceErr
	}

	return nil
}

func (*RelationService) ListFollowees(uid uint, ps, pn int32) (*relation.FollowingListResponse, error) {
	followees, total, err := db.FolloweeList(uid, ps, pn)
	if err != nil {
		return nil, err
	}
	var items []*common.RelationUser
	for _, followee := range followees {
		items = append(items, &common.RelationUser{
			Id:        strconv.Itoa(int(followee.ID)),
			Username:  followee.Followee.Username,
			AvatarUrl: followee.Followee.AvatarUrl,
		})
	}
	return &relation.FollowingListResponse{
		Base: &common.Base{
			Code: proto.Int32(errno.SuccessCode),
			Msg:  errno.SuccessMsg,
		},
		Data: &relation.Data{
			Items: items,
			Total: total,
		},
	}, nil
}

func (*RelationService) ListFollowers(uid uint, ps, pn int32) (*relation.FollowedListResponse, error) {
	followers, total, err := db.FollowerList(uid, ps, pn)
	if err != nil {
		return nil, err
	}
	var items []*common.RelationUser
	for _, followee := range followers {
		items = append(items, &common.RelationUser{
			Id:        strconv.Itoa(int(followee.ID)),
			Username:  followee.Followee.Username,
			AvatarUrl: followee.Followee.AvatarUrl,
		})
	}
	return &relation.FollowedListResponse{
		Base: &common.Base{
			Code: proto.Int32(errno.SuccessCode),
			Msg:  errno.SuccessMsg,
		},
		Data: &relation.Data{
			Items: items,
			Total: total,
		},
	}, nil
}

func (*RelationService) ListFriends(uid uint, ps, pn int32) (*relation.FriendsListResponse, error) {
	friends, total, err := db.FriendsList(uid, ps, pn)
	if err != nil {
		return nil, err
	}
	var items []*common.RelationUser
	for _, friend := range friends {
		items = append(items, &common.RelationUser{
			Id:        strconv.Itoa(int(friend.ID)),
			Username:  friend.Username,
			AvatarUrl: friend.AvatarUrl,
		})
	}
	return &relation.FriendsListResponse{
		Base: &common.Base{
			Code: proto.Int32(errno.SuccessCode),
			Msg:  errno.SuccessMsg,
		},
		Data: &relation.Data{
			Items: items,
			Total: total,
		},
	}, nil
}
