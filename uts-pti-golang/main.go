package main

import (
	"uts-pti-golang/config"
	"uts-pti-golang/models"
	"uts-pti-golang/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	// Koneksi database
	config.ConnectDB()

	// Migrasi tabel
	// Migrasi tabel
	config.DB.AutoMigrate(
		&models.User{},
		&models.Product{},
		&models.Cart{},
		&models.Order{},
	)

	// Inisialisasi Gin
	r := gin.Default()

	// Static folder
	r.Static("/static", "./static")

	// Load template HTML
	r.LoadHTMLGlob("views/*.html")

	// Routing
	routes.SetupRoutes(r)

	// Run server
	r.Run(":8080")
}
