package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func Home(c *gin.Context) {
	// Pastikan session/user sudah login (opsional)
	c.HTML(http.StatusOK, "index.html", gin.H{
		"title": "Dashboard",
	})
}
