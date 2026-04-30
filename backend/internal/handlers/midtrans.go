package handlers

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/midtrans/midtrans-go"
	"github.com/midtrans/midtrans-go/snap"
	"github.com/mongnay/ecommerce-backend/internal/config"
	"github.com/mongnay/ecommerce-backend/internal/database"
	"github.com/mongnay/ecommerce-backend/internal/models"
	"github.com/mongnay/ecommerce-backend/pkg/utils"
	"time"
)

func CreateMidtransToken(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var input struct {
		AddressID    uint    `json:"address_id" binding:"required"`
		ShippingCost float64 `json:"shipping_cost"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.BadRequest(c, err.Error()); return
	}

	// Get cart
	var cartItems []models.Cart
	database.DB.Preload("Product").Where("user_id = ?", userID).Find(&cartItems)
	if len(cartItems) == 0 {
		utils.BadRequest(c, "Cart is empty"); return
	}

	// Get user
	var user models.User
	database.DB.First(&user, userID)

	// Calculate total
	var subtotal float64
	var snapItems []midtrans.ItemDetails
	for _, item := range cartItems {
		subtotal += item.Product.Price * float64(item.Quantity)
		snapItems = append(snapItems, midtrans.ItemDetails{
			ID:    fmt.Sprintf("%d", item.ProductID),
			Name:  item.Product.Name,
			Price: int64(item.Product.Price),
			Qty:   int32(item.Quantity),
		})
	}
	if input.ShippingCost > 0 {
		snapItems = append(snapItems, midtrans.ItemDetails{
			ID: "shipping", Name: "Ongkos Kirim",
			Price: int64(input.ShippingCost), Qty: 1,
		})
	}
	total := subtotal + input.ShippingCost
	orderNum := fmt.Sprintf("ORD-%d-%d", userID, time.Now().Unix())

	// Create order first
	var orderItemsList []models.OrderItem
	for _, item := range cartItems {
		orderItemsList = append(orderItemsList, models.OrderItem{
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
			Price:     item.Product.Price,
		})
	}
	order := models.Order{
		UserID: userID.(uint), AddressID: input.AddressID,
		OrderNumber: orderNum, TotalPrice: total,
		ShippingCost: input.ShippingCost, Status: "pending",
		Items: orderItemsList,
	}
	database.DB.Create(&order)

	// Midtrans snap
	s := snap.Client{}
	env := midtrans.Sandbox
	if config.App.AppEnv == "production" {
		env = midtrans.Production
	}
	s.New(config.App.MidtransServerKey, env)

	req := &snap.Request{
		TransactionDetails: midtrans.TransactionDetails{
			OrderID:  orderNum,
			GrossAmt: int64(total),
		},
		Items: &snapItems,
		CustomerDetail: &midtrans.CustomerDetails{
			FName: user.Name,
			Email: user.Email,
			Phone: user.Phone,
		},
	}

	snapResp, err := s.CreateTransaction(req)
	if err != nil {
		utils.ServerError(c, "Failed to create payment token"); return
	}

	// Save token
	database.DB.Model(&order).Update("payment_token", snapResp.Token)

	utils.OK(c, gin.H{
		"snap_token": snapResp.Token,
		"order_id":   order.ID,
		"order_number": orderNum,
	})
}

func MidtransNotification(c *gin.Context) {
	var notif map[string]interface{}
	if err := c.ShouldBindJSON(&notif); err != nil {
		utils.BadRequest(c, err.Error()); return
	}

	orderNum, _ := notif["order_id"].(string)
	txStatus, _ := notif["transaction_status"].(string)
	fraudStatus, _ := notif["fraud_status"].(string)

	var status string
	switch txStatus {
	case "capture":
		if fraudStatus == "accept" { status = "paid" }
	case "settlement":
		status = "paid"
	case "cancel", "deny", "expire":
		status = "cancelled"
	case "pending":
		status = "pending"
	}

	if status != "" {
		database.DB.Model(&models.Order{}).
			Where("order_number = ?", orderNum).
			Update("status", status)
		if status == "paid" {
			// Clear cart after paid
			var order models.Order
			database.DB.Where("order_number = ?", orderNum).First(&order)
			database.DB.Where("user_id = ?", order.UserID).Delete(&models.Cart{})
		}
	}

	c.JSON(200, gin.H{"status": "ok"})
}