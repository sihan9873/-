package model

type User struct {
	Name     string `form:"name" binding:"required,gte=2"`
	PassWord string `form:"pass" binding:"required,len=32"`
}

// 为修改密码创建结构体
type ModifyPassREquest struct {
	// Uid         int    `form:"uid" binding:"required"`
	OldPass string `form:"old_pass" binding:"required,len=32"`
	NewPass string `form:"new_pass" binding:"required,len=32"`
}
