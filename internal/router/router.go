package router

import (
	"gin-root/internal/controller"

	"github.com/gin-gonic/gin"

	docs "gin-root/docs"

	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	docs.SwaggerInfo.BasePath = "/api/v1"
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerfiles.Handler))

	// Routes
	api := r.Group("/api/v1")
	{
		api.GET("/ping", controller.Ping) // Pastikan endpoint ini terdaftar
		api.GET("/users/:id", controller.GetUser)
	}

	return r
}
