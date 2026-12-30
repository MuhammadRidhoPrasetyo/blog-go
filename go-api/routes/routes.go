package routes

import (
	"blog-api/handlers"
	"blog-api/middleware"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRoutes(r *gin.Engine, db *gorm.DB) {
	authHandler := handlers.NewAuthHandler(db)
	categoryHandler := handlers.NewCategoryHandler(db)
	tagHandler := handlers.NewTagHandler(db)
	articleHandler := handlers.NewArticleHandler(db)

	api := r.Group("/api")
	api.POST("/register", authHandler.Register)
	api.POST("login", authHandler.Login)

	api.GET("/categories", categoryHandler.Index)
	api.GET("/categories/:id", categoryHandler.Show)
	api.GET("/tags", tagHandler.Index)
	api.GET("/tags/:id", tagHandler.Show)
	api.GET("/articles", articleHandler.Index)
	api.GET("/articles/:id", articleHandler.Show)

	protected := api.Group("")
	protected.Use(middleware.AuthRequired(db))
	protected.POST("/logout", authHandler.Logout)

	protected.POST("/categories", categoryHandler.Create)
	protected.PUT("/categories/:id", categoryHandler.Update)
	protected.DELETE("/categories/:id", categoryHandler.Delete)

	protected.POST("/tags", tagHandler.Create)
	protected.PUT("/tags/:id", tagHandler.Update)
	protected.DELETE("/tags/:id", tagHandler.Delete)

	protected.POST("/articles", articleHandler.Create)
	protected.PUT("/articles/:id", articleHandler.Update)
	protected.DELETE("/articles/:id", articleHandler.Delete)
}
