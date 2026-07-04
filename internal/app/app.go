package app

import (
	"database/sql"

	"github.com/gin-gonic/gin"

	"go-crud-assignment/internal/handlers"
	"go-crud-assignment/internal/repositories"
	"go-crud-assignment/internal/routes"
	"go-crud-assignment/internal/services"
)

type App struct {
	router *gin.Engine
	db     *sql.DB
}

func NewApp(db *sql.DB) *App {
	repo := repositories.NewProductRepository(db)
	service := services.NewProductService(repo)
	handler := handlers.NewProductHandler(service)

	r := gin.Default()
	routes.RegisterRoutes(r, handler)

	return &App{router: r, db: db}
}

func (a *App) Run(port string) error {
	return a.router.Run(":" + port)
}
