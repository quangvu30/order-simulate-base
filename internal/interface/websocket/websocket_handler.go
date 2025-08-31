package websocket

import (
	"net/http"

	"github.com/Shining-Code/order-simulate/internal/infrastructure/websocket"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// WebSocketHandler handles WebSocket connections
type WebSocketHandler struct {
	hub    *websocket.Hub
	logger *zap.Logger
}

// NewWebSocketHandler creates a new WebSocket handler
func NewWebSocketHandler(hub *websocket.Hub, logger *zap.Logger) *WebSocketHandler {
	return &WebSocketHandler{
		hub:    hub,
		logger: logger,
	}
}

// HandleWebSocket handles WebSocket connection upgrade
func (h *WebSocketHandler) HandleWebSocket(c *gin.Context) {
	// Get user ID from query parameter or header
	userID := c.Query("user_id")
	if userID == "" {
		userID = c.GetHeader("X-User-ID")
	}
	if userID == "" {
		userID = "anonymous" // Default for anonymous users
	}

	// Upgrade HTTP connection to WebSocket
	conn, err := websocket.UpgradeConnection(c.Writer, c.Request)
	if err != nil {
		h.logger.Error("Failed to upgrade WebSocket connection", zap.Error(err))
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Failed to upgrade WebSocket connection",
		})
		return
	}

	// Create new client
	client := websocket.NewClient(h.hub, conn, userID)

	// Register client with hub
	h.hub.RegisterClient(client)

	h.logger.Info("WebSocket client connected",
		zap.String("client_id", client.ID),
		zap.String("user_id", userID),
	)

	// Start client goroutines
	go client.WritePump()
	go client.ReadPump()
}

// BroadcastMarketData broadcasts market data to all subscribers
func (h *WebSocketHandler) BroadcastMarketData(symbol string, data interface{}) {
	channel := "market_" + symbol
	h.hub.BroadcastToChannel(channel, data)
}

// BroadcastOrderBookUpdate broadcasts order book updates
func (h *WebSocketHandler) BroadcastOrderBookUpdate(symbol string, data interface{}) {
	channel := "orderbook_" + symbol
	h.hub.BroadcastToChannel(channel, data)
}

// BroadcastTicker broadcasts ticker data to all subscribers
func (h *WebSocketHandler) BroadcastTicker(data interface{}) {
	h.hub.BroadcastToChannel("tickers", data)
}

// BroadcastToUser sends a message to a specific user
func (h *WebSocketHandler) BroadcastToUser(userID string, data interface{}, msgType websocket.MessageType) {
	h.hub.BroadcastToUser(userID, data, msgType)
}

// GetConnectedClients returns the number of connected clients
func (h *WebSocketHandler) GetConnectedClients() int {
	// This would require adding a method to the hub to get client count
	// For now, return 0 as placeholder
	return 0
}

// SetupRoutes sets up WebSocket routes
func (h *WebSocketHandler) SetupRoutes(router *gin.Engine) {
	// WebSocket endpoint
	router.GET("/ws", h.HandleWebSocket)

	// Health check endpoint for WebSocket
	router.GET("/ws/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":            "healthy",
			"connected_clients": h.GetConnectedClients(),
		})
	})
}
