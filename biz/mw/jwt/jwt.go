package jwt

import (
	"context"
	"llab4/biz/model/basic/user"
	"llab4/biz/service"
	"llab4/pkg/errno"
	"time"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/cloudwego/hertz/pkg/common/hlog"
	"github.com/cloudwego/hertz/pkg/common/utils"
	"github.com/cloudwego/hertz/pkg/protocol"
	"github.com/cloudwego/hertz/pkg/protocol/consts"
	"github.com/hertz-contrib/jwt"
)

var (
	AuthJwt    *jwt.HertzJWTMiddleware
	RefreshJwt *jwt.HertzJWTMiddleware
	identity   = "uid"
)

func Init() {
	AuthJwt, _ = jwt.New(&jwt.HertzJWTMiddleware{
		Timeout:     2 * time.Hour,
		MaxRefresh:  7 * 24 * time.Hour,
		Key:         []byte("lab4"),
		TokenLookup: "header: Authorization",
		IdentityKey: identity,
		Authenticator: func(ctx context.Context, c *app.RequestContext) (interface{}, error) {
			var UserLogin user.UserLoginRequest
			err := c.BindAndValidate(&UserLogin)
			if err != nil {
				return nil, err
			}
			userService := service.NewUserService(ctx, c)

			uid, err := userService.UserLogin(UserLogin.Username, UserLogin.Password)
			if err != nil {
				return nil, err
			}
			c.Set(identity, uid)
			return uid, nil
		},

		PayloadFunc: func(data interface{}) jwt.MapClaims {
			uid, ok := data.(uint)
			if ok {
				return jwt.MapClaims{
					identity: uid,
				}
			}
			return jwt.MapClaims{}
		},
		LoginResponse: func(ctx context.Context, c *app.RequestContext, code int, token string, expire time.Time) {
			c.Set("token", token)
			v, _ := c.Get(identity)
			uid := v.(uint)
			refreshToken, refreshExpire, err := RefreshJwt.TokenGenerator(uid)

			if err != nil {
				return
			}

			maxAge := int(time.Until(refreshExpire).Seconds())
			c.SetCookie("refresh_token", refreshToken, maxAge, "/", "", protocol.CookieSameSiteNoneMode, true, true)

		},
		Authorizator: func(data interface{}, ctx context.Context, c *app.RequestContext) bool {
			if v, ok := data.(float64); ok {
				uid := uint(v)
				c.Set("current_user_id", uid)
				hlog.CtxInfof(ctx, "Token is verified clientIP: "+c.ClientIP())
				return true
			}
			return false
		},

		// Validation failed, build the message
		HTTPStatusMessageFunc: func(e error, ctx context.Context, c *app.RequestContext) string {
			return e.Error()
		},

		Unauthorized: func(ctx context.Context, c *app.RequestContext, code int, message string) {
			c.JSON(consts.StatusOK, utils.H{
				"code":    errno.AuthorizationFailedErrCode,
				"message": errno.AuthorizationFailedErrMsg,
			})
		},
	})
	RefreshJwt, _ = jwt.New(&jwt.HertzJWTMiddleware{
		Timeout:     7 * 24 * time.Hour,
		Key:         []byte("reLab4"),
		TokenLookup: "cookie: refresh_token",
		IdentityKey: identity,
		PayloadFunc: func(data interface{}) jwt.MapClaims {
			uid, ok := data.(uint)
			if ok {
				return jwt.MapClaims{
					identity: uid,
				}
			}
			return jwt.MapClaims{}
		},
	})
}
