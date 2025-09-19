package routes

import (
	"fmt"
	"net/http"
	"rentx/models"
	"strconv"

	"github.com/gin-gonic/gin"
)

func createOrder(c *gin.Context) {
	var order models.Order
	if err := c.ShouldBindJSON(&order); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid input"})
		return
	}

	if err := order.SaveWithItems(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Could not create order"})
		return
	}
	c.JSON(http.StatusCreated, order)
}

func deleteOrder(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	order := models.Order{Id: id}
	if err := order.DeleteWithItems(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Order and items deleted"})
}

func getOrderByID(c *gin.Context) {
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	order, err := models.GetOrderWithItems(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, order)
}

func listOrders(c *gin.Context) {
	orders, err := models.ListOrders()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Could not fetch orders"})
		return
	}
	c.JSON(http.StatusOK, orders)
}

func updateOrderStatus(c *gin.Context) {
	fmt.Println("PUT request received")
	id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
	var body struct {
		Status string `json:"status" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid input"})
		return
	}
	validStatuses := map[string]bool{
		"pending":    true,
		"processing": true,
		"shipped":    true,
		"received":   true,
		"cancelled":  true,
		"returned":   true,
	}
	if !validStatuses[body.Status] {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid status value"})
		return
	}
	if err := models.UpdateOrderStatus(id, body.Status); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Order status updated", "status": body.Status})
}
