package logic

import (
	"context"
	"errors"

	"alaele/app/user/cmd/rpc/internal/svc"
	"alaele/app/user/cmd/rpc/pb/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type LogoutLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewLogoutLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LogoutLogic {
	return &LogoutLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 注销/退出
func (l *LogoutLogic) Logout(in *user.LogoutReq) (*user.BaseResp, error) {
	// TODO 退出登录，需要删除 token
	user_data, err := l.svcCtx.Model.FindOne(l.ctx, in.UserId)
	if err != nil {
		return nil, err
	}
	if user_data == nil {
		return nil, errors.New("user not found")
	}
	// TODO 删除 token

	return &user.BaseResp{
		Code: 0,
		Msg:  "success",
	}, nil
}
