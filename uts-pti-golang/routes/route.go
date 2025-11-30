package routes

import (
	"github.com/gin-gonic/gin"
	"uts-pti-golang/controllers"
)

func SetupRoutes(r *gin.Engine) {
	// Auth
	r.GET("/login", controllers.ShowLogin)
	r.POST("/login", controllers.Login)
	r.GET("/logout", controllers.Logout)

	// Home
	r.GET("/", func(c *gin.Context) {
		c.HTML(200, "index.html", nil)
	})

	// API produk
	r.GET("/api/products", controllers.GetProducts)

	// API keranjang
	r.POST("/api/carts", controllers.AddToCart)
	r.GET("/api/carts", controllers.GetCart)
	r.DELETE("/api/carts/:id", controllers.DeleteCartItem)

	// API order
	r.POST("/api/orders", controllers.CreateOrder)
	r.GET("/api/orders", controllers.GetOrders)
}
