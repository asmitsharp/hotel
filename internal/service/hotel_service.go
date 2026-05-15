package service

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/ashmitsharp/hotel/internal/models"
	"github.com/ashmitsharp/hotel/internal/supplier"
)

// cache entry holds the data and when it expires
type cacheEntry struct {
	hotels    []models.Hotel
	expiresAt time.Time
}

// cache is a simple in-memory store with ttl
type cache struct {
	mu    sync.RWMutex
	store map[string]cacheEntry
}

func newCache() *cache {
	return &cache{
		store: make(map[string]cacheEntry),
	}
}

func (c *cache) get(key string) ([]models.Hotel, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	entry, exists := c.store[key]
	if !exists || time.Now().After(entry.expiresAt) {
		return nil, false
	}
	return entry.hotels, true
}

func (c *cache) set(key string, hotels []models.Hotel, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.store[key] = cacheEntry{
		hotels:    hotels,
		expiresAt: time.Now().Add(ttl),
	}
}

type HotelService struct {
	supplier supplier.Supplier
	cache    *cache
	cacheTTL time.Duration
}

func NewHotelService(s supplier.Supplier, cacheTTL time.Duration) *HotelService {
	return &HotelService{
		supplier: s,
		cache:    newCache(),
		cacheTTL: cacheTTL,
	}
}

func (h *HotelService) SearchHotels(ctx context.Context, params models.SearchParams) ([]models.Hotel, error) {
	cacheKey := fmt.Sprintf("%s:%s:%s:%d:%.0f:%.0f:%d",
		params.City,
		params.Checkin,
		params.Checkout,
		params.Guests,
		params.MinPrice,
		params.MaxPrice,
		params.StarRating,
	)

	if cached, found := h.cache.get(cacheKey); found {
		return cached, nil
	}

	hotels, err := h.supplier.SearchHotels(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("supplier error: %w", err)
	}

	h.cache.set(cacheKey, hotels, h.cacheTTL)

	return hotels, nil
}

func (h *HotelService) GetHotelByID(ctx context.Context, hotelID int) (*models.Hotel, error) {
	hotel, err := h.supplier.GetHotelByID(ctx, hotelID)
	if err != nil {
		return nil, fmt.Errorf("supplier error: %w", err)
	}
	return hotel, nil
}

func (h *HotelService) GetTopRated(ctx context.Context, city string, limit int) ([]models.Hotel, error) {
	cacheKey := fmt.Sprintf("top-rated:%s:%d", city, limit)

	if cached, found := h.cache.get(cacheKey); found {
		return cached, nil
	}

	hotels, err := h.supplier.GetTopRated(ctx, city, limit)
	if err != nil {
		return nil, fmt.Errorf("supplier error: %w", err)
	}

	h.cache.set(cacheKey, hotels, h.cacheTTL)

	return hotels, nil
}
