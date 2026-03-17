package handler

import (
	"net/http"
	"vue-golang-backend/internal/database"
	"vue-golang-backend/internal/model"

	"github.com/gin-gonic/gin"
)

// GetDashboardStats returns summary data for the dashboard
func GetDashboardStats(c *gin.Context) {
	var totalItems int64
	var totalBuyTransactions int64
	var totalSellTransactions int64

	// Count different items (types of rongsok)
	database.DB.Model(&model.Item{}).Count(&totalItems)

	// Summarize buy transactions (e.g., total spent)
	var buyTransactions []model.Transaction
	var sellTransactions []model.Transaction

	database.DB.Where("type = ?", "BUY").Find(&buyTransactions)
	database.DB.Where("type = ?", "SELL").Find(&sellTransactions)

	totalBuyTransactions = int64(len(buyTransactions))
	totalSellTransactions = int64(len(sellTransactions))

	var totalSpent float64 = 0
	var totalEarned float64 = 0

	for _, tx := range buyTransactions {
		totalSpent += tx.TotalPrice
	}

	for _, tx := range sellTransactions {
		totalEarned += tx.TotalPrice
	}

	c.JSON(http.StatusOK, gin.H{
		"total_inventory_items":   totalItems,
		"total_buy_transactions":  totalBuyTransactions,
		"total_sell_transactions": totalSellTransactions,
		"total_spent_capital":     totalSpent,
		"total_earned_revenue":    totalEarned,
		"profit":                  totalEarned - totalSpent,
	})
}
