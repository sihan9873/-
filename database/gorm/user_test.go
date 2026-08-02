package database_test

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	database "post/database/gorm"
	"post/util"
	"testing"
)

func init() {
	// 初始化log
	util.InitSlog("../../log")

	// 先连接数据库,再测试
	// 执行时的相对路径,是相对于执行目录的
	// 测试代码的相对路径是相对于当前测试文件
	database.ConnectPostDB("../../conf", "db", "yaml", "../../log")
}

func hash(pass string) string {
	hasher := md5.New()
	hasher.Write([]byte(pass))
	digset := hasher.Sum(nil)
	return hex.EncodeToString(digset)
}

func TestRegisterUser(t *testing.T) {
	uid, err := database.RegisterUser("dqq", hash("123456"))
	if err != nil {
		t.Fatal(err)
	} else {
		fmt.Printf("注册成功, uid=%d", uid)
	}

	// 重复注册
	uid, err = database.RegisterUser("dqq", hash("123456"))
	if err == nil {
		fmt.Println("重复注册成功")
		t.Fail()
	} else {
		fmt.Printf("注册失败: %s\n", err)
	}
}

func TestLofOffUser(t *testing.T) {
	uid := 1
	// 第一次注销测试时,uid存在,应当注销成功
	err := database.LofOffUser(uid)
	if err != nil {
		t.Fatal(err)
	} else {
		fmt.Printf("注销成功, uid=%d", uid)
	}

	// 第二次注销测试时,uid已删除,应当注销失败
	err = database.LofOffUser(uid)
	if err == nil {
		t.Fatal(err)
	}
}

func TestUpdatePassword(t *testing.T) {
	uid := 1
	oldPassword := hash("123456")
	newPassword := hash("654321")
	err := database.UpdatePassword(uid, oldPassword, newPassword)
	if err != nil {
		t.Fatal(err)
	} else {
		fmt.Printf("修改密码成功, uid=%d, oldPassword=%s, newPassword=%s", uid, oldPassword, newPassword)
	}
}

// go test -v ./database/gorm -run=^TestRegisterUser$ -count=1
// go test -v ./database/gorm -run=^TestLofOffUser$ -count=1
// go test -v ./database/gorm -run=^TestUpdatePassword$ -count=1
