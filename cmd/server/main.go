package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Shining-Code/order-simulate/internal/application/usecase"
	"github.com/Shining-Code/order-simulate/internal/domain/entity"
	"github.com/Shining-Code/order-simulate/internal/domain/repository"
	"github.com/Shining-Code/order-simulate/internal/domain/service"
	"github.com/Shining-Code/order-simulate/internal/infrastructure/binance"
	"github.com/Shining-Code/order-simulate/internal/infrastructure/config"
	"github.com/Shining-Code/order-simulate/internal/infrastructure/database"
	"github.com/Shining-Code/order-simulate/internal/infrastructure/websocket"
	httpHandler "github.com/Shining-Code/order-simulate/internal/interface/http"
	wsHandler "github.com/Shining-Code/order-simulate/internal/interface/websocket"
	"github.com/Shining-Code/order-simulate/pkg/middleware"
	"github.com/Shining-Code/order-simulate/pkg/utils"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize logger
	logger, err := utils.NewLogger(cfg.Logging.Level, cfg.Logging.Format)
	if err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}
	defer logger.Sync()

	logger.Info("Starting Order Simulate Server",
		zap.String("version", "1.0.0"),
		zap.String("host", cfg.Server.Host),
		zap.String("port", cfg.Server.Port),
	)

	// Initialize repositories
	orderRepo := database.NewMemoryOrderRepository()
	marketRepo := database.NewMemoryMarketRepository()
	userRepo := database.NewMemoryUserRepository()

	// Initialize WebSocket hub
	wsHub := websocket.NewHub()
	go wsHub.Run()

	// Initialize domain services
	orderService := service.NewOrderService(orderRepo, marketRepo, userRepo)
	pnlService := service.NewPnLService(orderRepo, marketRepo, userRepo, wsHub, logger)
	orderMonitorService := service.NewOrderMonitorService(orderRepo, marketRepo, wsHub, logger)

	// Set up circular dependency
	pnlService.SetOrderMonitorService(orderMonitorService)

	// Initialize use cases
	orderUseCase := usecase.NewOrderUseCase(orderService, orderMonitorService, wsHub, logger)
	marketUseCase := usecase.NewMarketUseCase(marketRepo, wsHub, logger)
	userUseCase := usecase.NewUserUseCase(userRepo, logger)

	// Initialize handlers
	orderHandler := httpHandler.NewOrderHandler(orderUseCase, logger)
	marketHandler := httpHandler.NewMarketHandler(marketUseCase, logger)
	userHandler := httpHandler.NewUserHandler(userUseCase, logger)
	wsHandlerInstance := wsHandler.NewWebSocketHandler(wsHub, logger)

	// Initialize Gin router
	if cfg.Logging.Level != "debug" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()

	// Add middleware
	router.Use(middleware.CORSMiddleware())
	router.Use(middleware.LoggerMiddleware(logger))
	router.Use(gin.Recovery())

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":    "healthy",
			"timestamp": time.Now().UTC(),
			"version":   "1.0.0",
		})
	})

	// Setup WebSocket routes
	wsHandlerInstance.SetupRoutes(router)

	// Setup API routes
	api := router.Group("/api/v1")
	{
		// Order routes
		orders := api.Group("/orders")
		{
			orders.POST("", orderHandler.CreateOrder)
			orders.GET("/history", orderHandler.GetOrderHistory)
			orders.GET("/monitor", orderHandler.GetUserOrderMonitor)
			orders.GET("/book/:symbol", orderHandler.GetOrderBook)
			orders.GET("/:id", orderHandler.GetOrderByID)
			orders.DELETE("/:id", orderHandler.CancelOrder)
		}

		// Market routes
		markets := api.Group("/markets")
		{
			markets.POST("", marketHandler.CreateMarket)
			markets.GET("", marketHandler.GetAllMarkets)
			markets.GET("/active", marketHandler.GetActiveMarkets)
			markets.GET("/:symbol", marketHandler.GetMarketBySymbol)
			markets.PUT("/:symbol/price", marketHandler.UpdateMarketPrice)
		}

		// User routes
		users := api.Group("/users")
		{
			users.POST("", userHandler.CreateUser)
			users.GET("/:id", userHandler.GetUserByID)
			users.GET("/username/:username", userHandler.GetUserByUsername)
			users.PUT("/:id", userHandler.UpdateUser)
			users.DELETE("/:id", userHandler.DeleteUser)
			users.PUT("/:id/balance", userHandler.UpdateUserBalance)
			users.GET("/:id/balances", userHandler.GetUserBalances)
		}
	}

	// Initialize Binance price service if enabled
	var priceService *binance.PriceService
	if cfg.Binance.Enabled {
		priceService = binance.NewPriceService(marketUseCase, pnlService, wsHub, logger)
		if err := priceService.Start(); err != nil {
			logger.Error("Failed to start Binance price service", zap.Error(err))
		} else {
			logger.Info("Binance price service started successfully")
		}
	}

	// Seed some initial data
	seedInitialData(marketRepo, userRepo, orderRepo, logger)

	// Create HTTP server
	server := &http.Server{
		Addr:         fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  time.Duration(cfg.Server.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(cfg.Server.WriteTimeout) * time.Second,
		IdleTimeout:  time.Duration(cfg.Server.IdleTimeout) * time.Second,
	}

	// Start server in a goroutine
	go func() {
		logger.Info("Server starting", zap.String("address", server.Addr))
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Failed to start server", zap.Error(err))
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	// Stop Binance price service if running
	if priceService != nil {
		if err := priceService.Stop(); err != nil {
			logger.Error("Failed to stop Binance price service", zap.Error(err))
		} else {
			logger.Info("Binance price service stopped")
		}
	}

	// Create a context with timeout for shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Shutdown server
	if err := server.Shutdown(ctx); err != nil {
		logger.Fatal("Server forced to shutdown", zap.Error(err))
	}

	logger.Info("Server exited")
}

// seedInitialData seeds some initial data for testing
func seedInitialData(marketRepo repository.MarketRepository, userRepo repository.UserRepository, orderRepo repository.OrderRepository, logger *zap.Logger) {
	ctx := context.Background()

	// Create some markets
	markets := []*entity.Market{
		entity.NewMarket("BTCUSDT", "BTC", "USDT"),
		entity.NewMarket("ETHUSDT", "ETH", "USDT"),
		entity.NewMarket("ADAUSDT", "ADA", "USDT"),
	}

	for _, market := range markets {
		if market.Symbol == "BTCUSDT" {
			market.LastPrice = 50000.0 // Set initial BTC price
		} else if market.Symbol == "ETHUSDT" {
			market.LastPrice = 3000.0 // Set initial ETH price
		} else {
			market.LastPrice = 1.0 // Set initial ADA price
		}
		market.MinQuantity = 0.001
		market.MinPrice = 0.01
		market.PriceTick = 0.01
		market.QtyTick = 0.001

		if err := marketRepo.Create(ctx, market); err != nil {
			logger.Error("Failed to seed market", zap.Error(err), zap.String("symbol", market.Symbol))
		} else {
			logger.Info("Seeded market", zap.String("symbol", market.Symbol))
		}
	}

	// Create a test user with a known ID
	user := entity.NewUser("testuser", "test@example.com")
	user.UpdateBalance("USDT", 100000.0) // Give user some USDT balance
	user.UpdateBalance("BTC", 1.0)       // Give user some BTC balance

	if err := userRepo.Create(ctx, user); err != nil {
		logger.Error("Failed to seed user", zap.Error(err))
	} else {
		logger.Info("Seeded test user", zap.String("user_id", user.ID.String()), zap.String("username", user.Username))
	}

	// Use the username as user ID for consistency with WebSocket client
	testUserID := "testuser"

	// Create some test filled orders for P&L testing
	testOrders := []*entity.Order{
		// BTC Long position
		entity.NewOrderWithTPSL("BTCUSDT", entity.OrderSideBuy, entity.OrderTypeMarket, 0.1, 48000.0, 52000.0, 46000.0, testUserID),
		// ETH Long position
		entity.NewOrderWithTPSL("ETHUSDT", entity.OrderSideBuy, entity.OrderTypeMarket, 1.0, 2900.0, 3200.0, 2700.0, testUserID),
		// BTC Short position
		entity.NewOrderWithTPSL("BTCUSDT", entity.OrderSideSell, entity.OrderTypeMarket, 0.05, 51000.0, 49000.0, 53000.0, testUserID),
	}

	for _, order := range testOrders {
		// Fill the order at the specified price
		if err := order.Fill(order.Quantity, order.Price); err != nil {
			logger.Error("Failed to fill test order", zap.Error(err))
			continue
		}

		if err := orderRepo.Create(ctx, order); err != nil {
			logger.Error("Failed to seed test order", zap.Error(err))
		} else {
			logger.Info("Seeded test filled order",
				zap.String("order_id", order.ID.String()),
				zap.String("symbol", order.Symbol),
				zap.String("side", string(order.Side)),
				zap.Float64("quantity", order.Quantity),
				zap.Float64("price", order.Price),
			)
		}
	}
}
