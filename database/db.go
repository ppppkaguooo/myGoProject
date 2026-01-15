package database

import (
	"example/hello/models"
	"log"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func Connect() error {
	var err error

	log.Println("正在连接数据库...")

	// MySQL 连接字符串
	dsn := "root:password@tcp(localhost:3306)/auth_db?charset=utf8mb4&parseTime=True&loc=Local"

	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Printf("数据库连接失败: %v", err)
		return err
	}
	log.Println("数据库连接成功！")

	log.Println("正在创建表结构...")
	// 自动创建表结构
	DB.AutoMigrate(&models.User{})
	log.Println("表结构创建完成！")

	return nil
}
