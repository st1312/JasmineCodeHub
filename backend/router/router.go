package router

import (
	"accounting-treasure/config"
	"accounting-treasure/handlers"
	"accounting-treasure/middleware"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func Setup(cfg *config.Config) *gin.Engine {
	r := gin.Default()

	// CORS 配置
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: true,
	}))

	api := r.Group("/api/v1")

	// 认证 handler
	authHandler := handlers.NewAuthHandler(cfg)

	// --- 公共路由（无需认证）---
	api.POST("/login", authHandler.Login)

	// 静态文件服务（图片上传）
	r.Static("/uploads", "./uploads")

	// --- 商家端路由（需要认证 + merchant 角色）---
	merchant := api.Group("")
	merchant.Use(middleware.AuthRequired(cfg))
	merchant.Use(middleware.RoleRequired("merchant"))

	// 图片上传
	merchant.POST("/upload", handlers.UploadImage)

	// 商品管理
	merchant.GET("/products", handlers.ListProducts)
	merchant.GET("/products/template", handlers.DownloadProductTemplate)
	merchant.POST("/products/import", handlers.ImportProducts)
	merchant.GET("/products/:id", handlers.GetProduct)
	merchant.POST("/products", handlers.CreateProduct)
	merchant.POST("/products/batch-delete", handlers.BatchDeleteProducts)
	merchant.PUT("/products/:id", handlers.UpdateProduct)
	merchant.PUT("/products/:id/stock-out", handlers.StockOutProduct)
	merchant.DELETE("/products/:id", handlers.DeleteProduct)
	merchant.GET("/products/:id/best-supplier", handlers.GetBestSupplier)

	// 客户管理
	merchant.GET("/customers", handlers.ListCustomers)
	merchant.GET("/customers/:id", handlers.GetCustomer)
	merchant.POST("/customers", handlers.CreateCustomer)
	merchant.PUT("/customers/:id", handlers.UpdateCustomer)
	merchant.DELETE("/customers/:id", handlers.DeleteCustomer)
	merchant.POST("/customers/:id/create-account", handlers.CreateCustomerAccount)
	merchant.GET("/customers/:id/monthly-summary", handlers.GetCustomerMonthlySummary)

	// 交易管理
	merchant.GET("/transactions", handlers.ListTransactions)
	merchant.GET("/transactions/export", handlers.ExportTransactions)
	merchant.POST("/transactions", handlers.CreateTransaction)
	merchant.DELETE("/transactions/:id", handlers.DeleteTransaction)
	merchant.PUT("/transactions/:id/settle", handlers.SettleTransaction)
	merchant.PUT("/transactions/:id/unsettle", handlers.UnsettleTransaction)
	merchant.POST("/transactions/batch-settle", handlers.BatchSettleTransactions)

	// 供货商管理
	merchant.GET("/suppliers", handlers.ListSuppliers)
	merchant.GET("/suppliers/:id", handlers.GetSupplier)
	merchant.POST("/suppliers", handlers.CreateSupplier)
	merchant.PUT("/suppliers/:id", handlers.UpdateSupplier)
	merchant.DELETE("/suppliers/:id", handlers.DeleteSupplier)

	// 报价管理
	merchant.GET("/supplier-products", handlers.ListSupplierProducts)
	merchant.GET("/supplier-products/template", handlers.DownloadQuoteTemplate)
	merchant.POST("/supplier-products/import", handlers.ImportQuotes)
	merchant.POST("/supplier-products/batch-delete", handlers.BatchDeleteSupplierProducts)
	merchant.POST("/supplier-products", handlers.CreateSupplierProduct)
	merchant.PUT("/supplier-products/:id", handlers.UpdateSupplierProduct)
	merchant.DELETE("/supplier-products/:id", handlers.DeleteSupplierProduct)


	// --- 客户端路由（需要认证 + customer 角色）---
	customer := api.Group("/customer")
	customer.Use(middleware.AuthRequired(cfg))
	customer.Use(middleware.RoleRequired("customer"))

	customer.GET("/profile", handlers.GetCustomerProfile)
	customer.GET("/transactions", handlers.GetCustomerTransactions)
	customer.GET("/monthly-summary", handlers.GetMyMonthlySummary)
	customer.PUT("/change-password", handlers.ChangeCustomerPassword)

	return r
}
