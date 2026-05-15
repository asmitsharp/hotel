package handler

import (
	"github.com/gin-gonic/gin"
)

func SetupRouter(hotelHandler *HotelHandler) *gin.Engine {
	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"service": "hotel-search",
		})
	})

	// api
	v1 := r.Group("/api/v1")
	{
		hotels := v1.Group("/hotels")
		{
			hotels.GET("/search", hotelHandler.SearchHotels)
			hotels.GET("/top-rated", hotelHandler.GetTopRated)
			hotels.GET("/:id", hotelHandler.GetHotelByID)
		}
	}

	return r
}
