package handlers

import (
	"net/http"
	"strconv"
	"time"

	"accounting-treasure/database"
	"accounting-treasure/models"

	"github.com/gin-gonic/gin"
)

// ListTransactions 交易列表（支持按客户、清账状态筛选）
func ListTransactions(c *gin.Context) {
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

	db := database.DB.Model(&models.Transaction{}).Preload("Customer")

	if query.CustomerID > 0 {
		db = db.Where("customer_id = ?", query.CustomerID)
	}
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

// CreateTransaction 添加交易
func CreateTransaction(c *gin.Context) {
	var input struct {
		CustomerID uint    `json:"customer_id" binding:"required"`
		Quantity   float64 `json:"quantity" binding:"required"`
		UnitPrice  float64 `json:"unit_price" binding:"required"`
		Note       string  `json:"note"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	transaction := models.Transaction{
		CustomerID:  input.CustomerID,
		Quantity:    input.Quantity,
		UnitPrice:   input.UnitPrice,
		TotalAmount: input.Quantity * input.UnitPrice,
		Note:        input.Note,
	}
	database.DB.Create(&transaction)

	c.JSON(http.StatusCreated, transaction)
}

// SettleTransaction 清账
func SettleTransaction(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的交易ID"})
		return
	}

	var transaction models.Transaction
	if err := database.DB.First(&transaction, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "交易记录不存在"})
		return
	}

	if transaction.Settled {
		c.JSON(http.StatusBadRequest, gin.H{"error": "该交易已清账"})
		return
	}

	now := time.Now()
	if err := database.DB.Model(&transaction).Updates(map[string]interface{}{
		"settled":    true,
		"settled_at": now,
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "清账失败"})
		return
	}

	transaction.Settled = true
	transaction.SettledAt = &now

	c.JSON(http.StatusOK, transaction)
}

// BatchSettleTransactions 批量清账（按客户）
func BatchSettleTransactions(c *gin.Context) {
	var input struct {
		CustomerID uint `json:"customer_id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	now := time.Now()
	result := database.DB.Model(&models.Transaction{}).
		Where("customer_id = ? AND settled = ?", input.CustomerID, false).
		Updates(map[string]interface{}{
			"settled":    true,
			"settled_at": now,
		})

	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "批量清账失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "批量清账完成",
		"count":   result.RowsAffected,
	})
}

// DeleteTransaction 删除交易记录
func DeleteTransaction(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的交易ID"})
		return
	}

	if err := database.DB.Delete(&models.Transaction{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

// UnsettleTransaction 还原账单（已清→未清）
func UnsettleTransaction(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的交易ID"})
		return
	}

	var t models.Transaction
	if err := database.DB.First(&t, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "交易不存在"})
		return
	}

	if !t.Settled {
		c.JSON(http.StatusBadRequest, gin.H{"error": "该交易未清账，无需还原"})
		return
	}

	database.DB.Model(&t).Updates(map[string]interface{}{
		"settled":    false,
		"settled_at": nil,
	})

	c.JSON(http.StatusOK, gin.H{"message": "还原成功"})
}
