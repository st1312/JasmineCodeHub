package models

import "time"

// User 统一用户表
type User struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	Username   string    `gorm:"uniqueIndex;not null;size:50" json:"username"`
	Password   string    `gorm:"not null;size:255" json:"-"`
	Role       string    `gorm:"not null;size:20" json:"role"` // 'merchant' 或 'customer'
	CustomerID *uint     `json:"customer_id,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}

// Customer 客户详细信息表
type Customer struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"not null;size:100" json:"name"`
	Phone     string    `gorm:"uniqueIndex;not null;size:20" json:"phone"`
	Address   string    `gorm:"size:255" json:"address"`
	CreatedAt time.Time `json:"created_at"`
}

// Product 商品表
type Product struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Name        string    `gorm:"not null;size:100" json:"name"`
	Unit        string    `gorm:"size:20" json:"unit"`          // 单位（斤/箱/个等）
	BuyPrice    float64   `gorm:"type:decimal(10,2)" json:"buy_price"`   // 进价
	SellPrice   float64   `gorm:"type:decimal(10,2)" json:"sell_price"`  // 售价
	Stock       float64   `gorm:"type:decimal(10,2);default:0" json:"stock"` // 库存
	Location    string    `gorm:"size:100" json:"location"`     // 仓库位置
	Description string    `gorm:"size:500" json:"description"`
	Image       string    `gorm:"size:500" json:"image"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Transaction 交易流水表
type Transaction struct {
	ID          uint       `gorm:"primaryKey" json:"id"`
	CustomerID  uint       `gorm:"not null;index" json:"customer_id"`
	ProductID   uint       `gorm:"index" json:"product_id"`
	Quantity    float64    `gorm:"type:decimal(10,2);not null" json:"quantity"`
	UnitPrice   float64    `gorm:"type:decimal(10,2);not null" json:"unit_price"`
	TotalAmount float64    `gorm:"type:decimal(12,2);not null" json:"total_amount"`
	Settled     bool       `gorm:"default:false;index" json:"settled"`
	SettledAt   *time.Time `json:"settled_at,omitempty"`
	Note        string     `gorm:"size:500" json:"note"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	// 关联
	Customer Customer `gorm:"foreignKey:CustomerID" json:"customer,omitempty"`
	Product  Product  `gorm:"foreignKey:ProductID" json:"product,omitempty"`
}

// Supplier 供货商表
type Supplier struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"not null;size:100" json:"name"`
	Contact   string    `gorm:"size:50" json:"contact"`
	Phone     string    `gorm:"size:20" json:"phone"`
	Address   string    `gorm:"size:255" json:"address"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// SupplierProduct 供货商报价表
type SupplierProduct struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	SupplierID   uint      `gorm:"not null;index" json:"supplier_id"`
	ProductID    uint      `gorm:"index" json:"product_id"`
	ProductName  string    `gorm:"size:200" json:"product_name"`
	ProductImage string    `gorm:"size:500" json:"image"`
	Price        float64   `gorm:"type:decimal(10,2);not null" json:"price"`
	Quantity     float64   `gorm:"type:decimal(10,2)" json:"quantity"`
	Note         string    `gorm:"size:500" json:"note"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// --- 请求/响应 DTO ---

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
	Token      string `json:"token"`
	Role       string `json:"role"`
	UserID     uint   `json:"user_id"`
	CustomerID *uint  `json:"customer_id,omitempty"`
}

// 用于创建客户的 DTO（商家端）
type CreateCustomerRequest struct {
	Name     string `json:"name" binding:"required"`
	Phone    string `json:"phone" binding:"required"`
	Address  string `json:"address"`
	Password string `json:"password"` // 可选，为客户创建登录账号时用
}

// 月度统计 DTO
type MonthlySummary struct {
	Month       string  `json:"month"`        // 格式: 2024-01
	TotalAmount float64 `json:"total_amount"`
	Count       int64   `json:"count"`
}

// 分页 DTO
type Pagination struct {
	Page     int   `json:"page" form:"page"`
	PageSize int   `json:"page_size" form:"page_size"`
	Total    int64 `json:"total"`
}

// 商品搜索参数
type ProductQuery struct {
	Keyword  string `form:"keyword"`
	Page     int    `form:"page"`
	PageSize int    `form:"page_size"`
}

// 客户搜索参数
type CustomerQuery struct {
	Keyword  string `form:"keyword"`
	Page     int    `form:"page"`
	PageSize int    `form:"page_size"`
}

// 交易查询参数
type TransactionQuery struct {
	CustomerID uint   `form:"customer_id"`
	Settled    *bool  `form:"settled"`
	Page       int    `form:"page"`
	PageSize   int    `form:"page_size"`
}
