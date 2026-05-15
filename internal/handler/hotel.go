package handler

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/ashmitsharp/hotel/internal/models"
	"github.com/ashmitsharp/hotel/internal/service"
	"github.com/ashmitsharp/hotel/internal/supplier"
	"github.com/gin-gonic/gin"
)

type HotelHandler struct {
	service *service.HotelService
}

func NewHotelHandler(s *service.HotelService) *HotelHandler {
	return &HotelHandler{service: s}
}

func (h *HotelHandler) SearchHotels(c *gin.Context) {
	var params models.SearchParams

	if err := c.ShouldBindQuery(&params); err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "invalid_request",
			Message: err.Error(),
		})
		return
	}

	if params.Guests <= 0 {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "invalid_guests",
			Message: "guests must be greater than 0",
		})
		return
	}

	if params.MinPrice > 0 && params.MaxPrice > 0 && params.MinPrice > params.MaxPrice {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "invalid_price_range",
			Message: "min_price cannot be greater than max_price",
		})
		return
	}

	checkinDate, err := time.Parse("2006-01-02", params.Checkin)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "invalid_date",
			Message: "checkin must be in format YYYY-MM-DD",
		})
		return
	}

	checkoutDate, err := time.Parse("2006-01-02", params.Checkout)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "invalid_date",
			Message: "checkout must be in format YYYY-MM-DD",
		})
		return
	}

	if !checkoutDate.After(checkinDate) {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "invalid_date_range",
			Message: "checkout must be after checkin",
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	hotels, err := h.service.SearchHotels(ctx, params)
	if err != nil {
		status := http.StatusServiceUnavailable
		errorCode := "supplier_error"

		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
			status = http.StatusGatewayTimeout
			errorCode = "request_timeout"
		}

		c.JSON(status, models.ErrorResponse{
			Error:   errorCode,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.SearchResponse{
		Results: hotels,
		Count:   len(hotels),
	})
}

func (h *HotelHandler) GetHotelByID(c *gin.Context) {
	idStr := c.Param("id")

	hotelID, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "invalid_id",
			Message: "hotel id must be a valid integer",
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	hotel, err := h.service.GetHotelByID(ctx, hotelID)
	if err != nil {
		switch {
		case errors.Is(err, supplier.ErrHotelNotFound):
			c.JSON(http.StatusNotFound, models.ErrorResponse{
				Error:   "not_found",
				Message: err.Error(),
			})
		case errors.Is(err, context.DeadlineExceeded), errors.Is(err, context.Canceled):
			c.JSON(http.StatusGatewayTimeout, models.ErrorResponse{
				Error:   "request_timeout",
				Message: err.Error(),
			})
		default:
			c.JSON(http.StatusServiceUnavailable, models.ErrorResponse{
				Error:   "supplier_error",
				Message: err.Error(),
			})
		}
		return
	}

	c.JSON(http.StatusOK, models.HotelResponse{
		Hotel: *hotel,
	})
}

func (h *HotelHandler) GetTopRated(c *gin.Context) {
	city := c.Query("city")
	if city == "" {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "invalid_request",
			Message: "city is required",
		})
		return
	}

	limitStr := c.DefaultQuery("limit", "5")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		c.JSON(http.StatusBadRequest, models.ErrorResponse{
			Error:   "invalid_limit",
			Message: "limit must be a positive integer",
		})
		return
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 5*time.Second)
	defer cancel()

	hotels, err := h.service.GetTopRated(ctx, city, limit)
	if err != nil {
		status := http.StatusServiceUnavailable
		errorCode := "supplier_error"

		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
			status = http.StatusGatewayTimeout
			errorCode = "request_timeout"
		}

		c.JSON(status, models.ErrorResponse{
			Error:   errorCode,
			Message: err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, models.SearchResponse{
		Results: hotels,
		Count:   len(hotels),
	})
}
