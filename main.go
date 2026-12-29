package main

import (
	"blog/config"
	"blog/internal/model"
	"blog/internal/router"
	"flag"
	"log"
	"os"

	"golang.org/x/crypto/bcrypt"
)

func createAdmin() {
	var n int64
	if err := config.DB.Model(&model.User{}).Count(&n).Error; err != nil {
		log.Fatal(err)
	}

	if n > 0 {
		log.Fatal("管理员已存在")
		return
	}

	password := os.Getenv("ADMIN_PASSWORD")

	if password == "" {
		password = "admin123"
		log.Println("当前使用默认密码admin123")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Fatal(err)
	}

	user := model.User{Username: "admin", PasswordHash: string(hash)}

	if err := config.DB.Create(&user).Error; err != nil {
		log.Fatal(err)
	}

	log.Println("管理员创建成功")
}

func main() {
	initAdmin := flag.Bool("init-admin", false, "init admin")
	flag.Parse()

	config.InitConfig()

	if err := config.InitDB(); err != nil {
		log.Fatal(err)
	}

	if *initAdmin {
		createAdmin()
	}

	r := router.New()

	if err := r.Run(config.AppConfig.App.Port); err != nil {
		log.Fatal(err)
	}

}
