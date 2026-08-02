package model

// 默认结构体名称是表名+s
// 所以此处需要重写TableName方法，指定表名为user
// 或者在创建数据库连接时,配置gorm里,指定SingularTable为true
// 见gorm/connection.go的CreateConnection方法
type User struct {
	Id       int `gorm:"primaryKey"`
	Name     string
	PassWord string `gorm:"column:password"`
}

// func (u *User) GetTableName() string {
// 	return "user"
// }
