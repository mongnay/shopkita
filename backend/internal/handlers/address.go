package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/mongnay/ecommerce-backend/internal/database"
	"github.com/mongnay/ecommerce-backend/internal/models"
	"github.com/mongnay/ecommerce-backend/pkg/utils"
)

func GetAddresses(c *gin.Context) {
	userID, _ := c.Get("user_id")
	var addresses []models.Address
	database.DB.Where("user_id = ?", userID).Find(&addresses)
	utils.OK(c, addresses)
}

func CreateAddress(c *gin.Context) {
	userID, _ := c.Get("user_id")
	var input struct {
		Label      string `json:"label"`
		Recipient  string `json:"recipient" binding:"required"`
		Phone      string `json:"phone" binding:"required"`
		Address    string `json:"address" binding:"required"`
		City       string `json:"city" binding:"required"`
		Province   string `json:"province" binding:"required"`
		PostalCode string `json:"postal_code" binding:"required"`
		IsDefault  bool   `json:"is_default"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.BadRequest(c, err.Error()); return
	}
	if input.IsDefault {
		database.DB.Model(&models.Address{}).
			Where("user_id = ?", userID).
			Update("is_default", false)
	}
	address := models.Address{
		UserID: userID.(uint), Label: input.Label,
		Recipient: input.Recipient, Phone: input.Phone,
		Address: input.Address, City: input.City,
		Province: input.Province, PostalCode: input.PostalCode,
		IsDefault: input.IsDefault,
	}
	database.DB.Create(&address)
	utils.Created(c, address)
}

func UpdateAddress(c *gin.Context) {
	userID, _ := c.Get("user_id")
	var address models.Address
	if err := database.DB.Where("id = ? AND user_id = ?", c.Param("id"), userID).First(&address).Error; err != nil {
		utils.NotFound(c, "Address not found"); return
	}
	c.ShouldBindJSON(&address)
	database.DB.Save(&address)
	utils.OK(c, address)
}

func DeleteAddress(c *gin.Context) {
	userID, _ := c.Get("user_id")
	database.DB.Where("id = ? AND user_id = ?", c.Param("id"), userID).Delete(&models.Address{})
	utils.OK(c, gin.H{"message": "Deleted"})
}