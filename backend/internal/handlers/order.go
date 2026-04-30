package handlers

import (
	"fmt"
	"time"
	"github.com/gin-gonic/gin"
	"github.com/mongnay/ecommerce-backend/internal/database"
	"github.com/mongnay/ecommerce-backend/internal/models"
	"github.com/mongnay/ecommerce-backend/pkg/utils"
)

func CreateOrder(c *gin.Context) {
	userID, _ := c.Get("user_id")
	var input struct {
		AddressID     uint    `json:"address_id" binding:"required"`
		ShippingCost  float64 `json:"shipping_cost"`
		PaymentMethod string  `json:"payment_method"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.BadRequest(c, err.Error()); return
	}

	var cartItems []models.Cart
	database.DB.Preload("Product").Where("user_id = ?", userID).Find(&cartItems)
	if len(cartItems) == 0 {
		utils.BadRequest(c, "Cart is empty"); return
	}

	var total float64
	var items []models.OrderItem
	for _, item := range cartItems {
		total += item.Product.Price * float64(item.Quantity)
		items = append(items, models.OrderItem{
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
			Price:     item.Product.Price,
		})
	}

	orderNum := fmt.Sprintf("ORD-%d-%d", userID, time.Now().Unix())
	order := models.Order{
		UserID:        userID.(uint),
		AddressID:     input.AddressID,
		OrderNumber:   orderNum,
		TotalPrice:    total + input.ShippingCost,
		ShippingCost:  input.ShippingCost,
		PaymentMethod: input.PaymentMethod,
		Items:         items,
	}
	database.DB.Create(&order)
	database.DB.Where("user_id = ?", userID).Delete(&models.Cart{})
	utils.Created(c, order)
}

func GetOrders(c *gin.Context) {
	userID, _ := c.Get("user_id")
	var orders []models.Order
	database.DB.Preload("Items.Product").Preload("Address").
		Where("user_id = ?", userID).Order("created_at desc").Find(&orders)
	utils.OK(c, orders)
}

func GetOrder(c *gin.Context) {
	userID, _ := c.Get("user_id")
	var order models.Order
	if err := database.DB.Preload("Items.Product").Preload("Address").
		Where("id = ? AND user_id = ?", c.Param("id"), userID).First(&order).Error; err != nil {
		utils.NotFound(c, "Order not found"); return
	}
	utils.OK(c, order)
}

func AdminGetOrders(c *gin.Context) {
	var orders []models.Order
	database.DB.Preload("Items.Product").Preload("Address").Preload("Items").
		Order("created_at desc").Find(&orders)
	utils.OK(c, orders)
}

func AdminUpdateOrderStatus(c *gin.Context) {
	var input struct{ Status string `json:"status"` }
	c.ShouldBindJSON(&input)
	database.DB.Model(&models.Order{}).Where("id = ?", c.Param("id")).Update("status", input.Status)
	utils.OK(c, gin.H{"message": "Status updated"})
}