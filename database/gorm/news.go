package database

import (
	"errors"
	"fmt"
	"log/slog"
	"time"

	"post/database/model"

	"gorm.io/gorm"
)

func PostNews(uid int, title, content string) (int, error) {
	now := time.Now()
	news := &model.News{
		UserId:     uid,
		Title:      title,
		Content:    content,
		PostTime:   &now,
		DeleteTime: nil, //写入数据库就是NULL
	}
	err := PostDB.Create(news).Error
	if err != nil {
		slog.Error("PostNews failed", "title", title, "err", err)
		return 0, errors.New("新闻发布失败,请稍后重试")
	}
	return news.Id, nil
}

// 删除新闻实际上是"修改",将DeleteTime设置为当前时间
func DeleteNews(id int) error {
	tx := PostDB.Model(&model.News{}).Where("id = ? and delete_time is null", id).Update("delete_time", time.Now())
	if tx.Error != nil {
		slog.Error("DeleteNews failed", "id", id, "err", tx.Error)
		return errors.New("新闻删除失败,请稍后重试")
	} else {
		if tx.RowsAffected <= 0 {
			return fmt.Errorf("新闻id[%d]不存在", id)
		} else {
			return nil
		}
	}
}

func UpdateNews(id int, title, content string) error {
	tx := PostDB.Model(&model.News{}).Where("id = ? and delete_time is null", id).Updates(map[string]any{
		"title":   title,
		"content": content,
	})
	if tx.Error != nil {
		slog.Error("UpdateNews failed", "id", id, "err", tx.Error)
		return errors.New("新闻修改失败,请稍后重试")
	} else {
		if tx.RowsAffected <= 0 {
			return fmt.Errorf("新闻id[%d]不存在", id)
		} else {
			return nil
		}
	}
}

func GetNewsById(id int) *model.News {
	news := &model.News{Id: id}
	tx := PostDB.Select("*").Where("delete_time is null").First(news)
	if tx.Error != nil {
		if !errors.Is(tx.Error, gorm.ErrRecordNotFound) {
			// 其他错误,记录日志
			slog.Error("GetNewsById failed", "id", id, "err", tx.Error)
		}
		return nil
	}
	news.ViewPostTime = news.PostTime.Format("2006-01-02 15:04:05")
	return news
}

func GetNewsByUid(uid int) []*model.News {
	var news []*model.News
	tx := PostDB.Select("*").Where("delete_time is null and user_id=?", uid).Find(&news)
	if tx.Error != nil {
		slog.Error("GetNewsByUid failed", "uid", uid, "error", tx.Error)
	}
	return news
}

// pageNo从1开始编号
// 返回所有新闻的总数和当前页的新闻列表的切片
func GetNewsByPage(pageNo, pageSize int) (int, []*model.News) {
	var total int64
	err := PostDB.Model(model.News{}).Where("delete_time is null").Count(&total).Error
	if err != nil {
		slog.Error("Get news count failed", "err", err)
		return 0, nil
	}

	var news []*model.News
	// 新闻按发布时间降序排列
	// offset:跳过多少, limit:取多少
	tx := PostDB.Select("*").Where("delete_time is null").Order("create_time desc").Limit(pageSize).Offset((pageNo - 1) * pageSize).Find(&news)
	if tx.Error != nil {
		slog.Error("GetNewsByPage failed", "pageNo", pageNo, "pageSize", pageSize, "err", tx.Error)
	}

	// 处理发布时间格式
	if len(news) > 0 {
		for _, ele := range news {
			ele.ViewPostTime = ele.PostTime.Format("2006-01-02 15:04:05")
		}
	}

	return int(total), news
}
