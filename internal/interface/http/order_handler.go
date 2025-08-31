package http

import (
	"net/http"

	"github.com/Shining-Code/order-simulate/internal/application/dto"
	"github.com/Shining-Code/order-simulate/internal/application/usecase"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

// OrderHandler handles HTTP requests for orders
type OrderHandler struct {
	orderUseCase usecase.OrderUseCase
	logger       *zap.Logger
}

// NewOrderHandler creates a new order handler
func NewOrderHandler(orderUseCase usecase.OrderUseCase, logger *zap.Logger) *OrderHandler {
	return &OrderHandler{
		orderUseCase: orderUseCase,
		logger:       logger,
	}
}

// CreateOrder handles POST /api/orders
func (h *OrderHandler) CreateOrder(c *gin.Context) {
	var req dto.CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("Invalid request body", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request body",
			"details": err.Error(),
		})
		return
	}

	response, err := h.orderUseCase.CreateOrder(c.Request.Context(), req)
	if err != nil {
		h.logger.Error("Failed to create order", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to create order",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Order created successfully",
		"data":    response,
	})
}

// CancelOrder handles DELETE /api/orders/:id
func (h *OrderHandler) CancelOrder(c *gin.Context) {
	orderIDStr := c.Param("id")
	orderID, err := uuid.Parse(orderIDStr)
	if err != nil {
		h.logger.Error("Invalid order ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid order ID",
			"details": err.Error(),
		})
		return
	}

	userID := c.GetString("user_id") // Assuming user_id is set by middleware
	if userID == "" {
		userID = c.Query("user_id") // Fallback to query parameter
	}

	req := dto.CancelOrderRequest{
		OrderID: orderID,
		UserID:  userID,
	}

	if err := h.orderUseCase.CancelOrder(c.Request.Context(), req); err != nil {
		h.logger.Error("Failed to cancel order", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to cancel order",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Order cancelled successfully",
	})
}

// GetOrderHistory handles GET /api/orders/history
func (h *OrderHandler) GetOrderHistory(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = c.Query("user_id")
	}

	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "User ID is required",
		})
		return
	}

	req := dto.OrderHistoryRequest{
		UserID: userID,
		Limit:  20, // Default limit
		Offset: 0,  // Default offset
	}

	// Parse query parameters
	if limitStr := c.Query("limit"); limitStr != "" {
		// Parse limit (simplified, should add proper validation)
		req.Limit = 20
	}

	if offsetStr := c.Query("offset"); offsetStr != "" {
		// Parse offset (simplified, should add proper validation)
		req.Offset = 0
	}

	response, err := h.orderUseCase.GetOrderHistory(c.Request.Context(), req)
	if err != nil {
		h.logger.Error("Failed to get order history", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to get order history",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Order history retrieved successfully",
		"data":    response,
	})
}

// GetOrderBook handles GET /api/orders/book/:symbol
func (h *OrderHandler) GetOrderBook(c *gin.Context) {
	symbol := c.Param("symbol")
	if symbol == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Symbol is required",
		})
		return
	}

	response, err := h.orderUseCase.GetOrderBook(c.Request.Context(), symbol)
	if err != nil {
		h.logger.Error("Failed to get order book", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to get order book",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Order book retrieved successfully",
		"data":    response,
	})
}

// GetOrderByID handles GET /api/orders/:id
func (h *OrderHandler) GetOrderByID(c *gin.Context) {
	orderIDStr := c.Param("id")
	orderID, err := uuid.Parse(orderIDStr)
	if err != nil {
		h.logger.Error("Invalid order ID", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid order ID",
			"details": err.Error(),
		})
		return
	}

	response, err := h.orderUseCase.GetOrderByID(c.Request.Context(), orderID)
	if err != nil {
		h.logger.Error("Failed to get order", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to get order",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Order retrieved successfully",
		"data":    response,
	})
}

// GetUserOrderMonitor handles GET /api/orders/monitor
func (h *OrderHandler) GetUserOrderMonitor(c *gin.Context) {
	userID := c.GetString("user_id")
	if userID == "" {
		userID = c.Query("user_id")
	}

	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "User ID is required",
		})
		return
	}

	status := c.Query("status") // Optional: "active", "filled", "all"

	req := dto.UserOrderMonitorRequest{
		UserID: userID,
		Status: status,
	}

	response, err := h.orderUseCase.GetUserOrderMonitor(c.Request.Context(), req)
	if err != nil {
		h.logger.Error("Failed to get user order monitor", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to get user order monitor",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "User order monitor retrieved successfully",
		"data":    response,
	})
}
