package handlers

import (
	"fmt"
	"net/http"
	"strconv"

	"accounting-treasure/database"
	"accounting-treasure/models"

	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
)

// === 供货商管理 ===

// ListSuppliers 供货商列表
func ListSuppliers(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	keyword := c.Query("keyword")

	var suppliers []models.Supplier
	var total int64

	db := database.DB.Model(&models.Supplier{})
	if keyword != "" {
		db = db.Where("name ILIKE ? OR phone ILIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}

	db.Count(&total)
	if err := db.Order("id DESC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&suppliers).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":      suppliers,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// GetSupplier 获取单个供货商
func GetSupplier(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的供货商ID"})
		return
	}

	var supplier models.Supplier
	if err := database.DB.First(&supplier, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "供货商不存在"})
		return
	}

	c.JSON(http.StatusOK, supplier)
}

// CreateSupplier 添加供货商
func CreateSupplier(c *gin.Context) {
	var supplier models.Supplier
	if err := c.ShouldBindJSON(&supplier); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	if supplier.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "供货商名称不能为空"})
		return
	}

	if err := database.DB.Create(&supplier).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "添加失败"})
		return
	}

	c.JSON(http.StatusCreated, supplier)
}

// UpdateSupplier 更新供货商
func UpdateSupplier(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的供货商ID"})
		return
	}

	var supplier models.Supplier
	if err := database.DB.First(&supplier, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "供货商不存在"})
		return
	}

	var input models.Supplier
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	if err := database.DB.Model(&supplier).Updates(map[string]interface{}{
		"name":    input.Name,
		"contact": input.Contact,
		"phone":   input.Phone,
		"address": input.Address,
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新失败"})
		return
	}

	c.JSON(http.StatusOK, supplier)
}

// DeleteSupplier 删除供货商
func DeleteSupplier(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的供货商ID"})
		return
	}

	// 删除关联的报价
	database.DB.Where("supplier_id = ?", id).Delete(&models.SupplierProduct{})

	if err := database.DB.Delete(&models.Supplier{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

// === 报价管理 ===

// ListSupplierProducts 报价列表（可按 supplier_id / product_id 筛选）
func ListSupplierProducts(c *gin.Context) {
	supplierID := c.Query("supplier_id")
	productID := c.Query("product_id")

	var sps []models.SupplierProduct
	db := database.DB.Model(&models.SupplierProduct{})

	if supplierID != "" {
		db = db.Where("supplier_id = ?", supplierID)
	}
	if productID != "" {
		db = db.Where("product_id = ?", productID)
	}

	if err := db.Order("price ASC").Find(&sps).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		return
	}

	c.JSON(http.StatusOK, sps)
}

// CreateSupplierProduct 录入报价
func CreateSupplierProduct(c *gin.Context) {
	var sp models.SupplierProduct
	if err := c.ShouldBindJSON(&sp); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	if sp.SupplierID == 0 || sp.ProductName == "" || sp.Price <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "供货商、商品名称和价格不能为空"})
		return
	}

	if err := database.DB.Create(&sp).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "录入失败"})
		return
	}

	database.DB.First(&sp, sp.ID)
	c.JSON(http.StatusCreated, sp)
}

// UpdateSupplierProduct 更新报价
func UpdateSupplierProduct(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的报价ID"})
		return
	}

	var sp models.SupplierProduct
	if err := database.DB.First(&sp, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "报价不存在"})
		return
	}

	var input models.SupplierProduct
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	if err := database.DB.Model(&sp).Updates(map[string]interface{}{
		"price":         input.Price,
		"note":          input.Note,
		"product_image": input.ProductImage,
		"product_name":  input.ProductName,
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新失败"})
		return
	}

	c.JSON(http.StatusOK, sp)
}

// DeleteSupplierProduct 删除报价
func DeleteSupplierProduct(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的报价ID"})
		return
	}

	if err := database.DB.Delete(&models.SupplierProduct{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

// BatchDeleteSupplierProducts 批量删除报价
func BatchDeleteSupplierProducts(c *gin.Context) {
	var req struct {
		IDs []uint `json:"ids" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || len(req.IDs) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请选择要删除的报价"})
		return
	}

	if err := database.DB.Delete(&models.SupplierProduct{}, req.IDs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "批量删除失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": fmt.Sprintf("已删除 %d 条报价", len(req.IDs))})
}

// DownloadQuoteTemplate 下载报价导入模板
func DownloadQuoteTemplate(c *gin.Context) {
	f := excelize.NewFile()
	defer f.Close()

	headers := []string{"商品名称", "报价", "备注"}
	style, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Size: 12, Color: "#FFFFFF"},
		Fill: excelize.Fill{Type: "pattern", Color: []string{"#c91623"}, Pattern: 1},
	})
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue("Sheet1", cell, h)
	}
	colEnd, _ := excelize.ColumnNumberToName(len(headers))
	f.SetCellStyle("Sheet1", "A1", colEnd+"1", style)
	f.SetColWidth("Sheet1", "A", "C", 20)

	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", "attachment; filename=报价导入模板.xlsx")
	f.Write(c.Writer)
}

// ImportQuotes 从 Excel 批量导入报价
func ImportQuotes(c *gin.Context) {
	supplierID, _ := strconv.ParseUint(c.PostForm("supplier_id"), 10, 32)
	if supplierID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "缺少供货商ID"})
		return
	}

	file, _, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请选择文件"})
		return
	}
	defer file.Close()

	f, err := excelize.OpenReader(file)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "文件格式错误"})
		return
	}

	rows, err := f.GetRows("Sheet1")
	if err != nil || len(rows) < 2 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "模板为空或格式错误"})
		return
	}

	success, fail := 0, 0
	for i := 1; i < len(rows); i++ {
		row := rows[i]
		if len(row) < 1 || row[0] == "" {
			continue
		}

		sp := models.SupplierProduct{
			SupplierID: uint(supplierID),
			ProductName: row[0],
			Price:      parseFloat(safeStr(row, 1)),
			Note:       safeStr(row, 2),
		}
		if err := database.DB.Create(&sp).Error; err != nil {
			fail++
		} else {
			success++
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"message": fmt.Sprintf("导入完成：成功 %d 条，失败 %d 条", success, fail),
		"success": success,
		"fail":    fail,
	})
}
