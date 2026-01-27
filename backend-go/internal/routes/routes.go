package routes

import (
	"folio/internal/handlers"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func InitRoutes(r *gin.Engine, db *gorm.DB) {
	categoryHandler := handlers.NewCategoryHandler(db)
	categories := r.Group("/categories")
	{
		categories.GET("", categoryHandler.List)
		categories.GET("/:id", categoryHandler.Get)
		categories.POST("", categoryHandler.Create)
		categories.PUT("/:id", categoryHandler.Update)
		categories.DELETE("/:id", categoryHandler.Delete)
	}

	authorHandler := handlers.NewAuthorHandler(db)
	authors := r.Group("/authors")
	{
		authors.GET("", authorHandler.List)
		authors.GET("/:id", authorHandler.Get)
		authors.GET("/book/:id", authorHandler.GetAuthorBooks)
		authors.POST("", authorHandler.Create)
		authors.PUT("/:id", authorHandler.Update)
		authors.DELETE("/:id", authorHandler.Delete)
	}

	bookHandler := handlers.NewBookHandler(db)
	books := r.Group("/books")
	{
		books.GET("", bookHandler.List)
		books.GET("/:id", bookHandler.Get)
		books.POST("", bookHandler.Create)
		books.PUT("/:id", bookHandler.Update)
		books.DELETE("/:id", bookHandler.Delete)
	}
}
