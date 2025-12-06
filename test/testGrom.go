package main

import (
	"log"
	"project/models"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func gin_grom() {
	// 数据库连接
	dsn := "root:root@tcp(127.0.0.1:3306)/project01?charset=utf8mb4&parseTime=true&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("failed to connect to database: ", err)
	}

	// 自动迁移，确保表结构与模型同步
	// err = db.AutoMigrate(&models.UserBasic{})
	// err = db.AutoMigrate(&models.Message{})
	err = db.AutoMigrate(&models.Contact{})
	err = db.AutoMigrate(&models.GroupBasic{})

	if err != nil {
		log.Fatal("failed to migrate database: ", err)
	}

	// 创建用户
	// user := &models.UserBasic{
	// 	Name: "zhangsan", // 给字段赋值，确保插入时不会空值
	// }
	// err = db.Create(user).Error
	// if err != nil {
	// 	log.Fatal("failed to create user: ", err)
	// }

	// // 读取用户
	// var retrievedUser models.UserBasic
	// result := db.First(&retrievedUser, 1) // 查找主键为 1 的用户
	// if result.Error != nil {
	// 	log.Fatal("failed to find user: ", result.Error)
	// }
	// fmt.Println("Found user:", retrievedUser)

	// // 更新用户密码
	// err = db.Model(&retrievedUser).Update("PassWord", "123131").Error
	// if err != nil {
	// 	log.Fatal("failed to update password: ", err)
	// }
	// fmt.Println("Password updated successfully")
}
