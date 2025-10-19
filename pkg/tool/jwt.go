package tool

import (
	"context"
	"encoding/json"

	"github.com/golang-jwt/jwt/v4"
	"github.com/zeromicro/go-zero/core/logx"
)

var JwtUserIdKey = "JwtUserId"

func GenerateToken(secretKey string, iat, expire int64, userId int64) (string, error) {
	claims := make(jwt.MapClaims)
	claims["exp"] = iat + expire
	claims["iat"] = iat
	claims[JwtUserIdKey] = userId

	token := jwt.New(jwt.SigningMethodHS256)
	token.Claims = claims
	return token.SignedString([]byte(secretKey))
}

func GetUserIdFromCtx(ctx context.Context) int64 {
	var UserId int64
	if json_user_id, ok := ctx.Value(JwtUserIdKey).(json.Number); ok {
		if int64_user_id, err := json_user_id.Int64(); err == nil {
			UserId = int64_user_id
		} else {
			logx.WithContext(ctx).Errorf("GetUserIdFromCtx err: %+v", err)
		}
	}
	return UserId
}
