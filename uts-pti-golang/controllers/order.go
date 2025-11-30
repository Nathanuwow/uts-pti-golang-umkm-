package controllers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"uts-pti-golang/config"
	"uts-pti-golang/models"
)

func CreateOrder(c *gin.Context) {
	userID, _ := strconv.Atoi(c.PostForm("user_id"))
	total, _ := strconv.Atoi(c.PostForm("total"))
	paymentMethod := c.PostForm("payment_method")
	address := c.PostForm("address")

	order := models.Order{
		UserID:        uint(userID),
		Total:         int64(total),
		PaymentMethod: paymentMethod,
		Address:       address,
		Status:        "pending",
		CreatedAt:     time.Now(),
	}

	if err := config.DB.Create(&order).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	config.DB.Where("user_id = ?", userID).Delete(&models.Cart{})

	c.JSON(http.StatusOK, order)
}

func GetOrders(c *gin.Context) {
	userID := c.Query("user_id")
	var orders []models.Order
	if err := config.DB.Where("user_id = ?", userID).Find(&orders).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, orders)
}
