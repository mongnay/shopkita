package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/mongnay/ecommerce-backend/internal/database"
	"github.com/mongnay/ecommerce-backend/internal/models"
	"github.com/mongnay/ecommerce-backend/pkg/utils"
)

func GetProducts(c *gin.Context) {
	var products []models.Product
	q := database.DB.Preload("Category").Where("is_active = ?", true)
	if cat := c.Query("category"); cat != "" {
		q = q.Joins("JOIN categories ON categories.id = products.category_id").
			Where("categories.slug = ?", cat)
	}
	if search := c.Query("search"); search != "" {
		q = q.Where("products.name LIKE ?", "%"+search+"%")
	}
	q.Find(&products)
	utils.OK(c, products)
}

func GetProduct(c *gin.Context) {
	var product models.Product
	if err := database.DB.Preload("Category").Where("slug = ?", c.Param("slug")).First(&product).Error; err != nil {
		utils.NotFound(c, "Product not found"); return
	}
	utils.OK(c, product)
}

func GetCategories(c *gin.Context) {
	var categories []models.Category
	database.DB.Find(&categories)
	utils.OK(c, categories)
}

func AdminGetProducts(c *gin.Context) {
	var products []models.Product
	database.DB.Preload("Category").Find(&products)
	utils.OK(c, products)
}

func AdminCreateProduct(c *gin.Context) {
	var input struct {
		CategoryID  uint    `json:"category_id" binding:"required"`
		Name        string  `json:"name" binding:"required"`
		Slug        string  `json:"slug" binding:"required"`
		Description string  `json:"description"`
		Price       float64 `json:"price" binding:"required"`
		Stock       int     `json:"stock"`
		Image       string  `json:"image"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.BadRequest(c, err.Error()); return
	}
	product := models.Product{
		CategoryID: input.CategoryID, Name: input.Name, Slug: input.Slug,
		Description: input.Description, Price: input.Price, Stock: input.Stock, Image: input.Image,
	}
	database.DB.Create(&product)
	utils.Created(c, product)
}

func AdminUpdateProduct(c *gin.Context) {
	var product models.Product
	if err := database.DB.First(&product, c.Param("id")).Error; err != nil {
		utils.NotFound(c, "Product not found"); return
	}
	c.ShouldBindJSON(&product)
	database.DB.Save(&product)
	utils.OK(c, product)
}

func AdminDeleteProduct(c *gin.Context) {
	database.DB.Delete(&models.Product{}, c.Param("id"))
	utils.OK(c, gin.H{"message": "Deleted"})
}

func AdminCreateCategory(c *gin.Context) {
	var input struct {
		Name  string `json:"name" binding:"required"`
		Slug  string `json:"slug" binding:"required"`
		Image string `json:"image"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.BadRequest(c, err.Error()); return
	}
	cat := models.Category{Name: input.Name, Slug: input.Slug, Image: input.Image}
	database.DB.Create(&cat)
	utils.Created(c, cat)
}