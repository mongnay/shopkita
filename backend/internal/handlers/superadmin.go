package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/mongnay/ecommerce-backend/internal/database"
	"github.com/mongnay/ecommerce-backend/internal/models"
	"github.com/mongnay/ecommerce-backend/pkg/utils"
	"golang.org/x/crypto/bcrypt"
)

// Get all users
func SuperAdminGetUsers(c *gin.Context) {
	var users []models.User
	database.DB.Find(&users)
	utils.OK(c, users)
}

// Create admin user
func SuperAdminCreateAdmin(c *gin.Context) {
	var input struct {
		Name     string `json:"name" binding:"required"`
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required,min=6"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.BadRequest(c, err.Error()); return
	}
	hash, _ := bcrypt.GenerateFromPassword([]byte(input.Password), 12)
	user := models.User{
		Name:     input.Name,
		Email:    input.Email,
		Password: string(hash),
		Role:     "admin",
	}
	if err := database.DB.Create(&user).Error; err != nil {
		utils.BadRequest(c, "Email already exists"); return
	}
	utils.Created(c, user)
}

// Update user role
func SuperAdminUpdateRole(c *gin.Context) {
	var input struct {
		Role string `json:"role" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.BadRequest(c, err.Error()); return
	}
	if input.Role != "customer" && input.Role != "admin" {
		utils.BadRequest(c, "Invalid role"); return
	}
	database.DB.Model(&models.User{}).
		Where("id = ?", c.Param("id")).
		Update("role", input.Role)
	utils.OK(c, gin.H{"message": "Role updated"})
}

// Delete user
func SuperAdminDeleteUser(c *gin.Context) {
	database.DB.Delete(&models.User{}, c.Param("id"))
	utils.OK(c, gin.H{"message": "User deleted"})
}

// Dashboard stats
func SuperAdminStats(c *gin.Context) {
	var totalUsers, totalAdmins, totalProducts, totalOrders int64
	var revenue struct{ Total float64 }

	database.DB.Model(&models.User{}).Where("role = ?", "customer").Count(&totalUsers)
	database.DB.Model(&models.User{}).Where("role = ?", "admin").Count(&totalAdmins)
	database.DB.Model(&models.Product{}).Count(&totalProducts)
	database.DB.Model(&models.Order{}).Count(&totalOrders)
	database.DB.Model(&models.Order{}).
		Where("status != ?", "cancelled").
		Select("COALESCE(SUM(total_price), 0) as total").
		Scan(&revenue)

	utils.OK(c, gin.H{
		"total_users":    totalUsers,
		"total_admins":   totalAdmins,
		"total_products": totalProducts,
		"total_orders":   totalOrders,
		"total_revenue":  revenue.Total,
	})
}

// Admin dashboard stats
func AdminStats(c *gin.Context) {
	var totalProducts, totalOrders, pendingOrders int64
	var revenue struct{ Total float64 }

	database.DB.Model(&models.Product{}).Count(&totalProducts)
	database.DB.Model(&models.Order{}).Count(&totalOrders)
	database.DB.Model(&models.Order{}).Where("status = ?", "pending").Count(&pendingOrders)
	database.DB.Model(&models.Order{}).
		Where("status != ?", "cancelled").
		Select("COALESCE(SUM(total_price), 0) as total").
		Scan(&revenue)

	utils.OK(c, gin.H{
		"total_products": totalProducts,
		"total_orders":   totalOrders,
		"pending_orders": pendingOrders,
		"total_revenue":  revenue.Total,
	})
}