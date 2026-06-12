package handlers

import (
	"net/http"
	"strconv"

	"accounting-treasure/database"
	"accounting-treasure/models"

	"github.com/gin-gonic/gin"
)

// ListCustomers 客户列表（分页 + 搜索）
func ListCustomers(c *gin.Context) {
	var query models.CustomerQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	if query.Page <= 0 {
		query.Page = 1
	}
	if query.PageSize <= 0 {
		query.PageSize = 10
	}

	var customers []models.Customer
	var total int64

	db := database.DB.Model(&models.Customer{})
	if query.Keyword != "" {
		db = db.Where("name ILIKE ? OR phone ILIKE ?", "%"+query.Keyword+"%", "%"+query.Keyword+"%")
	}

	db.Count(&total)
	if err := db.Order("id DESC").Offset((query.Page - 1) * query.PageSize).Limit(query.PageSize).Find(&customers).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		return
	}

	// 附加查看每个客户是否有登录账号
	type CustomerWithAccount struct {
		models.Customer
		HasAccount bool `json:"has_account"`
	}

	result := make([]CustomerWithAccount, 0, len(customers))
	for _, c := range customers {
		var count int64
		database.DB.Model(&models.User{}).Where("customer_id = ? AND role = 'customer'", c.ID).Count(&count)
		result = append(result, CustomerWithAccount{
			Customer:   c,
			HasAccount: count > 0,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"data":      result,
		"total":     total,
		"page":      query.Page,
		"page_size": query.PageSize,
	})
}

// GetCustomer 获取单个客户详情
func GetCustomer(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的客户ID"})
		return
	}

	var customer models.Customer
	if err := database.DB.First(&customer, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "客户不存在"})
		return
	}

	// 检查是否有登录账号
	var hasAccount bool
	var count int64
	database.DB.Model(&models.User{}).Where("customer_id = ? AND role = 'customer'", customer.ID).Count(&count)
	hasAccount = count > 0

	c.JSON(http.StatusOK, gin.H{
		"customer":    customer,
		"has_account": hasAccount,
	})
}

// CreateCustomer 添加客户
func CreateCustomer(c *gin.Context) {
	var req models.CreateCustomerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	if req.Name == "" || req.Phone == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "姓名和电话不能为空"})
		return
	}

	// 检查手机号是否已存在
	var existCount int64
	database.DB.Model(&models.Customer{}).Where("phone = ?", req.Phone).Count(&existCount)
	if existCount > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "该手机号已存在"})
		return
	}

	customer := models.Customer{
		Name:    req.Name,
		Phone:   req.Phone,
		Address: req.Address,
	}

	// 开启事务
	tx := database.DB.Begin()

	if err := tx.Create(&customer).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建客户失败"})
		return
	}

	// 如果提供了密码，同时为客户创建登录账号（明文密码）
	if req.Password != "" {
		// 检查用户名（手机号）是否已被占用
		var userCount int64
		tx.Model(&models.User{}).Where("username = ?", req.Phone).Count(&userCount)
		if userCount > 0 {
			tx.Rollback()
			c.JSON(http.StatusBadRequest, gin.H{"error": "该手机号对应的登录账号已存在"})
			return
		}

		user := models.User{
			Username:   req.Phone,
			Password:   req.Password,
			Role:       "customer",
			CustomerID: &customer.ID,
		}
		if err := tx.Create(&user).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"error": "创建登录账号失败"})
			return
		}
	}

	tx.Commit()

	c.JSON(http.StatusCreated, gin.H{
		"customer":    customer,
		"has_account": req.Password != "",
		"message":     "创建成功",
	})
}

// UpdateCustomer 更新客户信息
func UpdateCustomer(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的客户ID"})
		return
	}

	var customer models.Customer
	if err := database.DB.First(&customer, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "客户不存在"})
		return
	}

	var input models.CreateCustomerRequest
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	// 如果修改了手机号，检查是否重复
	if input.Phone != "" && input.Phone != customer.Phone {
		var count int64
		database.DB.Model(&models.Customer{}).Where("phone = ? AND id != ?", input.Phone, id).Count(&count)
		if count > 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "该手机号已被其他客户使用"})
			return
		}

		// 同步更新登录用户名
		database.DB.Model(&models.User{}).Where("customer_id = ? AND role = 'customer'", id).
			Update("username", input.Phone)
	}

	customer.Name = input.Name
	customer.Phone = input.Phone
	customer.Address = input.Address

	if err := database.DB.Save(&customer).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新失败"})
		return
	}

	c.JSON(http.StatusOK, customer)
}

// DeleteCustomer 删除客户及其关联的登录账号
func DeleteCustomer(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的客户ID"})
		return
	}

	tx := database.DB.Begin()

	// 删除关联的登录账号
	if err := tx.Where("customer_id = ? AND role = 'customer'", id).Delete(&models.User{}).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除登录账号失败"})
		return
	}

	// 删除客户
	if err := tx.Delete(&models.Customer{}, id).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除客户失败"})
		return
	}

	tx.Commit()

	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

// CreateCustomerAccount 为已有客户创建登录账号
func CreateCustomerAccount(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的客户ID"})
		return
	}

	// 确认客户存在
	var customer models.Customer
	if err := database.DB.First(&customer, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "客户不存在"})
		return
	}

	// 检查是否已有账号
	var count int64
	database.DB.Model(&models.User{}).Where("customer_id = ? AND role = 'customer'", id).Count(&count)
	if count > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "该客户已有登录账号"})
		return
	}

	var req struct {
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请输入密码"})
		return
	}

	user := models.User{
		Username:   customer.Phone,
		Password:   req.Password,
		Role:       "customer",
		CustomerID: &customer.ID,
	}

	if err := database.DB.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建登录账号失败"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": "登录账号创建成功"})
}

// GetCustomerMonthlySummary 获取客户月度消费统计
func GetCustomerMonthlySummary(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的客户ID"})
		return
	}

	summaries := make([]models.MonthlySummary, 0)

	// 查询最近12个月月度统计
	if err := database.DB.Raw(`
		SELECT TO_CHAR(created_at, 'YYYY-MM') AS month,
			   SUM(total_amount) AS total_amount,
			   COUNT(*) AS count
		FROM transactions
		WHERE customer_id = ?
		GROUP BY TO_CHAR(created_at, 'YYYY-MM')
		ORDER BY month DESC
		LIMIT 12
	`, id).Scan(&summaries).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		return
	}

	c.JSON(http.StatusOK, summaries)
}
