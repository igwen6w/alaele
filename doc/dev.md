# 开发文档

## 数据库迁移

使用 golang-migrate 管理数据库迁移

生成迁移文件

```shell
migrate create -ext sql -dir app/user/migration -seq init_user
```

本地运行迁移

```shell
migrate -path app/user/migration -database "$PGX_DSN" up
```

本地运行回滚

```shell
migrate -path app/user/migration -database "$PGX_DSN" down 1
```

## 生成数据模型

```shell
goctl model pg datasource \ 
--url="$PGX_DSN" \ 
--dir="./app/user/model" \ 
--cache=true \
--table="user"
```

## RPC 开发

### 创建配置文件

```yaml
Name: user.rpc
ListenOn: 0.0.0.0:8080
Etcd:
  Hosts:
  - 127.0.0.1:2379
  Key: user.rpc
DB:
  DataSource: postgres://go-zero:mjXD5K5ckxBrsmjp@127.0.0.1:5432/go-zero
  DriverName: postgres
Cache:
  - Host: localhost:6379
```

### 修改 rpc/internal/config/config.go

```go
package config

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/sqlx"
	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	zrpc.RpcServerConf
	Cache cache.CacheConf
	DB    sqlx.SqlConf
}
```

### 修改 rpc/internal/svc/servicecontext.go

```go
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
```

### 编写业务逻辑

修改 rpc/internal/logic/loginlogic.go 等逻辑文件

## API 开发

### 创建 api 文件

```shell
goctl api -o user.api
```

编辑文件 app/user/cmd/api/user.api

### 使用 goctl 生成 API Gateway 代码

```shell
goctl api go -api user.api -dir .
```