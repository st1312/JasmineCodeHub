package main

import (
	"log"

	"accounting-treasure/config"
	"accounting-treasure/database"
	"accounting-treasure/router"
)

func main() {
	cfg := config.Load()

	// 连接数据库
	database.Connect(cfg)

	// 自动迁移表结构
	database.AutoMigrate()

	// 插入默认数据
	database.SeedDefaultData()

	// 初始化路由
	r := router.Setup(cfg)

	log.Printf("服务启动于端口 %s", cfg.ServerPort)
	if err := r.Run(":" + cfg.ServerPort); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}
