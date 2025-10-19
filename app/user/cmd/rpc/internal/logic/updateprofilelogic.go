package logic

import (
	"context"
	"errors"

	"alaele/app/user/cmd/rpc/internal/svc"
	"alaele/app/user/cmd/rpc/pb/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateProfileLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUpdateProfileLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateProfileLogic {
	return &UpdateProfileLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 更新用户资料
func (l *UpdateProfileLogic) UpdateProfile(in *user.UpdateProfileReq) (*user.BaseResp, error) {
	// TODO 验证 JWT，只更新自己的资料
	user_data, err := l.svcCtx.Model.FindOne(l.ctx, in.UserId)
	if err != nil {
		return nil, err
	}
	if user_data == nil {
		return nil, errors.New("user not found")
	}

	// TODO 更新资料

	return &user.BaseResp{
		Code: 0,
		Msg:  "success",
	}, nil
}
