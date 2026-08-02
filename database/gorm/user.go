package database

import (
	"log/slog"
	"post/database/model"

	"errors"
	"fmt"

	"github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
)

// 注册用户,由前端传入用户名,密码
// js会执行哈希,把用户原始输入加密后传入
func RegisterUser(name, password string) (int, error) {
	user := model.User{
		Name:     name,
		PassWord: password,
	}
	err := PostDB.Create(&user).Error
	if err != nil {
		// gorm错误处理
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) {
			if mysqlErr.Number == 1062 {
				return 0, fmt.Errorf("用户名[%s]已存在", name)
			}
		}
		// 系统内部错误,添加日志
		slog.Error("RegisterUser failed", "name", name, "error", err)

		// 不要暴露原始错误信息,否则可能会泄露数据库信息
		return 0, errors.New("注册用户失败,请稍后重试")
	}
	return int(user.Id), nil
}

// 退出登录(注销)
func LofOffUser(uid int) error {
	tx := PostDB.Delete(&model.User{Id: uid})
	// 预防系统异常:数据库没连上
	if tx.Error != nil {
		slog.Error("LofOffUser failed", "uid", uid, "error", tx.Error)
		return errors.New("注销用户失败,请稍后重试 ")
	}
	// 业务异常:用户不存在
	if tx.RowsAffected == 0 {
		return fmt.Errorf("注销用户失败, uid %d 不存在", uid)
	}
	return nil
}

// 修改密码,前提是用户登录成功了
// 要传入新,旧密码，uid
func UpdatePassword(uid int, oldPassword, newPassword string) error {
	// 一次修改多列的写法
	// tx := PostDB.Model(&model.User{}).Where("id = ? and password = ?", uid, oldPassword).Updates(map[string]interface{}{
	// 	"password": newPassword,
	// })
	tx := PostDB.Model(&model.User{}).Where("id = ? and password = ?", uid, oldPassword).Update("password", newPassword)
	if tx.Error != nil {
		slog.Error("UpdatePassword failed", "uid", uid, "error", tx.Error)
		return errors.New("修改密码失败,请稍后重试 ")
	} else {
		if tx.RowsAffected == 0 {
			return errors.New("用户id或旧密码不对")
		}
	}
	return nil
}

// 查询用户名
// 在新闻表中存储的是用户id,但需要显示用户名,所以需要查询
func GetUserById(uid int) *model.User {
	user := model.User{Id: uid}
	tx := PostDB.Select("*").First(&user)
	if tx.Error != nil {
		// 系统层错误:数据库没连上,需要打印日志
		// 业务层错误:数据库连上了,但用户不存在
		if !errors.Is(tx.Error, gorm.ErrRecordNotFound) {
			slog.Error("GetUserById failed", "uid", uid, "error", tx.Error)
		}
		return nil
	}
	return &user
}

func GetUserByName(name string) *model.User {
	user := model.User{}
	tx := PostDB.Select("*").Where("name=?", name).First(&user)
	if tx.Error != nil {
		// 系统层错误:数据库没连上,需要打印日志
		// 业务层错误:数据库连上了,但用户不存在
		if !errors.Is(tx.Error, gorm.ErrRecordNotFound) {
			slog.Error("GetUserByName failed", "name", name, "error", tx.Error)
		}
		return nil
	}
	return &user
}
