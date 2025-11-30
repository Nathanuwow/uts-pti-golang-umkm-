package controllers

import (
	"strconv"

	"github.com/gin-gonic/gin"
	"uts-pti-golang/config"
	"uts-pti-golang/models"
)

func AddToCart(c *gin.Context){
    userID,_ := strconv.Atoi(c.PostForm("user_id"))
    productID,_ := strconv.Atoi(c.PostForm("product_id"))
    qty,_ := strconv.Atoi(c.PostForm("qty"))

    cart := models.Cart{
        UserID: uint(userID),
        ProductID: uint(productID),
        Qty: qty,
    }

    if err := config.DB.Create(&cart).Error; err != nil {
        c.JSON(500, gin.H{"error": err.Error()})
        return
    }

    c.JSON(200, cart)
}

func GetCart(c *gin.Context){
    userID := c.Query("user_id")
    var carts []models.Cart
    if err := config.DB.Preload("Product").Where("user_id = ?", userID).Find(&carts).Error; err != nil {
        c.JSON(500, gin.H{"error": err.Error()})
        return
    }
    c.JSON(200, carts)
}

func DeleteCartItem(c *gin.Context){
    id := c.Param("id")
    if err := config.DB.Delete(&models.Cart{}, id).Error; err != nil {
        c.JSON(500, gin.H{"error": err.Error()})
        return
    }
    c.JSON(200, gin.H{"message":"item removed"})
}
