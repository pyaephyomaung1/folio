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

type BookHandler struct {
	DB *gorm.DB
}

func NewBookHandler(db *gorm.DB) *BookHandler {
	return &BookHandler{DB: db}
}

func (h *BookHandler) List(c *gin.Context) {
	var books []models.Book
	if err := h.DB.Preload("Author").Preload("Categories").Order("created_at asc").Find(&books).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	total := len(books)
	if total <= 0 {
		c.JSON(http.StatusNotFound, gin.H{
			"message": "there are no books",
		})
	} else {
		c.JSON(http.StatusOK, gin.H{
			"message": "Books retrieved successfully",
			"data":    books,
		})
	}
}

func (h *BookHandler) Get(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "invalid id or id not found"})
		return
	}
	var book models.Book
	if err := h.DB.Preload("Author").Preload("Categories").First(&book, "id = ?", id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "get book successfully",
		"data":    book,
	})
}

func (h *BookHandler) Create(c *gin.Context) {
	id, err := utils.GenerateBookID()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "failed to create ID"})
	}
	var author *models.Book
	if err := c.ShouldBindJSON(&author); err != nil {
		c.AbortWithError(403, err)
	}
	author.ID = id
	result := h.DB.Create(&author)
	if result.Error != nil {
		c.AbortWithError(403, result.Error)
	}
	c.JSON(http.StatusOK, gin.H{
		"message": "book created successfully",
		"data":    author,
	})
}

func (h *BookHandler) Update(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}

	var request models.Book

	if err := c.ShouldBindJSON(&request); err != nil {
		c.AbortWithError(403, err)
	}

	var book models.Book

	result := h.DB.Model(&book).Where("id = ?", id).Clauses(clause.Returning{}).Updates(&request)

	if result.Error != nil {
		c.AbortWithError(500, result.Error)
		return
	}

	if result.RowsAffected == 0 {
		c.AbortWithError(404, errors.New("not found"))
		return
	}
	h.DB.Preload("Author").Preload("Categories").First(&book, id)
	c.JSON(http.StatusOK, gin.H{
		"message": "book update successfully",
		"data":    request,
	})
}

func (h *BookHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	tx := h.DB.Begin()
	var book models.Book
	if err := h.DB.First(&book).Where("id = ?", id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusBadRequest, gin.H{"error": "book not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if err := tx.Exec("DELETE FROM book_categories where book_id = ?", id).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if err := tx.Delete(&book).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	tx.Commit()
	c.JSON(http.StatusOK, gin.H{
		"message": "author deleted successfully",
	})
}
