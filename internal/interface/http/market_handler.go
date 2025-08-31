package http

import (
	"net/http"

	"github.com/Shining-Code/order-simulate/internal/application/dto"
	"github.com/Shining-Code/order-simulate/internal/application/usecase"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// MarketHandler handles HTTP requests for markets
type MarketHandler struct {
	marketUseCase usecase.MarketUseCase
	logger        *zap.Logger
}

// NewMarketHandler creates a new market handler
func NewMarketHandler(marketUseCase usecase.MarketUseCase, logger *zap.Logger) *MarketHandler {
	return &MarketHandler{
		marketUseCase: marketUseCase,
		logger:        logger,
	}
}

// CreateMarket handles POST /api/markets
func (h *MarketHandler) CreateMarket(c *gin.Context) {
	var req dto.CreateMarketRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("Invalid request body", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request body",
			"details": err.Error(),
		})
		return
	}

	response, err := h.marketUseCase.CreateMarket(c.Request.Context(), req)
	if err != nil {
		h.logger.Error("Failed to create market", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to create market",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Market created successfully",
		"data":    response,
	})
}

// GetMarketBySymbol handles GET /api/markets/:symbol
func (h *MarketHandler) GetMarketBySymbol(c *gin.Context) {
	symbol := c.Param("symbol")
	if symbol == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Symbol is required",
		})
		return
	}

	response, err := h.marketUseCase.GetMarketBySymbol(c.Request.Context(), symbol)
	if err != nil {
		h.logger.Error("Failed to get market", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to get market",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Market retrieved successfully",
		"data":    response,
	})
}

// GetAllMarkets handles GET /api/markets
func (h *MarketHandler) GetAllMarkets(c *gin.Context) {
	response, err := h.marketUseCase.GetAllMarkets(c.Request.Context())
	if err != nil {
		h.logger.Error("Failed to get markets", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to get markets",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Markets retrieved successfully",
		"data":    response,
	})
}

// GetActiveMarkets handles GET /api/markets/active
func (h *MarketHandler) GetActiveMarkets(c *gin.Context) {
	response, err := h.marketUseCase.GetActiveMarkets(c.Request.Context())
	if err != nil {
		h.logger.Error("Failed to get active markets", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to get active markets",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Active markets retrieved successfully",
		"data":    response,
	})
}

// UpdateMarketPrice handles PUT /api/markets/:symbol/price
func (h *MarketHandler) UpdateMarketPrice(c *gin.Context) {
	symbol := c.Param("symbol")
	if symbol == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Symbol is required",
		})
		return
	}

	var req dto.UpdateMarketPriceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		h.logger.Error("Invalid request body", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request body",
			"details": err.Error(),
		})
		return
	}

	req.Symbol = symbol // Ensure symbol from URL is used

	if err := h.marketUseCase.UpdateMarketPrice(c.Request.Context(), req); err != nil {
		h.logger.Error("Failed to update market price", zap.Error(err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to update market price",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Market price updated successfully",
	})
}
