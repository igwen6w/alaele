package logic

import (
	"context"
	"errors"
	"time"

	"alaele/app/user/cmd/rpc/internal/svc"
	"alaele/app/user/cmd/rpc/pb/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetProfileLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetProfileLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetProfileLogic {
	return &GetProfileLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 获取用户信息
func (l *GetProfileLogic) GetProfile(in *user.GetProfileReq) (*user.UserInfo, error) {
	// TODO 验证 JWT，只返回自己的资料
	user_data, err := l.svcCtx.Model.FindOne(l.ctx, in.UserId)
	if err != nil {
		return nil, err
	}
	if user_data == nil {
		return nil, errors.New("user not found")
	}
	return &user.UserInfo{
		Id:        user_data.Id,
		Phone:     user_data.Phone,
		Nickname:  user_data.Nickname,
		Avatar:    user_data.Avatar,
		CreatedAt: user_data.CreatedAt.Format(time.RFC3339),
	}, nil
}
