package handler

import (
	"log/slog"
	"net/http"
	database "post/database/gorm"
	"post/handler/model"
	"post/util"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	COOKIE_LIFE = 7 * 86400
)

func RegistUser(ctx *gin.Context) {
	// 通过参数绑定获取前端传入的用户名,密码,可以同时完成校验,比较方便
	var user model.User
	err := ctx.ShouldBind(&user)
	if err != nil {
		ctx.String(http.StatusBadRequest, util.BindErrMsg(err))
		return
	}

	_, err = database.RegisterUser(user.Name, user.PassWord)
	if err != nil {
		ctx.String(http.StatusBadRequest, err.Error())
		return
	}

	ctx.Status(200)
}

// 登录
// 逻辑:根据用户名,密码,能否在数据库中找到对应的用户,有则登录成功,否则登录失败
// 登陆成功后,后端会给浏览器发送一个cookie,cookie中包含用户id,用户id可以用来后续的请求
func Login(ctx *gin.Context) {
	// 通过参数绑定获取前端传入的用户名
	var user model.User
	err := ctx.ShouldBind(&user)
	if err != nil {
		ctx.String(http.StatusBadRequest, util.BindErrMsg(err))
		return
	}

	// 查库,尽量使用有索引的列
	user2 := database.GetUserByName(user.Name)
	if user2 == nil {
		// 给前端返回一个比较友好的错误信息
		ctx.String(http.StatusBadRequest, "用户名不存在")
		return
	}
	if user2.PassWord != user.PassWord {
		ctx.String(http.StatusBadRequest, "密码错误")
		return
	}

	// 状态码也可以不写
	// ctx.Status(200)
	// 返回cookie
	// localhost表示只回传给localhost,其他域名不能访问
	// httpOnly为true表示只能通过http请求,不能通过js等其他方式获取,修改
	// ctx.SetCookie("uid", strconv.Itoa(user2.Id), 86400, "/", "localhost", false, true)

	// 登录成功,返回cookie,用JWT加密
	header := util.DefaultHeader
	payload := util.JwtPayload{ //payload以明文形式编码在token中，server用自己的密钥可以校验该信息是否被篡改过
		Issue:       "news",
		IssueAt:     time.Now().Unix(),                                //因为每次的IssueAt不同，所以每次生成的token也不同
		Expiration:  time.Now().Add(COOKIE_LIFE * time.Second).Unix(), //7天后过期
		UserDefined: map[string]any{UID_IN_TOKEN: user2.Id},           //用户自定义字段。如果token里包含敏感信息，请结合https使用
	}
	// 调用util.GenJWT生成token
	if token, err := util.GenJWT(header, payload, KeyConfig.GetString("secret")); err != nil {
		slog.Error("生成token失败", "error", err)
		ctx.String(http.StatusInternalServerError, "token生成失败")
	} else {
		//response header里会有一条 Set-Cookie: jwt=xxx; other_key=other_value，浏览器后续请求会自动把同域名下的cookie再放到request header里来，即request header里会有一条Cookie: jwt=xxx; other_key=other_value
		ctx.SetCookie(
			COOKIE_NAME,
			token,       //注意：受cookie本身的限制，这里的token不能超过4K
			COOKIE_LIFE, //maxAge，cookie的有效时间，时间单位秒。如果不设置过期时间，默认情况下关闭浏览器后cookie被删除
			"/",         //path，cookie存放目录
			"localhost", //cookie从属的域名,不区分协议和端口。如果不指定domain则默认为本host(如b.a.com)，如果指定的domain是一级域名(如a.com)，则二级域名(b.a.com)下也可以访问。访问登录页面时必须用http://localhost:5678/login，而不能用http://127.0.0.1:5678/login，否则浏览器不会保存这个cookie
			false,       //是否只能通过https访问
			true,        //设为false,允许js修改这个cookie（把它设为过期）,js就可以实现logout。如果为true，则需要由后端来重置过期时间
		)
	}

}

// 退出登录
func Logout(ctx *gin.Context) {
	// 退出逻辑:设置无效的cookie,过期时间为过去
	ctx.SetCookie("uid", "", -1, "/", "localhost", false, true)
}

func UpdatePassword(ctx *gin.Context) {
	// (main.go)engine.POST("/modify_pass/submit", handler.Auth, handler.UpdatePassword)
	// 在此函数运行前,会进入Auth中间件,从ctx中获取uid并验证是否登录
	// 从而保证这个函数可以从ctx中得到uid
	var req model.ModifyPassREquest
	err := ctx.ShouldBind(&req)
	if err != nil {
		ctx.String(http.StatusBadRequest, util.BindErrMsg(err))
		return
	}

	// 用户并不知道uid,需要在登陆后从cookie中获取
	// 也就是说,如果没登陆,获取不了cookie,就无法修改密码
	uid := GetUidFromCookie(ctx)
	if uid <= 0 {
		ctx.String(http.StatusBadRequest, "请先登录")
		return
	}

	err = database.UpdatePassword(uid, req.OldPass, req.NewPass)
	if err != nil {
		ctx.String(http.StatusBadRequest, err.Error())
		return
	}

	ctx.Status(200)
}

func GetUidFromCookie(ctx *gin.Context) int {
	for _, cookie := range ctx.Request.Cookies() {
		if cookie.Name == "uid" {
			uid, err := strconv.Atoi(cookie.Value)
			if err == nil {
				return uid
			}
		}
	}
	return 0
}

func GetUserInfo(ctx *gin.Context) {
	loginUid := GetLoginUid(ctx)
	if loginUid > 0 { //成功从cookie里拿到了登录者的user id
		user := database.GetUserById(loginUid)
		if user != nil {
			slog.Info("GetUserInfo", "uid", user.Id, "name", user.Name)
			ctx.JSON(http.StatusOK, user) //返回用户信息
			return
		}
	}
	ctx.JSON(http.StatusOK, model.User{})
}
