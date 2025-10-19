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

type LogoutLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewLogoutLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LogoutLogic {
	return &LogoutLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *LogoutLogic) Logout() (resp *types.BaseResp, err error) {
	rpcResp, err := l.svcCtx.UserRpc.Logout(l.ctx, &user.LogoutReq{
		UserId: tool.GetUserIdFromCtx(l.ctx),
	})
	if err != nil {
		return nil, err
	}

	var baseResp types.BaseResp
	_ = copier.Copy(&baseResp, rpcResp)

	return &baseResp, nil
}
