package database

import (
	"fmt"
	"log"

	"accounting-treasure/config"
	"accounting-treasure/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func Connect(cfg *config.Config) {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable TimeZone=Asia/Shanghai",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName,
	)

	var err error
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Warn),
	})
	if err != nil {
		log.Fatalf("数据库连接失败: %v", err)
	}

	log.Println("数据库连接成功 - PostgreSQL")
}

func AutoMigrate() {
	err := DB.AutoMigrate(
		&models.User{},
		&models.Customer{},
		&models.Product{},
		&models.Transaction{},
		&models.Supplier{},
		&models.SupplierProduct{},
	)
	if err != nil {
		log.Fatalf("数据库迁移失败: %v", err)
	}
	log.Println("数据库迁移完成")
}

// SeedDefaultData 插入默认数据
func SeedDefaultData() {
	var count int64

	DB.Model(&models.User{}).Where("username = ?", "admin").Count(&count)
	if count == 0 {
		adminUser := models.User{
			Username: "admin",
			Password: "123456",
			Role:     "merchant",
		}
		if err := DB.Create(&adminUser).Error; err != nil {
			log.Printf("创建默认管理员失败: %v", err)
		} else {
			log.Println("默认商家管理员 admin/123456 已创建")
		}
	}

	DB.Model(&models.Customer{}).Where("phone = ?", "13800138000").Count(&count)
	if count == 0 {
		customer := models.Customer{
			Name:    "测试客户",
			Phone:   "13800138000",
			Address: "广东省深圳市南山区",
		}
		if err := DB.Create(&customer).Error; err != nil {
			log.Printf("创建测试客户失败: %v", err)
			return
		}

		customerUser := models.User{
			Username:   "13800138000",
			Password:   "123456",
			Role:       "customer",
			CustomerID: &customer.ID,
		}
		if err := DB.Create(&customerUser).Error; err != nil {
			log.Printf("创建测试客户登录账号失败: %v", err)
		} else {
			log.Println("测试客户 13800138000/123456 已创建")
		}
	}
}
