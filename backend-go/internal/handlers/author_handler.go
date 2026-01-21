package handlers

import (
	"folio/internal/models"
	"folio/internal/utils"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AuthorHandler struct {
	DB *gorm.DB
}

func NewAuthorHandler(db *gorm.DB) *AuthorHandler {
	return &AuthorHandler{DB: db}
}

type AuthorCreateRequest struct {
	ID       string `json:"id"`
	Name     string `json:"name" binding:"required"`
	Bio      string `json:"bio"`
	ImageURL string `json:"image_url"`
}

func (h *AuthorHandler) Create(c *gin.Context) {
	id, err := utils.GenerateAuthorID()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to create id"})
	}
	var request AuthorCreateRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	author := models.Author{ID: id, Name: request.Name, Bio: request.Bio, ImageURL: request.ImageURL}
	if err := h.DB.Create(&author).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{
		"message": "Category created successfully",
		"data":    author,
	})

}

type AuthorUpdateRequest struct {
	Name     string `json:"name" binding:"required"`
	Bio      string `json:"bio"`
	ImageURL string `json:"image_url"`
}

func (h *AuthorHandler) Update(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var request AuthorUpdateRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	var author models.Author
	if err := h.DB.First(&author, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusBadRequest, gin.H{"error": "author not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if request.Name != "" {
		author.Name = request.Name
	}
	if request.Bio != "" {
		author.Bio = request.Bio
	}
	if request.ImageURL != "" {
		author.ImageURL = request.ImageURL
	}
	if err := h.DB.Save(&author).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "author updated successfully",
		"data":    author,
	})
}
func (h *AuthorHandler) List(c *gin.Context) {
	var authors []models.Author
	if err := h.DB.Order("name asc").Find(&authors).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "failed to fetched authors"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"data": authors,
	})
}

func (h *AuthorHandler) Get(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var author models.Author
	if err := h.DB.First(&author, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "fetched author successfully",
		"data":    author,
	})
}

func (h *AuthorHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var author models.Author
	if err := h.DB.First(&author, "id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusBadRequest, gin.H{"error": "author not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if err := h.DB.Delete(&author).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "author deleted successfully",
	})
}
