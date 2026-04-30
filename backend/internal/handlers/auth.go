package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/mongnay/ecommerce-backend/internal/database"
	"github.com/mongnay/ecommerce-backend/internal/models"
	"github.com/mongnay/ecommerce-backend/pkg/utils"
	"golang.org/x/crypto/bcrypt"
)

func Register(c *gin.Context) {
	var input struct {
		Name     string `json:"name" binding:"required"`
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required,min=6"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.BadRequest(c, err.Error()); return
	}
	hash, _ := bcrypt.GenerateFromPassword([]byte(input.Password), 12)
	user := models.User{Name: input.Name, Email: input.Email, Password: string(hash)}
	if err := database.DB.Create(&user).Error; err != nil {
		utils.BadRequest(c, "Email already exists"); return
	}
	token, _ := utils.GenerateToken(user.ID, user.Role)
	utils.Created(c, gin.H{"user": user, "token": token})
}

func Login(c *gin.Context) {
	var input struct {
		Email    string `json:"email" binding:"required"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.BadRequest(c, err.Error()); return
	}
	var user models.User
	if err := database.DB.Where("email = ?", input.Email).First(&user).Error; err != nil {
		utils.Unauthorized(c, "Invalid credentials"); return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
		utils.Unauthorized(c, "Invalid credentials"); return
	}
	token, _ := utils.GenerateToken(user.ID, user.Role)
	utils.OK(c, gin.H{"user": user, "token": token})
}

func Me(c *gin.Context) {
	userID, _ := c.Get("user_id")
	var user models.User
	database.DB.First(&user, userID)
	utils.OK(c, user)
}