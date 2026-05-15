package main

import (
	"log"
	"time"

	"github.com/ashmitsharp/hotel/config"
	"github.com/ashmitsharp/hotel/internal/handler"
	"github.com/ashmitsharp/hotel/internal/service"
	"github.com/ashmitsharp/hotel/internal/supplier"
	"github.com/gin-gonic/gin"
)

func main() {
	// load config
	cfg := config.Load()

	// set gin mode
	gin.SetMode(cfg.GinMode)

	// supplier → service → handler → router
	mockSupplier := supplier.NewMockSupplier()
	hotelService := service.NewHotelService(mockSupplier, time.Duration(cfg.CacheTTLMins)*time.Minute)
	hotelHandler := handler.NewHotelHandler(hotelService)

	// setup router
	router := handler.SetupRouter(hotelHandler)

	// start server
	log.Printf("starting hotel search service on port %s", cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
