// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package svc

import (
	"alaele/app/user/cmd/api/internal/config"
	"alaele/app/user/cmd/rpc/userclient"

	"github.com/zeromicro/go-zero/zrpc"
)

type ServiceContext struct {
	Config  config.Config
	UserRpc userclient.User
}

func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		Config:  c,
		UserRpc: userclient.NewUser(zrpc.MustNewClient(c.UserRpc)),
	}
}
