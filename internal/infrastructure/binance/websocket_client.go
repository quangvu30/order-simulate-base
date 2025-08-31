package binance

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"go.uber.org/zap"
)

const (
	// Binance WebSocket Stream URLs
	// BinanceWSBaseURL   = "wss://stream.binance.com:9443/ws"
	// BinanceWSStreamURL = "wss://stream.binance.com:9443/stream"
	BinanceWSBaseURL = "wss://fstream.binance.com/ws"

	// Connection settings
	WriteWait      = 10 * time.Second
	PongWait       = 60 * time.Second
	PingPeriod     = (PongWait * 9) / 10
	MaxMessageSize = 512 * 1024 // 512KB

	// Reconnection settings
	ReconnectDelay       = 5 * time.Second
	MaxReconnectAttempts = 10
)

// TickerData represents Binance ticker data
type TickerData struct {
	EventType          string `json:"e"` // Event type
	EventTime          int64  `json:"E"` // Event time
	Symbol             string `json:"s"` // Symbol
	PriceChange        string `json:"p"` // Price change
	PriceChangePercent string `json:"P"` // Price change percent
	WeightedAvgPrice   string `json:"w"` // Weighted average price
	PrevClosePrice     string `json:"x"` // Previous day's close price
	LastPrice          string `json:"c"` // Last price
	LastQty            string `json:"Q"` // Last quantity
	BidPrice           string `json:"b"` // Best bid price
	BidQty             string `json:"B"` // Best bid quantity
	AskPrice           string `json:"a"` // Best ask price
	AskQty             string `json:"A"` // Best ask quantity
	OpenPrice          string `json:"o"` // Open price
	HighPrice          string `json:"h"` // High price
	LowPrice           string `json:"l"` // Low price
	Volume             string `json:"v"` // Total traded base asset volume
	QuoteVolume        string `json:"q"` // Total traded quote asset volume
	OpenTime           int64  `json:"O"` // Statistics open time
	CloseTime          int64  `json:"C"` // Statistics close time
	FirstTradeID       int64  `json:"F"` // First trade ID
	LastTradeID        int64  `json:"L"` // Last trade ID
	Count              int64  `json:"n"` // Total number of trades
}

type RawTickerData struct {
	Message TickerData `json:"message"`
}

// TradeData represents Binance trade data
type TradeData struct {
	EventType     string `json:"e"` // Event type
	EventTime     int64  `json:"E"` // Event time
	Symbol        string `json:"s"` // Symbol
	TradeID       int64  `json:"t"` // Trade ID
	Price         string `json:"p"` // Price
	Quantity      string `json:"q"` // Quantity
	BuyerOrderID  int64  `json:"b"` // Buyer order ID
	SellerOrderID int64  `json:"a"` // Seller order ID
	TradeTime     int64  `json:"T"` // Trade time
	IsBuyerMaker  bool   `json:"m"` // Is the buyer the market maker?
}

// PriceUpdateHandler handles price updates
type PriceUpdateHandler func(symbol, price string, volume string)

// BinanceWebSocketClient manages WebSocket connection to Binance
type BinanceWebSocketClient struct {
	conn               *websocket.Conn
	symbols            []string
	priceUpdateHandler PriceUpdateHandler
	logger             *zap.Logger
	ctx                context.Context
	cancel             context.CancelFunc
	reconnectAttempts  int
	mu                 sync.RWMutex
	isConnected        bool
	subscriptions      map[string]bool
}

// NewBinanceWebSocketClient creates a new Binance WebSocket client
func NewBinanceWebSocketClient(symbols []string, handler PriceUpdateHandler, logger *zap.Logger) *BinanceWebSocketClient {
	ctx, cancel := context.WithCancel(context.Background())

	return &BinanceWebSocketClient{
		symbols:            symbols,
		priceUpdateHandler: handler,
		logger:             logger,
		ctx:                ctx,
		cancel:             cancel,
		subscriptions:      make(map[string]bool),
	}
}

// Start starts the WebSocket client
func (c *BinanceWebSocketClient) Start() error {
	c.logger.Info("Starting Binance WebSocket client", zap.Strings("symbols", c.symbols))

	// Start connection in a goroutine
	go c.connectAndListen()

	return nil
}

// Stop stops the WebSocket client
func (c *BinanceWebSocketClient) Stop() error {
	c.logger.Info("Stopping Binance WebSocket client")

	c.cancel()

	c.mu.Lock()
	if c.conn != nil {
		c.conn.Close()
	}
	c.isConnected = false
	c.mu.Unlock()

	return nil
}

// AddSymbol adds a new symbol to track
func (c *BinanceWebSocketClient) AddSymbol(symbol string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Add to symbols list if not already present
	for _, s := range c.symbols {
		if s == symbol {
			return
		}
	}

	c.symbols = append(c.symbols, symbol)
	c.subscriptions[strings.ToLower(symbol)] = true

	c.logger.Info("Added symbol to Binance WebSocket", zap.String("symbol", symbol))
}

// RemoveSymbol removes a symbol from tracking
func (c *BinanceWebSocketClient) RemoveSymbol(symbol string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Remove from symbols list
	for i, s := range c.symbols {
		if s == symbol {
			c.symbols = append(c.symbols[:i], c.symbols[i+1:]...)
			break
		}
	}

	delete(c.subscriptions, strings.ToLower(symbol))

	c.logger.Info("Removed symbol from Binance WebSocket", zap.String("symbol", symbol))
}

// IsConnected returns connection status
func (c *BinanceWebSocketClient) IsConnected() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.isConnected
}

// connectAndListen handles the WebSocket connection and message listening
func (c *BinanceWebSocketClient) connectAndListen() {
	for {
		select {
		case <-c.ctx.Done():
			return
		default:
			if err := c.connect(); err != nil {
				c.logger.Error("Failed to connect to Binance WebSocket", zap.Error(err))
				c.handleReconnect()
				continue
			}

			c.resetReconnectAttempts()
			c.listen()
		}
	}
}

// connect establishes WebSocket connection
func (c *BinanceWebSocketClient) connect() error {
	if len(c.symbols) == 0 {
		return fmt.Errorf("no symbols to subscribe to")
	}

	// Build stream names for multiple symbols
	var streams []string
	for _, symbol := range c.symbols {
		symbolLower := strings.ToLower(symbol)
		// Subscribe to ticker stream for price updates
		streams = append(streams, fmt.Sprintf("%s@ticker", symbolLower))
		// Optionally subscribe to trade stream for more frequent updates
		// streams = append(streams, fmt.Sprintf("%s@trade", symbolLower))
	}

	// Build WebSocket URL
	streamNames := strings.Join(streams, "/")
	wsURL := fmt.Sprintf("%s/%s", BinanceWSBaseURL, streamNames)

	c.logger.Info("Connecting to Binance WebSocket", zap.String("url", wsURL))

	// Parse URL
	u, err := url.Parse(wsURL)
	if err != nil {
		return fmt.Errorf("failed to parse WebSocket URL: %w", err)
	}

	// Connect to WebSocket
	conn, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
	if err != nil {
		return fmt.Errorf("failed to dial WebSocket: %w", err)
	}

	c.mu.Lock()
	c.conn = conn
	c.isConnected = true
	c.mu.Unlock()

	// Set connection settings
	conn.SetReadLimit(MaxMessageSize)
	conn.SetReadDeadline(time.Now().Add(PongWait))
	conn.SetPongHandler(func(string) error {
		conn.SetReadDeadline(time.Now().Add(PongWait))
		return nil
	})

	c.logger.Info("Successfully connected to Binance WebSocket")
	return nil
}

// listen handles incoming WebSocket messages
func (c *BinanceWebSocketClient) listen() {
	defer func() {
		c.mu.Lock()
		if c.conn != nil {
			c.conn.Close()
		}
		c.isConnected = false
		c.mu.Unlock()
	}()

	// Start ping ticker
	ticker := time.NewTicker(PingPeriod)
	defer ticker.Stop()

	// Start ping goroutine
	go func() {
		for {
			select {
			case <-ticker.C:
				c.mu.RLock()
				conn := c.conn
				c.mu.RUnlock()

				if conn != nil {
					conn.SetWriteDeadline(time.Now().Add(WriteWait))
					if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
						c.logger.Error("Failed to send ping", zap.Error(err))
						return
					}
				}
			case <-c.ctx.Done():
				return
			}
		}
	}()

	// Listen for messages
	for {
		select {
		case <-c.ctx.Done():
			return
		default:
			c.mu.RLock()
			conn := c.conn
			c.mu.RUnlock()

			if conn == nil {
				return
			}

			_, message, err := conn.ReadMessage()
			if err != nil {
				c.logger.Error("Failed to read WebSocket message", zap.Error(err))
				return
			}

			c.handleMessage(message)
		}
	}
}

// handleMessage processes incoming WebSocket messages
func (c *BinanceWebSocketClient) handleMessage(message []byte) {
	// Try to parse as ticker data first
	var tickerData TickerData
	if err := json.Unmarshal(message, &tickerData); err == nil && tickerData.EventType == "24hrTicker" {
		c.handleTickerData(&tickerData)
		return
	}

	// Try to parse as trade data
	var tradeData TradeData
	if err := json.Unmarshal(message, &tradeData); err == nil && tradeData.EventType == "trade" {
		c.handleTradeData(&tradeData)
		return
	}

	// Log unknown message type
	c.logger.Debug("Received unknown message type", zap.ByteString("message", message))
}

// handleTickerData processes ticker data
func (c *BinanceWebSocketClient) handleTickerData(data *TickerData) {
	c.logger.Debug("Received ticker data",
		zap.String("symbol", data.Symbol),
		zap.String("price", data.LastPrice),
		zap.String("volume", data.Volume),
	)

	if c.priceUpdateHandler != nil {
		c.priceUpdateHandler(data.Symbol, data.LastPrice, data.Volume)
	}
}

// handleTradeData processes trade data
func (c *BinanceWebSocketClient) handleTradeData(data *TradeData) {
	c.logger.Debug("Received trade data",
		zap.String("symbol", data.Symbol),
		zap.String("price", data.Price),
		zap.String("quantity", data.Quantity),
	)

	if c.priceUpdateHandler != nil {
		c.priceUpdateHandler(data.Symbol, data.Price, data.Quantity)
	}
}

// handleReconnect handles reconnection logic
func (c *BinanceWebSocketClient) handleReconnect() {
	c.reconnectAttempts++

	if c.reconnectAttempts > MaxReconnectAttempts {
		c.logger.Error("Max reconnection attempts reached, stopping client")
		c.cancel()
		return
	}

	c.logger.Warn("Attempting to reconnect",
		zap.Int("attempt", c.reconnectAttempts),
		zap.Int("max_attempts", MaxReconnectAttempts),
	)

	select {
	case <-c.ctx.Done():
		return
	case <-time.After(ReconnectDelay):
		// Continue with reconnection
	}
}

// resetReconnectAttempts resets the reconnection attempt counter
func (c *BinanceWebSocketClient) resetReconnectAttempts() {
	c.reconnectAttempts = 0
}
