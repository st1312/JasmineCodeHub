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

// ListProducts 商品列表（分页 + 搜索）
func ListProducts(c *gin.Context) {
	var query models.ProductQuery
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

	var products []models.Product
	var total int64

	db := database.DB.Model(&models.Product{})
	if query.Keyword != "" {
		db = db.Where("name ILIKE ?", "%"+query.Keyword+"%")
	}

	db.Count(&total)
	if err := db.Order("id DESC").Offset((query.Page - 1) * query.PageSize).Limit(query.PageSize).Find(&products).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":      products,
		"total":     total,
		"page":      query.Page,
		"page_size": query.PageSize,
	})
}

// GetProduct 获取单个商品
func GetProduct(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的商品ID"})
		return
	}

	var product models.Product
	if err := database.DB.First(&product, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "商品不存在"})
		return
	}

	c.JSON(http.StatusOK, product)
}

// CreateProduct 添加商品
func CreateProduct(c *gin.Context) {
	var product models.Product
	if err := c.ShouldBindJSON(&product); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	if product.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "商品名称不能为空"})
		return
	}

	if err := database.DB.Create(&product).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "添加失败"})
		return
	}

	c.JSON(http.StatusCreated, product)
}

// UpdateProduct 更新商品
func UpdateProduct(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的商品ID"})
		return
	}

	var product models.Product
	if err := database.DB.First(&product, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "商品不存在"})
		return
	}

	var input models.Product
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误"})
		return
	}

	// 只更新非零值字段
	if err := database.DB.Model(&product).Updates(map[string]interface{}{
		"name":        input.Name,
		"unit":        input.Unit,
		"buy_price":   input.BuyPrice,
		"sell_price":  input.SellPrice,
		"stock":       input.Stock,
		"location":    input.Location,
		"description": input.Description,
		"image":       input.Image,
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新失败"})
		return
	}

	c.JSON(http.StatusOK, product)
}

// DeleteProduct 删除商品
func DeleteProduct(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的商品ID"})
		return
	}

	if err := database.DB.Delete(&models.Product{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

// BatchDeleteProducts 批量删除商品
func BatchDeleteProducts(c *gin.Context) {
	var req struct {
		IDs []uint `json:"ids" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || len(req.IDs) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请选择要删除的商品"})
		return
	}

	if err := database.DB.Delete(&models.Product{}, req.IDs).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "批量删除失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": fmt.Sprintf("已删除 %d 个商品", len(req.IDs))})
}

// GetBestSupplier 获取商品最优供货商
func GetBestSupplier(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的商品ID"})
		return
	}

	var sp models.SupplierProduct
	if err := database.DB.Preload("Supplier").Where("product_id = ?", id).Order("price ASC").First(&sp).Error; err != nil {
		c.JSON(http.StatusOK, gin.H{"data": nil, "message": "暂无报价"})
		return
	}

	c.JSON(http.StatusOK, sp)
}

// StockOutProduct 出库（减库存）
func StockOutProduct(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的商品ID"})
		return
	}

	var req struct {
		Quantity float64 `json:"quantity" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.Quantity <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请输入有效的出库数量"})
		return
	}

	var product models.Product
	if err := database.DB.First(&product, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "商品不存在"})
		return
	}

	if product.Stock < req.Quantity {
		c.JSON(http.StatusBadRequest, gin.H{"error": "库存不足"})
		return
	}

	product.Stock -= req.Quantity
	if err := database.DB.Model(&product).Update("stock", product.Stock).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "出库失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "出库成功", "stock": product.Stock})
}

// DownloadProductTemplate 下载导入模板
func DownloadProductTemplate(c *gin.Context) {
	f := excelize.NewFile()
	defer f.Close()

	headers := []string{"商品名称", "单位", "进价", "售价", "库存", "仓库位置", "描述"}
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
	f.SetColWidth("Sheet1", "A", "G", 18)

	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", "attachment; filename=商品导入模板.xlsx")
	f.Write(c.Writer)
}

// ImportProducts 从 Excel 批量导入商品
func ImportProducts(c *gin.Context) {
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
		c.JSON(http.StatusBadRequest, gin.H{"error": "模板为空或格式错误，请下载模板填写"})
		return
	}

	// 跳过表头，从第2行开始
	success := 0
	fail := 0
	for i := 1; i < len(rows); i++ {
		row := rows[i]
		if len(row) < 1 || row[0] == "" {
			continue // 跳过空行
		}

		product := models.Product{
			Name:        safeStr(row, 0),
			Unit:        safeStr(row, 1),
			BuyPrice:    parseFloat(safeStr(row, 2)),
			SellPrice:   parseFloat(safeStr(row, 3)),
			Stock:       parseFloat(safeStr(row, 4)),
			Location:    safeStr(row, 5),
			Description: safeStr(row, 6),
		}

		if product.Name == "" {
			fail++
			continue
		}
		if err := database.DB.Create(&product).Error; err != nil {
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

func safeStr(row []string, idx int) string {
	if idx < len(row) {
		return row[idx]
	}
	return ""
}

func parseFloat(s string) float64 {
	if s == "" {
		return 0
	}
	v, _ := strconv.ParseFloat(s, 64)
	return v
}
