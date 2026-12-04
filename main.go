package main

import (
	"blog/config"
	"fmt"
)

func main() {
	config.InitConfig()

	fmt.Println(config.AppConfig.Database.Dsn)
}
