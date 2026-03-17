package handler

import (
	"net/http"
	"vue-golang-backend/internal/database"
	"vue-golang-backend/internal/model"

	"github.com/gin-gonic/gin"
)

// GetItems returns all inventory items
func GetItems(c *gin.Context) {
	var items []model.Item
	result := database.DB.Find(&items)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch items"})
		return
	}
	c.JSON(http.StatusOK, items)
}

// CreateItem adds a new type of item to the inventory
func CreateItem(c *gin.Context) {
	var item model.Item
	if err := c.ShouldBindJSON(&item); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result := database.DB.Create(&item)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create item"})
		return
	}

	c.JSON(http.StatusCreated, item)
}

// GetItem returns a single item by ID
func GetItem(c *gin.Context) {
	id := c.Param("id")
	var item model.Item
	result := database.DB.First(&item, "id = ?", id)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Item not found"})
		return
	}
	c.JSON(http.StatusOK, item)
}

// UpdateItem updates an existing item
func UpdateItem(c *gin.Context) {
	id := c.Param("id")
	var item model.Item
	if err := database.DB.First(&item, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Item not found"})
		return
	}

	var updateData struct {
		Name     string  `json:"name"`
		Category string  `json:"category"`
		Unit     string  `json:"unit"`
		Quantity float64 `json:"current_quantity"`
	}

	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if updateData.Name != "" {
		item.Name = updateData.Name
	}
	if updateData.Category != "" {
		item.Category = updateData.Category
	}
	if updateData.Unit != "" {
		item.Unit = updateData.Unit
	}
	// For manual stock update
	item.Quantity = updateData.Quantity
	
	database.DB.Save(&item)
	c.JSON(http.StatusOK, item)
}

// DeleteItem removes an item
func DeleteItem(c *gin.Context) {
	id := c.Param("id")
	result := database.DB.Delete(&model.Item{}, "id = ?", id)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete item"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Item deleted successfully"})
}

// GetPublicItems returns items available for public view (quantity > 0)
func GetPublicItems(c *gin.Context) {
	var items []model.Item
	result := database.DB.Where("quantity > 0").Find(&items)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch public items"})
		return
	}
	c.JSON(http.StatusOK, items)
}

