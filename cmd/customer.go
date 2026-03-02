package main

import (
	"log/slog"
	"net/http"
	"pizza-tracker-go/internal/models"
	"time"

	"github.com/gin-gonic/gin"
)

type OrderFormData struct {
	PizzaTypes []string
	PizzaSizes []string
}

type OrderRequest struct {
	Name         string   `form:"name" binding:"required,min=3,max=100"`
	Phone        string   `form:"phone" binding:"required,min=10,max=20"`
	Address      string   `form:"address" binding:"required,min=5,max=255"`
	Sizes        []string `form:"size" binding:"required,min=1,dive,valid_pizza_size"`
	PizzaTypes   []string `form:"pizza_type" binding:"required,min=1,dive,valid_pizza_type"`
	Instructions string   `form:"instructions" binding:"max=255"`
}

func (h *Handler) ServeNewOrderForm(c *gin.Context) {
	c.HTML(http.StatusOK, "new_order.tmpl", OrderFormData{
		PizzaTypes: models.PizzaTypes,
		PizzaSizes: models.PizzaSizes,
	})
}

// Usage example: h.HandlerNewOrderPost(c)
func (h *Handler) HandlerNewOrderPost(c *gin.Context) {
	var req OrderRequest
	if err := c.ShouldBind(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	orderItems := make([]models.OrderItem, len(req.Sizes))
	for i, size := range req.Sizes {
		orderItems[i] = models.OrderItem{
			Size:         size,
			Pizza:        req.PizzaTypes[i],
			Instructions: req.Instructions,
		}
	}

	order := &models.Order{
		CustomerName: req.Name,
		Phone:        req.Phone,
		Address:      req.Address,
		Items:        orderItems,
		Status:       models.OrderStatuses[0],
		CreatedAt:    time.Now(),
	}

	err := h.orders.CreateOrder(order)
	if err != nil {
		slog.Error("Failed to create order", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create order"})
		return
	}

	slog.Info("Order created successfully", "order", order)
	c.Redirect(http.StatusSeeOther, "/customer/"+order.ID)
}

func (h *Handler) ServeOrderDetails(c *gin.Context) {
	orderID := c.Param("id")
	if orderID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Order ID is required"})
		return
	}
	order, err := h.orders.GetOrder(orderID)
	if err != nil {
		slog.Error("Failed to get order", "error", err)
		c.JSON(http.StatusNotFound, gin.H{"error": "Order not found"})
		return
	}
	c.HTML(http.StatusOK, "customer.tmpl", gin.H{
		"Order": order,
	})
}
