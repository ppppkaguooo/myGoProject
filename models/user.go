package models

import (
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// 数据结构定义
type User struct {
	gorm.Model // 自动包含: ID, CreatedAt, UpdatedAt, DeletedAt
	Name     string `json:"name"`
	Email    string `json:"email" gorm:"unique"` // 邮箱，唯一索引
	Password string `json:"password"`
}
// 与User相关的方法
// HashPassword 加密密码
func (user *User) HashPassword(password string) error {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	user.Password = string(bytes)
	return nil
}

// CheckPassword 验证密码
func (user *User) CheckPassword(password string) error {
	return bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
}
