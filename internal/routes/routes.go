package routes

import (
	"github.com/gin-gonic/gin"

	"go-crud-assignment/internal/handlers"
)

func RegisterRoutes(r *gin.Engine, productHandler *handlers.ProductHandler) {
	products := r.Group("/products")
	{
		products.POST("", productHandler.Create)
		products.GET("", productHandler.GetAll)
		products.GET("/:id", productHandler.GetByID)
		products.PUT("/:id", productHandler.Update)
		products.DELETE("/:id", productHandler.Delete)
	}
}
