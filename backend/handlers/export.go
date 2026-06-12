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

// ExportTransactions 导出交易记录为 Excel
func ExportTransactions(c *gin.Context) {
	customerID, _ := strconv.ParseUint(c.Query("customer_id"), 10, 32)
	settledStr := c.Query("settled")

	var transactions []models.Transaction
	db := database.DB.Model(&models.Transaction{}).Preload("Customer").Preload("Product")
	if customerID > 0 {
		db = db.Where("customer_id = ?", customerID)
	}
	if settledStr == "true" || settledStr == "false" {
		db = db.Where("settled = ?", settledStr == "true")
	}
	db.Order("id DESC").Find(&transactions)

	f := excelize.NewFile()
	defer f.Close()

	// 表头
	headers := []string{"ID", "客户", "商品", "数量", "单价", "总额", "状态", "日期", "备注"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue("Sheet1", cell, h)
	}

	// 设置表头样式
	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Size: 12, Color: "#FFFFFF"},
		Fill: excelize.Fill{Type: "pattern", Color: []string{"#c91623"}, Pattern: 1},
	})
	f.SetCellStyle("Sheet1", "A1", "I1", headerStyle)

	// 数据行
	for i, t := range transactions {
		row := i + 2
		productName := ""
		if t.ProductID > 0 && t.Product.ID > 0 {
			productName = t.Product.Name
		} else if t.Note != "" {
			parts := splitNote(t.Note)
			productName = parts[0]
		}
		status := "未清"
		if t.Settled {
			status = "已清"
		}
		dateStr := t.CreatedAt.Format("2006-01-02 15:04")

		f.SetCellValue("Sheet1", fmt.Sprintf("A%d", row), t.ID)
		f.SetCellValue("Sheet1", fmt.Sprintf("B%d", row), t.Customer.Name)
		f.SetCellValue("Sheet1", fmt.Sprintf("C%d", row), productName)
		f.SetCellValue("Sheet1", fmt.Sprintf("D%d", row), t.Quantity)
		f.SetCellValue("Sheet1", fmt.Sprintf("E%d", row), t.UnitPrice)
		f.SetCellValue("Sheet1", fmt.Sprintf("F%d", row), t.TotalAmount)
		f.SetCellValue("Sheet1", fmt.Sprintf("G%d", row), status)
		f.SetCellValue("Sheet1", fmt.Sprintf("H%d", row), dateStr)
		f.SetCellValue("Sheet1", fmt.Sprintf("I%d", row), t.Note)
	}

	// 列宽
	colWidths := []float64{8, 16, 16, 10, 10, 12, 8, 18, 30}
	for i, w := range colWidths {
		cell, _ := excelize.ColumnNumberToName(i + 1)
		f.SetColWidth("Sheet1", cell, cell, w)
	}

	// 写入响应流
	c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	c.Header("Content-Disposition", "attachment; filename=bills.xlsx")
	if err := f.Write(c.Writer); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "导出失败"})
	}
}

func splitNote(note string) []string {
	parts := make([]string, 0)
	current := ""
	for _, ch := range note {
		if ch == ' ' {
			if current != "" {
				parts = append(parts, current)
				current = ""
			}
		} else {
			current += string(ch)
		}
	}
	if current != "" {
		parts = append(parts, current)
	}
	return parts
}
