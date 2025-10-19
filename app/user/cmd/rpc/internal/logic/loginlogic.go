package logic

import (
	"context"
	"errors"
	"time"

	"alaele/app/user/cmd/rpc/internal/svc"
	"alaele/app/user/cmd/rpc/pb/user"

	"github.com/zeromicro/go-zero/core/logx"
)

type LoginLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginLogic {
	return &LoginLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 登录或注册用户
func (l *LoginLogic) Login(in *user.LoginReq) (*user.LoginResp, error) {
	user_data, err := l.svcCtx.Model.FindOneByPhone(l.ctx, in.Phone)
	if err != nil {
		return nil, err
	}
	// TODO 用户不存在时需要注册用户
	if user_data == nil {
		return nil, errors.New("user not found")
	}
	return &user.LoginResp{
		Token: "todo: generate token",
		User: &user.UserInfo{
			Id:        user_data.Id,
			Phone:     user_data.Phone,
			Nickname:  user_data.Nickname,
			Avatar:    user_data.Avatar,
			CreatedAt: user_data.CreatedAt.Format(time.RFC3339),
		},
	}, nil
}
