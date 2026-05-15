package supplier

import (
	"context"

	"github.com/ashmitsharp/hotel/internal/models"
)

type Supplier interface {
	SearchHotels(ctx context.Context, params models.SearchParams) ([]models.Hotel, error)
	GetHotelByID(ctx context.Context, hotelID int) (*models.Hotel, error)
	GetTopRated(ctx context.Context, city string, limit int) ([]models.Hotel, error)
}
