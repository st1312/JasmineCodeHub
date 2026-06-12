package handlers

import (
	"net/http"

	"accounting-treasure/database"
	"accounting-treasure/models"

	"github.com/gin-gonic/gin"
)

// GetCustomerProfile 获取当前客户信息
func GetCustomerProfile(c *gin.Context) {
	customerID := c.GetUint("customer_id")
	if customerID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "未关联客户信息"})
		return
	}

	var customer models.Customer
	if err := database.DB.First(&customer, customerID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "客户信息不存在"})
		return
	}

	c.JSON(http.StatusOK, customer)
}

// GetCustomerTransactions 获取当前客户的交易列表
func GetCustomerTransactions(c *gin.Context) {
	customerID := c.GetUint("customer_id")
	if customerID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "未关联客户信息"})
		return
	}

	var query models.TransactionQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	if query.Page <= 0 {
		query.Page = 1
	}
	if query.PageSize <= 0 {
		query.PageSize = 20
	}

	var transactions []models.Transaction
	var total int64

	db := database.DB.Model(&models.Transaction{}).Preload("Product").Where("customer_id = ?", customerID)

	if query.Settled != nil {
		db = db.Where("settled = ?", *query.Settled)
	}

	db.Count(&total)
	if err := db.Order("id DESC").Offset((query.Page - 1) * query.PageSize).Limit(query.PageSize).Find(&transactions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":      transactions,
		"total":     total,
		"page":      query.Page,
		"page_size": query.PageSize,
	})
}

// GetMyMonthlySummary 获取当前客户月度消费统计
func GetMyMonthlySummary(c *gin.Context) {
	customerID := c.GetUint("customer_id")
	if customerID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "未关联客户信息"})
		return
	}

	summaries := make([]models.MonthlySummary, 0)

	if err := database.DB.Raw(`
		SELECT TO_CHAR(created_at, 'YYYY-MM') AS month,
			   SUM(total_amount) AS total_amount,
			   COUNT(*) AS count
		FROM transactions
		WHERE customer_id = ?
		GROUP BY TO_CHAR(created_at, 'YYYY-MM')
		ORDER BY month DESC
		LIMIT 12
	`, customerID).Scan(&summaries).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		return
	}

	c.JSON(http.StatusOK, summaries)
}

// ChangeCustomerPassword 修改登录密码
func ChangeCustomerPassword(c *gin.Context) {
	userID := c.GetUint("user_id")

	var req struct {
		OldPassword string `json:"old_password" binding:"required"`
		NewPassword string `json:"new_password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	if len(req.NewPassword) < 6 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "新密码长度不能少于6位"})
		return
	}

	var user models.User
	if err := database.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
		return
	}

	// 验证旧密码（明文比对）
	if user.Password != req.OldPassword {
		c.JSON(http.StatusBadRequest, gin.H{"error": "原密码错误"})
		return
	}

	// 更新密码（明文）
	if err := database.DB.Model(&user).Update("password", req.NewPassword).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "修改密码失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "密码修改成功"})
}
