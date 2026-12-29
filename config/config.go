package config

import (
	"errors"
	"log"

	"github.com/spf13/viper"
)

type Config struct {
	App struct {
		Name string
		Port string
	}

	Database struct {
		Dsn string
	}

	Session struct {
		Secret string
	}
}

// AppConfig 全局配置
var AppConfig *Config

// InitConfig 初始化配置
func InitConfig() {
	viper.SetConfigName("config")
	viper.SetConfigType("yml")
	viper.AddConfigPath("./config")

	if err := viper.ReadInConfig(); err != nil {
		log.Fatalf("read config file : %v", err)
	}

	viper.SetConfigName("config.local")
	AppConfig = &Config{}
	if err := viper.MergeInConfig(); err != nil {
		var notfound viper.ConfigFileNotFoundError
		if !errors.As(err, &notfound) {
			log.Fatalf("merge config file : %v", err)
		}
	}

	viper.BindEnv("session.secret", "BLOG_SESSION_SECRET")

	AppConfig = &Config{}
	if err := viper.Unmarshal(AppConfig); err != nil {
		log.Fatalf("unmarshal config file : %v", err)
	}
	if AppConfig.Session.Secret == "" {
		log.Fatal("session secret not set")
	}
}
