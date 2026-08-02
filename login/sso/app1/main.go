package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"post/database"
	"post/login/sso"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/rs/xid"
)

const (
	// Session相对于JWT的好处：Server端发现有风险时，随时可以撤回Session，让用户重新登录
	SESSION_KEY_PREFIX = "app1_session_"
)

// 向sso系统验证token是否合法,合法则返回sso用户身份信息
func checkToken(token string) (userName, userId string, valiad bool) {
	resp, err := http.Get("http://" + sso.SSO_URL + "/identify?" + sso.SSO_TOKEN_QUERY_NAME + "=" + token)
	if err != nil {
		log.Println(err)
		valiad = false
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		valiad = false
		return
	}
	var mp map[string]string
	bs, _ := io.ReadAll(resp.Body)
	json.Unmarshal(bs, &mp)
	userId = mp[sso.KEY_OF_UID]
	userName = mp[sso.KEY_OF_NAME]
	valiad = true
	return
}

func Home(ctx *gin.Context) {
	// 先检查cookie有没有携带app_token。
	if cookie, err := ctx.Request.Cookie(sso.APP1_TOKEN_COOKIE_NAME); err == nil {
		sessionID := cookie.Value
		// 根据sessionID去redis中查找对应的sso用户身份信息
		result := database.GetRedisClient().Get(SESSION_KEY_PREFIX + sessionID)
		if result.Err() == nil {
			// 找到对应的sso用户身份信息
			v := result.Val()
			var mp map[string]string
			// 反序列化
			json.Unmarshal([]byte(v), &mp)
			// 根据sso用户身份信息，返回给客户端
			userId := mp[sso.KEY_OF_UID]
			userName := mp[sso.KEY_OF_NAME]
			log.Println("根据app token，身份验证成功")
			ctx.String(200, "这里是app1, 欢迎 "+userName+"["+userId+"]")
			return
		}
	}

	// 没有app_token, 就从sso系统获取app_token
	// 从cookie或者query参数时获得sso_token
	var token string
	if cookie, err := ctx.Request.Cookie(sso.SSO_TOKEN_COOKIE_NAME); err == nil {
		token = cookie.Value
	} else {
		token = ctx.Query(sso.SSO_TOKEN_QUERY_NAME)
	}
	// log.Println("token", token)
	//如果client携带了sso_token
	if len(token) > 0 {
		userName, userId, valid := checkToken(token)
		if valid { //sso_token合法
			log.Println("根据sso token，身份验证成功")
			// 因为sso_token可能来自query参数, 仍需确保sso_token在客户端的cookie中
			ctx.SetCookie(
				sso.SSO_TOKEN_COOKIE_NAME,
				token,
				sso.SSO_TOKEN_LIFE,
				"/",
				"localhost",
				false,
				true,
			)
			// 生成app_token, 并返回给客户端
			sessionID := xid.New().String() //生成一个随机的字符串
			ctx.SetCookie(
				sso.APP1_TOKEN_COOKIE_NAME,
				sessionID,
				sso.APP_TOKEN_LIFE,
				"/",
				"localhost",
				false,
				true,
			)
			info, _ := json.Marshal(map[string]string{sso.KEY_OF_UID: userId, sso.KEY_OF_NAME: userName})
			//key是sessionID, value是sso的用户身份信息
			// 将sso用户身份信息存储到redis中, 以便后续验证app_token时使用
			database.GetRedisClient().Set(SESSION_KEY_PREFIX+sessionID, string(info), sso.APP_TOKEN_LIFE*time.Second)
			ctx.String(200, "这里是app1, 欢迎 "+userName+"["+userId+"]")
			return
		} else { //sso_token非法，可能是过期了
			// 清除sso_token
			ctx.SetCookie(
				sso.SSO_TOKEN_COOKIE_NAME,
				"",
				-1, //删除cookie
				"/",
				"localhost",
				false,
				true,
			)
			// 重定向到sso系统登录页面, 登录成功后会跳转回来
			url := "http://" + sso.SSO_URL + "/login?service=" + sso.APP1_URL + "/home"
			// log.Println("redirect to " + url)
			ctx.Redirect(http.StatusFound, url)
			return
		}
	} else {
		url := "http://" + sso.SSO_URL + "/login?service=" + sso.APP1_URL + "/home"
		// log.Println("redirect to " + url)
		ctx.Redirect(http.StatusFound, url)
		return
	}
}

func main() {
	engine := gin.Default()
	// 访问受限资源"/home"时,需要先登录sso系统,登录成功后会跳转回来
	engine.GET("/home", Home)
	if err := engine.Run(sso.APP1_URL); err != nil {
		panic(err)
	}
}

// go run ./login/sso/app1
