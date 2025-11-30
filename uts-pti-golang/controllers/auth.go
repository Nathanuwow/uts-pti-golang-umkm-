package controllers

import (
	"net/http"
	"uts-pti-golang/config"
	"uts-pti-golang/models"

	"github.com/gin-gonic/gin"
)

func ShowLogin(c *gin.Context) {
	c.HTML(http.StatusOK, "login.html", nil)
}

func Login(c *gin.Context) {
	username := c.PostForm("username")
	password := c.PostForm("password")

	var user models.User
	if err := config.DB.Where("username = ? AND password = ?", username, password).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"status": "fail", "message": "Username atau password salah"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":   "success",
		"user_id":  user.ID,
		"username": user.Username,
	})
}

func Logout(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "success"})
}
