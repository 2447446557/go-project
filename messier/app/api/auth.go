package api

import (
	"messier/app/model"
	"messier/app/service"
	"messier/app/util/tools"
	"messier/app/util/zcache/api"

	"github.com/gogf/gf/util/gconv"

	"github.com/goflyfox/gtoken/gtoken"
	"github.com/gogf/gf/crypto/gmd5"
	"github.com/gogf/gf/encoding/gjson"
	"github.com/gogf/gf/frame/g"
	"github.com/gogf/gf/net/ghttp"
	"github.com/gogf/gf/os/gcache"
	"github.com/gogf/gf/util/gvalid"
)

type auth struct {
	api.CommonBase
}

var (
	Auth       = new(auth)
	MultiLogin = g.Cfg().GetBool("gToken.core.MultiLogin")
	GfToken    = &gtoken.GfToken{
		CacheMode:        g.Cfg().GetInt8("gToken.core.CacheMode"),
		CacheKey:         g.Cfg().GetString("gToken.core.CacheKey"),
		Timeout:          g.Cfg().GetInt("gToken.core.Timeout"),
		MaxRefresh:       g.Cfg().GetInt("gToken.core.MaxRefresh"),
		TokenDelimiter:   g.Cfg().GetString("gToken.core.TokenDelimiter"),
		EncryptKey:       g.Cfg().GetBytes("gToken.core.EncryptKey"),
		AuthFailMsg:      g.Cfg().GetString("gToken.core.AuthFailMsg"),
		MultiLogin:       MultiLogin,
		LoginPath:        "/login",
		LoginBeforeFunc:  Auth.login,
		LoginAfterFunc:   Auth.loginAfter,
		LogoutPath:       "/logout",
		AuthExcludePaths: g.SliceStr{"/login"},
		AuthAfterFunc:    Auth.authAfterFunc,
		LogoutBeforeFunc: Auth.loginOut,
	}
)

//后台用户登陆验证
func (c *auth) login(r *ghttp.Request) (string, interface{}) {
	var ctx = r.GetCtx()
	var apiReq *model.LoginParamsReq
	if err := r.Parse(&apiReq); err != nil {
		c.FailJsonExit(r, err.(gvalid.Error).Current().Error())
	}
	//判断验证码是否正确
	//debug := genv.GetWithCmd("gf.debug")
	//if debug.Int() != 1 {
	//	if !commonService.Captcha.VerifyString(apiReq.VerifyKey, apiReq.VerifyCode) {
	//		c.FailJson(true, r, "验证码输入错误")
	//	}
	//}
	ip := tools.GetClientIp(r)
	userAgent := r.Header.Get("User-Agent")
	if user, err := service.SysUser.GetAdminUserByUsernamePassword(ctx, apiReq); err != nil {
		//保存日志（异步）
		service.SysLoginLog.Invoke(&model.LoginLogParams{
			Status:    0,
			Username:  apiReq.Username,
			Ip:        ip,
			UserAgent: userAgent,
			Msg:       err.Error(),
			Module:    "系统后台",
		})
		c.FailJsonExit(r, err.Error())
	} else if user != nil {
		r.SetParam("userInfo", user)
		//更新用户登录记录 写入日志信息
		service.SysUser.UpdateLoginInfo(user.Id, apiReq.Username, ip, userAgent, "登录成功", "系统后台")
		var keys string
		//if MultiLogin {
		//	keys = gconv.String(user.Id) + "-" + gmd5.MustEncryptString(user.UserName) + gmd5.MustEncryptString(user.UserPassword+ip)
		//} else {
		//	keys = gconv.String(user.Id) + "-" + gmd5.MustEncryptString(user.UserName) + gmd5.MustEncryptString(user.UserPassword)
		//}
		keys = gconv.String(user.Id) + "-" + gmd5.MustEncryptString(user.UserName) + gmd5.MustEncryptString(user.UserPassword)
		return keys, user
	}
	return "", nil
}

//登录成功返回
func (c *auth) loginAfter(r *ghttp.Request, respData gtoken.Resp) {
	if !respData.Success() {
		r.Response.WriteJson(respData)
	} else {
		token := respData.GetString("token")
		var userInfo *model.LoginUserRes
		r.GetParamVar("userInfo").Struct(&userInfo)
		c.SusJsonExit(r, g.Map{
			"token": token,
		})
	}
}

//gToken验证后返回
func (c *auth) authAfterFunc(r *ghttp.Request, respData gtoken.Resp) {
	if r.Method == "OPTIONS" || respData.Success() {
		r.Middleware.Next()
	} else {
		c.JsonExit(r, respData.Code, "用户信息验证失败")
	}
}

//后台退出登陆
func (c *auth) loginOut(r *ghttp.Request) bool {
	return true
}

// UserIsOnline 判断用户是否在线
func (c *auth) UserIsOnline(token string) bool {
	uuid, userKey := c.GetUuidUserKeyByToken(token)
	cacheKey := GfToken.CacheKey + userKey
	switch GfToken.CacheMode {
	case gtoken.CacheModeCache:
		userCacheValue, _ := gcache.Get(cacheKey)
		if userCacheValue == nil {
			return false
		}
		return true
	case gtoken.CacheModeRedis:
		var userCache g.Map
		userCacheJson, err := g.Redis().Do("GET", cacheKey)
		if err != nil {
			g.Log().Error("[GToken]zcache get error", err)
			return false
		}
		if userCacheJson == nil {
			return false
		}
		err = gjson.DecodeTo(userCacheJson, &userCache)
		if err != nil {
			g.Log().Error("[GToken]zcache get json error", err)
			return false
		}
		if uuid != userCache["uuid"] {
			return false
		}
		return true
	}
	return false
}

// GetUuidUserKeyByToken 通过token获取uuid和userKey
func (c *auth) GetUuidUserKeyByToken(token string) (uuid, userKey string) {
	decryptToken := GfToken.DecryptToken(token)
	if !decryptToken.Success() {
		return
	}
	userKey = decryptToken.GetString("userKey")
	uuid = decryptToken.GetString("uuid")
	return
}
