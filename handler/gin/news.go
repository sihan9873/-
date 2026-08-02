package handler

import (
	"net/http"

	"log/slog"
	database "post/database/gorm"
	"post/handler/model"
	"post/util"

	"strconv"

	"github.com/gin-gonic/gin"
)

func PostNews(ctx *gin.Context) {
	// main.go中:
	// group.POST("/issue/submit", handler.Auth, handler.PostNews)
	// 从ctx中获取登录的uid
	loginUid := ctx.Value(UID_IN_CTX).(int)

	// 从请求参数中获取新闻标题和内容
	var news model.News
	if err := ctx.ShouldBindQuery(&news); err != nil {
		ctx.String(http.StatusBadRequest, util.BindErrMsg(err))
		return
	}

	// 把新闻写入数据库
	id, err := database.PostNews(loginUid, news.Title, news.Content)
	if err != nil {
		ctx.String(http.StatusBadRequest, err.Error())
		return
	}

	// 把写成功的新闻id返回给前端
	// 因为新闻发布成功后,前端需要跳转到新闻详情页
	ctx.JSON(http.StatusOK, gin.H{"id": id})
}

// 新闻详情页
func GetNewsById(ctx *gin.Context) {
	// 前端通过url传递新闻id
	// 从ctx参数中获取新闻id
	idStr := ctx.Param("id")

	if id, err := strconv.Atoi(idStr); err != nil || id <= 0 {
		ctx.String(http.StatusBadRequest, "非法的新闻id")
		return
	} else {
		// 从数据库中查询新闻
		news := database.GetNewsById(id)
		if news == nil {
			ctx.Status(http.StatusNotFound)
			return
		}

		// 从数据库中查询发布者,并写入新闻结构体
		user := database.GetUserById(news.UserId)
		if user != nil {
			news.UserName = user.Name
		}

		// 把新闻返回给前端
		// news.html需要news结构体传入的信息
		ctx.HTML(http.StatusOK, "news.html", news)
		return

	}
}

// 删除新闻
func DeleteNews(ctx *gin.Context) {
	loginUid := ctx.Value(UID_IN_CTX).(int)
	// 在新闻详情页进行删除
	// 所以也是从ctx参数中获取新闻id
	idStr := ctx.Param("id")

	if id, err := strconv.Atoi(idStr); err != nil || id <= 0 {
		ctx.String(http.StatusBadRequest, "非法的新闻id")
		return
	} else {
		// 检验登录,且是发布者
		if !newsBelongUser(id, loginUid) {
			ctx.String(http.StatusForbidden, "无权限删除")
			return
		}

		// 从数据库删除
		err = database.DeleteNews(id)
		if err != nil {
			ctx.String(http.StatusInternalServerError, err.Error())
			return
		}
		ctx.Status(http.StatusOK)
	}
}

// 修改新闻
func UpdateNews(ctx *gin.Context) {
	// 从ctx中获取登录的uid
	loginUid := ctx.Value(UID_IN_CTX).(int)

	// 从请求参数中获取修改后新闻id和标题、内容
	var news model.News
	err := ctx.ShouldBindQuery(&news)
	if err != nil {
		ctx.String(http.StatusBadRequest, util.BindErrMsg(err))
		return
	}

	// 检验新闻id是否合法
	if news.Id <= 0 {
		ctx.String(http.StatusBadRequest, "非法的新闻id")
		return
	}

	// 检验登录,且是发布者
	if !newsBelongUser(news.Id, loginUid) {
		ctx.String(http.StatusForbidden, "无权限修改")
		return
	}

	// 调用数据库的修改函数
	err = database.UpdateNews(news.Id, news.Title, news.Content)
	if err != nil {
		ctx.String(http.StatusInternalServerError, err.Error())
		return
	}
	ctx.Status(http.StatusOK)

}

// 新闻列表页,用于分页查询
func NewsList(ctx *gin.Context) {
	// 从url后面获取分页参数page信息
	PageNo, err1 := strconv.Atoi(ctx.DefaultQuery("page_no", "1"))
	PagePageSize, err2 := strconv.Atoi(ctx.DefaultQuery("page_size", "3"))
	if err1 != nil || err2 != nil {
		ctx.String(http.StatusBadRequest, "page参数不合法")
		return
	}

	// 从数据库中查询新闻列表及总条数
	total, news := database.GetNewsByPage(PageNo, PagePageSize)
	if total < len(news) {
		ctx.String(http.StatusInternalServerError, "出错了")
		return
	}

	for _, ele := range news {
		// 查询发布者及其用户名
		user := database.GetUserById(ele.UserId)
		if user != nil {
			ele.UserName = user.Name
		} else {
			slog.Warn("Gcould not get name of user", "uid", ele.UserId)
		}
	}

	ctx.HTML(http.StatusOK, "news_list.html", gin.H{"total": total, "data": news, "page": PageNo})

}

// 判断一个新闻是否是由当前登录用户发布的
// 从jwt里解析出uid，判断news id是否属于uid
func NewsBelong(ctx *gin.Context) {
	newsId := ctx.Query("id") //新闻id
	nid, err := strconv.Atoi(newsId)
	if err != nil {
		ctx.String(http.StatusBadRequest, "invalid news id")
		return
	}

	loginUid := GetLoginUid(ctx)
	if newsBelongUser(nid, loginUid) {
		ctx.String(http.StatusOK, "true") //新闻的作者id就是当前登录者的uid
	} else {
		ctx.String(http.StatusOK, "false")
	}
}

// 判断新闻nid是否是用户uid发布的
func newsBelongUser(nid, uid int) bool {
	news := database.GetNewsById(nid)
	if news == nil {
		return false
	}
	return news.UserId == uid
}
