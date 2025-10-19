// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package logic

import (
	"context"

	"alaele/app/user/cmd/api/internal/svc"
	"alaele/app/user/cmd/api/internal/types"
	"alaele/app/user/cmd/rpc/pb/user"
	"alaele/pkg/tool"

	"github.com/jinzhu/copier"
	"github.com/zeromicro/go-zero/core/logx"
)

type GetProfileLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetProfileLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetProfileLogic {
	return &GetProfileLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetProfileLogic) GetProfile() (resp *types.UserInfo, err error) {
	getUserInfo, err := l.svcCtx.UserRpc.GetProfile(l.ctx, &user.GetProfileReq{
		UserId: tool.GetUserIdFromCtx(l.ctx),
	})
	if err != nil {
		return nil, err
	}

	var userInfo types.UserInfo
	_ = copier.Copy(&resp, getUserInfo)

	return &userInfo, nil
}
