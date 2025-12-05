package router

import (
	"github.com/gin-gonic/gin"
	"user-service/handlers"
	"user-service/temp-services"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	r.GET("/health", func(c *gin.Context){
		c.JSON(200, gin.H{"status": "user-service is running"})
	})

	auth := r.Group("/auth")
	{
		auth.POST("/register", handlers.Register)
		auth.POST("/login", handlers.Login)
		auth.POST("/logout", handlers.Logout)
		auth.GET("/user", handlers.GetUser)
	}

	product := r.Group("/product")
	{
		product.GET("/", tempservices.GetProduct)
	}

	return r
}