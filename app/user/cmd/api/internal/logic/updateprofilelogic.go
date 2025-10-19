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

type UpdateProfileLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateProfileLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateProfileLogic {
	return &UpdateProfileLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateProfileLogic) UpdateProfile(req *types.UpdateProfileReq) (resp *types.BaseResp, err error) {
	rpcResp, err := l.svcCtx.UserRpc.UpdateProfile(l.ctx, &user.UpdateProfileReq{
		UserId:   tool.GetUserIdFromCtx(l.ctx),
		Nickname: req.Nickname,
		Avatar:   req.Avatar,
	})
	if err != nil {
		return nil, err
	}

	var baseResp types.BaseResp
	_ = copier.Copy(&baseResp, rpcResp)

	return &baseResp, nil
}
