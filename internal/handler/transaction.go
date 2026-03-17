package handler

import (
	"net/http"
	"vue-golang-backend/internal/database"
	"vue-golang-backend/internal/model"

	"github.com/gin-gonic/gin"
)

// GetTransactions returns all transactions
func GetTransactions(c *gin.Context) {
	var transactions []model.Transaction
	// Preload the related Item
	result := database.DB.Preload("Item").Find(&transactions)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch transactions"})
		return
	}
	c.JSON(http.StatusOK, transactions)
}

// CreateTransaction handles new buy/sell records
func CreateTransaction(c *gin.Context) {
	var req struct {
		Type         string  `json:"type" binding:"required"`    // BUY or SELL
		ItemID       string  `json:"item_id" binding:"required"` // UUID as string
		Quantity         float64 `json:"quantity" binding:"required,gt=0"`
		PricePerUnit     float64 `json:"price_per_unit" binding:"required,gt=0"`
		CounterpartyName string  `json:"counterparty_name"`
		Notes            string  `json:"notes"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Type != "BUY" && req.Type != "SELL" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Transaction type must be BUY or SELL"})
		return
	}

	// Calculate total amount
	totalPrice := req.Quantity * req.PricePerUnit

	// Find the item first to ensure it exists
	var item model.Item
	if err := database.DB.First(&item, "id = ?", req.ItemID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Item not found"})
		return
	}

	// Begin a Database Transaction
	tx := database.DB.Begin()

	// Adjust inventory
	if req.Type == "BUY" {
		item.Quantity += req.Quantity
	} else if req.Type == "SELL" {
		if item.Quantity < req.Quantity {
			tx.Rollback()
			c.JSON(http.StatusBadRequest, gin.H{"error": "Insufficient stock for this sale"})
			return
		}
		item.Quantity -= req.Quantity
	}

	// Update the item quantity
	if err := tx.Save(&item).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update item quantity"})
		return
	}

	// Insert the transaction log
	transaction := model.Transaction{
		Type:         req.Type,
		ItemID:       item.ID,
		Quantity:         req.Quantity,
		PricePerUnit:     req.PricePerUnit,
		TotalPrice:       totalPrice,
		CounterpartyName: req.CounterpartyName,
		Notes:            req.Notes,
	}

	if err := tx.Create(&transaction).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to record transaction"})
		return
	}

	// Commit
	tx.Commit()

	// Load the item relationship to return in response
	database.DB.Preload("Item").First(&transaction, transaction.ID)

	c.JSON(http.StatusCreated, transaction)
}
