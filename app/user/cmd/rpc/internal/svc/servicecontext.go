package svc

import (
	"alaele/app/user/cmd/rpc/internal/config"
	"alaele/app/user/model"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/zeromicro/go-zero/core/stores/sqlx"
)

type ServiceContext struct {
	Config config.Config
	Model  model.UserModel
}

func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		Config: c,
		Model:  model.NewUserModel(sqlx.NewSqlConn("pgx", c.DB.DataSource), c.Cache),
	}
}
