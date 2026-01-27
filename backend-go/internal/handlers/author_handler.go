package handlers

import (
	"errors"
	"folio/internal/models"
	"folio/internal/utils"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type AuthorHandler struct {
	DB *gorm.DB
}

func NewAuthorHandler(db *gorm.DB) *AuthorHandler {
	return &AuthorHandler{DB: db}
}

func (h *AuthorHandler) Create(c *gin.Context) {
	id, err := utils.GenerateAuthorID()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to create id"})
	}
	var author models.Author
	if err := c.ShouldBindJSON(&author); err != nil {
		c.AbortWithError(400, err)
	}
	author.ID = id
	result := h.DB.Create(&author)
	if result.Error != nil {
		c.AbortWithError(500, result.Error)
		return
	}
	c.JSON(201, author)
}

func (h *AuthorHandler) Update(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var request models.Author
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	var author models.Author

	result := h.DB.Model(&author).Where("id = ?", id).Clauses(clause.Returning{}).Updates(request)
	if result.Error != nil {
		c.AbortWithError(500, result.Error)
		return
	}

	if result.RowsAffected == 0 {
		c.AbortWithError(404, errors.New("not found"))
		return
	}

	h.DB.First(&author, id)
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

func (h *AuthorHandler) GetAuthorBooks(c *gin.Context) {
	var books []models.Book
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	if err := h.DB.Raw("SELECT * FROM books b WHERE b.author_id = ?", id).Scan(&books); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"message": "failed to get",
			"error":   err,
		})
	}
	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   books,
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
