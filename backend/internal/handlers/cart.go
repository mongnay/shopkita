package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/mongnay/ecommerce-backend/internal/database"
	"github.com/mongnay/ecommerce-backend/internal/models"
	"github.com/mongnay/ecommerce-backend/pkg/utils"
)

func GetCart(c *gin.Context) {
	userID, _ := c.Get("user_id")
	var items []models.Cart
	database.DB.Preload("Product.Category").Where("user_id = ?", userID).Find(&items)
	utils.OK(c, items)
}

func AddToCart(c *gin.Context) {
	userID, _ := c.Get("user_id")
	var input struct {
		ProductID uint `json:"product_id" binding:"required"`
		Quantity  int  `json:"quantity" binding:"required,min=1"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.BadRequest(c, err.Error()); return
	}
	var cart models.Cart
	result := database.DB.Where("user_id = ? AND product_id = ?", userID, input.ProductID).First(&cart)
	if result.Error != nil {
		cart = models.Cart{UserID: userID.(uint), ProductID: input.ProductID, Quantity: input.Quantity}
		database.DB.Create(&cart)
	} else {
		cart.Quantity += input.Quantity
		database.DB.Save(&cart)
	}
	utils.OK(c, cart)
}

func UpdateCart(c *gin.Context) {
	userID, _ := c.Get("user_id")
	var input struct{ Quantity int `json:"quantity"` }
	c.ShouldBindJSON(&input)
	database.DB.Model(&models.Cart{}).Where("id = ? AND user_id = ?", c.Param("id"), userID).
		Update("quantity", input.Quantity)
	utils.OK(c, gin.H{"message": "Updated"})
}

func RemoveFromCart(c *gin.Context) {
	userID, _ := c.Get("user_id")
	database.DB.Where("id = ? AND user_id = ?", c.Param("id"), userID).Delete(&models.Cart{})
	utils.OK(c, gin.H{"message": "Removed"})
}