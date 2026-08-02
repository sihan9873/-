package main

import (
	"log/slog"
	"os"
	"os/signal"
	database "post/database/gorm"
	handler "post/handler/gin"
	"post/util"
	"syscall"

	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/robfig/cron/v3"
)

// 基于promethus+grafana搭建监控系统
// 程序上线后可能系统错误日志突然增加,或者token调用量猛增(爬虫),服务突然挂了,服务器cpu飙升
// 这些情况都需要监控,及时发现并处理
// 核心是两步:
// 1.把各项数据,运行指标进行上报,写到一个数据库去
// 2.从监控数据库读出来,展示到页面上,并制定走势规则
// 有异常时,结合短信,邮件,电话,IM机器人等系统报警
// 3.收到报警后,需要排查,回到监控系统页面上定位问题,进一步查阅系统日志

func Init() {
	util.InitSlog("./log/post.log")
	database.ConnectPostDB("./conf", "db", "yaml", "./log")

	// 启动定时任务,使用第三方库cron
	crontab := cron.New()
	// 设置定时任务,可以多个
	// * * * * *
	// 代表分秒,时,日,月,周
	// 例如:"30-50/5 * 1,4,8,10-20 1-6 *",表示
	// 每年 1-6月 1,4,8,10-20号 每小时 30-50之间每隔5分钟执行一次
	crontab.AddFunc("*/1 * * * *", database.PingPostDB)
	// 启动
	crontab.Start()
}

// 如何优雅地结束程序?
// ps
// kill -2 ${pid}
// 2是信号,不同信号对应不同的行为
// 进程受到信号可以定义做什么操作再退出
// 由于此函数会阻塞,需要放在单独的协程中
func ListenTermSignal() {
	c := make(chan os.Signal, 1)
	// go进程受到指定信号后,会把信号打到指定channel中
	// 信号2 SIGINT是Ctrl+C,信号15 SIGTERM是kill命令
	// 唯2可以自定义的信号
	signal.Notify(c, syscall.SIGINT, syscall.SIGTERM)
	// 读取channel中的信号,阻塞等待
	sig := <-c
	slog.Info("receive sigbal" + sig.String() + ", going to exit")

	// 退出前善后工作:关闭数据库连接
	database.ClosePostDB()

	// 主动退出(其实也可以不退出)
	os.Exit(0)
}

func main() {
	Init()

	// 由于此函数会阻塞,需要放在单独的协程中
	// 等待信号去结束进程
	go ListenTermSignal()

	engine := gin.Default()

	// 加载静态资源
	engine.Static("/js", "views/js") //在url是访问目录/js相当于访问文件系统中的views/js目录
	engine.Static("/css", "views/css")
	engine.StaticFile("/favicon.ico", "views/img/dqq.png") //在url中访问文件/favicon.ico，相当于访问文件系统中的views/img/dqq.png文件
	engine.LoadHTMLGlob("views/html/*")                    //使用这些.html文件时就不需要加路径了

	// 全局中间件，上报每一个接口的耗时和调用次数
	engine.Use(handler.Metric)
	//Promethus要来访问这个接口
	// 固定写法
	engine.GET("/metrics", func(ctx *gin.Context) {
		promhttp.Handler().ServeHTTP(ctx.Writer, ctx.Request)
	})

	// 定义路由和处理 HTTP 请求
	// 当用户通过浏览器访问 http://域名/login 这个地址（GET 请求）时,
	// 服务器将 login.html 页面作为 HTML 响应返回给浏览器,
	// 让用户看到登录界面
	// 这只影响第一次打开路径,后续的请求,不会调用这个函数
	engine.GET("/login", func(ctx *gin.Context) {
		ctx.HTML(http.StatusOK, "login.html", nil)
	})
	// Auth失败重定向时可能会以post方式请求/login页面
	engine.POST("/login", func(ctx *gin.Context) {
		ctx.HTML(http.StatusOK, "login.html", nil)
	})
	engine.GET("/regist", func(ctx *gin.Context) {
		ctx.HTML(http.StatusOK, "user_regist.html", nil)
	})
	engine.GET("/modify_pass", func(ctx *gin.Context) {
		ctx.HTML(http.StatusOK, "update_pass.html", nil)
	})

	// 登录提交后,由handler处理
	engine.POST("/login/submit", handler.Login)
	engine.POST("/regist/submit", handler.RegistUser)
	engine.POST("/modify_pass/submit", handler.Auth, handler.UpdatePassword)
	engine.GET("/user", handler.GetUserInfo)
	engine.GET("/logout", handler.Logout)

	// 发布新闻
	group := engine.Group("/news")
	// 用户请求网站根目录时,跳转到新闻列表页
	group.GET("", func(ctx *gin.Context) {
		ctx.Redirect(http.StatusMovedPermanently, "news")
	})

	group.GET("/issue", func(ctx *gin.Context) { ctx.HTML(http.StatusOK, "news_issue.html", nil) })
	group.POST("/issue/submit", handler.Auth, handler.PostNews)
	group.GET("/belong", handler.NewsBelong)
	group.GET("/:id", handler.GetNewsById)
	group.GET("/delete/:id", handler.Auth, handler.DeleteNews)
	group.POST("/update", handler.Auth, handler.UpdateNews)

	err := engine.Run("localhost:5678")
	if err != nil {
		panic(err)
	}

}

// go run ./post/
// http://localhost:5678/
