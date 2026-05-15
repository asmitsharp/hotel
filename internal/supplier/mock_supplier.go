package supplier

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"sort"
	"strings"
	"time"

	"github.com/ashmitsharp/hotel/internal/models"
)

var ErrHotelNotFound = errors.New("hotel not found")

type MockSupplier struct {
	hotels []models.Hotel
}

func NewMockSupplier() *MockSupplier {
	return &MockSupplier{
		hotels: seedHotels(),
	}
}

func (m *MockSupplier) SearchHotels(ctx context.Context, params models.SearchParams) ([]models.Hotel, error) {
	if err := simulateLatency(ctx, time.Millisecond*time.Duration(rand.Intn(200)+100)); err != nil {
		return nil, err
	}

	var results []models.Hotel

	for _, hotel := range m.hotels {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		if !strings.EqualFold(hotel.City, params.City) {
			continue
		}
		if params.MinPrice > 0 && hotel.MinTotalPrice < params.MinPrice {
			continue
		}
		if params.MaxPrice > 0 && hotel.MinTotalPrice > params.MaxPrice {
			continue
		}
		if params.StarRating > 0 && hotel.StarRating != params.StarRating {
			continue
		}

		results = append(results, hotel)
	}

	return results, nil
}

func (m *MockSupplier) GetHotelByID(ctx context.Context, hotelID int) (*models.Hotel, error) {
	if err := simulateLatency(ctx, time.Millisecond*time.Duration(rand.Intn(150)+50)); err != nil {
		return nil, err
	}

	for _, hotel := range m.hotels {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		if hotel.HotelID == hotelID {
			return &hotel, nil
		}
	}
	return nil, fmt.Errorf("%w: %d", ErrHotelNotFound, hotelID)
}

func (m *MockSupplier) GetTopRated(ctx context.Context, city string, limit int) ([]models.Hotel, error) {
	if err := simulateLatency(ctx, time.Millisecond*time.Duration(rand.Intn(150)+50)); err != nil {
		return nil, err
	}

	var cityHotels []models.Hotel
	for _, hotel := range m.hotels {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		if strings.EqualFold(hotel.City, city) {
			cityHotels = append(cityHotels, hotel)
		}
	}

	sort.Slice(cityHotels, func(i, j int) bool {
		return cityHotels[i].ReviewScore > cityHotels[j].ReviewScore
	})

	if limit > len(cityHotels) {
		limit = len(cityHotels)
	}

	return cityHotels[:limit], nil
}

func simulateLatency(ctx context.Context, delay time.Duration) error {
	select {
	case <-time.After(delay):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func seedHotels() []models.Hotel {
	return []models.Hotel{
		// Mumbai
		{
			HotelID:           1001,
			HotelName:         "Grand Hyatt Mumbai",
			Address:           "Off Western Express Highway, Santacruz East",
			City:              "Mumbai",
			Country:           "India",
			StarRating:        5,
			ReviewScore:       8.9,
			ReviewScoreWord:   "Fabulous",
			ReviewCount:       3421,
			MinTotalPrice:     14500.00,
			CurrencyCode:      "INR",
			MainPhotoURL:      "https://photos.bstatic.com/grand-hyatt-mumbai.jpg",
			Checkin:           models.CheckinInfo{From: "14:00", To: "00:00"},
			Checkout:          models.CheckoutInfo{Until: "12:00"},
			DistanceToCenter:  "5.2km",
			AvailableRooms:    8,
			IsFreeCancellable: true,
			Amenities:         []string{"WiFi", "Pool", "Spa", "Gym", "Restaurant", "Bar"},
		},
		{
			HotelID:           1002,
			HotelName:         "The Taj Mahal Palace",
			Address:           "Apollo Bunder, Colaba",
			City:              "Mumbai",
			Country:           "India",
			StarRating:        5,
			ReviewScore:       9.2,
			ReviewScoreWord:   "Superb",
			ReviewCount:       5621,
			MinTotalPrice:     22000.00,
			CurrencyCode:      "INR",
			MainPhotoURL:      "https://photos.bstatic.com/taj-mahal-palace.jpg",
			Checkin:           models.CheckinInfo{From: "14:00", To: "00:00"},
			Checkout:          models.CheckoutInfo{Until: "12:00"},
			DistanceToCenter:  "1.1km",
			AvailableRooms:    3,
			IsFreeCancellable: false,
			Amenities:         []string{"WiFi", "Pool", "Spa", "Gym", "Restaurant", "Bar", "Butler Service"},
		},
		{
			HotelID:           1003,
			HotelName:         "Ibis Mumbai Airport",
			Address:           "Opposite Carnival Cinemas, Andheri East",
			City:              "Mumbai",
			Country:           "India",
			StarRating:        3,
			ReviewScore:       7.8,
			ReviewScoreWord:   "Good",
			ReviewCount:       1893,
			MinTotalPrice:     4500.00,
			CurrencyCode:      "INR",
			MainPhotoURL:      "https://photos.bstatic.com/ibis-mumbai.jpg",
			Checkin:           models.CheckinInfo{From: "14:00", To: "00:00"},
			Checkout:          models.CheckoutInfo{Until: "12:00"},
			DistanceToCenter:  "12.4km",
			AvailableRooms:    15,
			IsFreeCancellable: true,
			Amenities:         []string{"WiFi", "Restaurant", "Gym"},
		},
		{
			HotelID:           1004,
			HotelName:         "Trident Nariman Point",
			Address:           "Nariman Point",
			City:              "Mumbai",
			Country:           "India",
			StarRating:        5,
			ReviewScore:       8.6,
			ReviewScoreWord:   "Fabulous",
			ReviewCount:       2103,
			MinTotalPrice:     11000.00,
			CurrencyCode:      "INR",
			MainPhotoURL:      "https://photos.bstatic.com/trident-nariman.jpg",
			Checkin:           models.CheckinInfo{From: "14:00", To: "00:00"},
			Checkout:          models.CheckoutInfo{Until: "12:00"},
			DistanceToCenter:  "0.8km",
			AvailableRooms:    6,
			IsFreeCancellable: true,
			Amenities:         []string{"WiFi", "Pool", "Spa", "Restaurant"},
		},

		// Delhi
		{
			HotelID:           2001,
			HotelName:         "The Imperial New Delhi",
			Address:           "Janpath, Connaught Place",
			City:              "Delhi",
			Country:           "India",
			StarRating:        5,
			ReviewScore:       9.0,
			ReviewScoreWord:   "Superb",
			ReviewCount:       4231,
			MinTotalPrice:     18000.00,
			CurrencyCode:      "INR",
			MainPhotoURL:      "https://photos.bstatic.com/imperial-delhi.jpg",
			Checkin:           models.CheckinInfo{From: "14:00", To: "00:00"},
			Checkout:          models.CheckoutInfo{Until: "12:00"},
			DistanceToCenter:  "1.5km",
			AvailableRooms:    4,
			IsFreeCancellable: true,
			Amenities:         []string{"WiFi", "Pool", "Spa", "Gym", "Restaurant", "Bar"},
		},
		{
			HotelID:           2002,
			HotelName:         "Bloom Hotel Aerocity",
			Address:           "Asset 6, Hospitality District, Aerocity",
			City:              "Delhi",
			Country:           "India",
			StarRating:        4,
			ReviewScore:       8.2,
			ReviewScoreWord:   "Very Good",
			ReviewCount:       1567,
			MinTotalPrice:     5500.00,
			CurrencyCode:      "INR",
			MainPhotoURL:      "https://photos.bstatic.com/bloom-aerocity.jpg",
			Checkin:           models.CheckinInfo{From: "12:00", To: "00:00"},
			Checkout:          models.CheckoutInfo{Until: "11:00"},
			DistanceToCenter:  "14.2km",
			AvailableRooms:    12,
			IsFreeCancellable: true,
			Amenities:         []string{"WiFi", "Restaurant", "Gym", "Bar"},
		},
		{
			HotelID:           2003,
			HotelName:         "Zostel Delhi",
			Address:           "Paharganj, Central Delhi",
			City:              "Delhi",
			Country:           "India",
			StarRating:        2,
			ReviewScore:       7.4,
			ReviewScoreWord:   "Good",
			ReviewCount:       892,
			MinTotalPrice:     1200.00,
			CurrencyCode:      "INR",
			MainPhotoURL:      "https://photos.bstatic.com/zostel-delhi.jpg",
			Checkin:           models.CheckinInfo{From: "14:00", To: "00:00"},
			Checkout:          models.CheckoutInfo{Until: "11:00"},
			DistanceToCenter:  "3.1km",
			AvailableRooms:    20,
			IsFreeCancellable: true,
			Amenities:         []string{"WiFi", "Common Kitchen", "Lounge"},
		},

		// Bangalore
		{
			HotelID:           3001,
			HotelName:         "The Leela Palace Bengaluru",
			Address:           "23, Old Airport Road",
			City:              "Bangalore",
			Country:           "India",
			StarRating:        5,
			ReviewScore:       9.1,
			ReviewScoreWord:   "Superb",
			ReviewCount:       3102,
			MinTotalPrice:     16000.00,
			CurrencyCode:      "INR",
			MainPhotoURL:      "https://photos.bstatic.com/leela-bangalore.jpg",
			Checkin:           models.CheckinInfo{From: "14:00", To: "00:00"},
			Checkout:          models.CheckoutInfo{Until: "12:00"},
			DistanceToCenter:  "8.3km",
			AvailableRooms:    5,
			IsFreeCancellable: true,
			Amenities:         []string{"WiFi", "Pool", "Spa", "Gym", "Restaurant", "Bar"},
		},
		{
			HotelID:           3002,
			HotelName:         "Treebo Trend East Point",
			Address:           "Whitefield Main Road",
			City:              "Bangalore",
			Country:           "India",
			StarRating:        3,
			ReviewScore:       7.6,
			ReviewScoreWord:   "Good",
			ReviewCount:       654,
			MinTotalPrice:     2800.00,
			CurrencyCode:      "INR",
			MainPhotoURL:      "https://photos.bstatic.com/treebo-bangalore.jpg",
			Checkin:           models.CheckinInfo{From: "12:00", To: "00:00"},
			Checkout:          models.CheckoutInfo{Until: "11:00"},
			DistanceToCenter:  "18.5km",
			AvailableRooms:    10,
			IsFreeCancellable: true,
			Amenities:         []string{"WiFi", "Restaurant"},
		},

		// Goa
		{
			HotelID:           4001,
			HotelName:         "Taj Fort Aguada Resort",
			Address:           "Sinquerim, Bardez",
			City:              "Goa",
			Country:           "India",
			StarRating:        5,
			ReviewScore:       8.8,
			ReviewScoreWord:   "Fabulous",
			ReviewCount:       2876,
			MinTotalPrice:     19000.00,
			CurrencyCode:      "INR",
			MainPhotoURL:      "https://photos.bstatic.com/taj-aguada-goa.jpg",
			Checkin:           models.CheckinInfo{From: "14:00", To: "00:00"},
			Checkout:          models.CheckoutInfo{Until: "12:00"},
			DistanceToCenter:  "11.2km",
			AvailableRooms:    7,
			IsFreeCancellable: false,
			Amenities:         []string{"WiFi", "Pool", "Spa", "Beach Access", "Restaurant", "Bar"},
		},
		{
			HotelID:           4002,
			HotelName:         "Zostel Goa",
			Address:           "Anjuna Beach Road",
			City:              "Goa",
			Country:           "India",
			StarRating:        2,
			ReviewScore:       8.1,
			ReviewScoreWord:   "Very Good",
			ReviewCount:       1243,
			MinTotalPrice:     900.00,
			CurrencyCode:      "INR",
			MainPhotoURL:      "https://photos.bstatic.com/zostel-goa.jpg",
			Checkin:           models.CheckinInfo{From: "13:00", To: "00:00"},
			Checkout:          models.CheckoutInfo{Until: "11:00"},
			DistanceToCenter:  "8.4km",
			AvailableRooms:    25,
			IsFreeCancellable: true,
			Amenities:         []string{"WiFi", "Pool", "Common Kitchen", "Beach Access"},
		},

		// Jaipur
		{
			HotelID:           5001,
			HotelName:         "Rambagh Palace",
			Address:           "Bhawani Singh Road",
			City:              "Jaipur",
			Country:           "India",
			StarRating:        5,
			ReviewScore:       9.3,
			ReviewScoreWord:   "Superb",
			ReviewCount:       4102,
			MinTotalPrice:     25000.00,
			CurrencyCode:      "INR",
			MainPhotoURL:      "https://photos.bstatic.com/rambagh-jaipur.jpg",
			Checkin:           models.CheckinInfo{From: "14:00", To: "00:00"},
			Checkout:          models.CheckoutInfo{Until: "12:00"},
			DistanceToCenter:  "4.8km",
			AvailableRooms:    2,
			IsFreeCancellable: false,
			Amenities:         []string{"WiFi", "Pool", "Spa", "Gym", "Restaurant", "Bar", "Heritage Tour"},
		},
		{
			HotelID:           5002,
			HotelName:         "Hotel Pearl Palace",
			Address:           "Hari Kishan Somani Marg, Hathroi",
			City:              "Jaipur",
			Country:           "India",
			StarRating:        3,
			ReviewScore:       8.4,
			ReviewScoreWord:   "Very Good",
			ReviewCount:       2341,
			MinTotalPrice:     2200.00,
			CurrencyCode:      "INR",
			MainPhotoURL:      "https://photos.bstatic.com/pearl-palace-jaipur.jpg",
			Checkin:           models.CheckinInfo{From: "12:00", To: "00:00"},
			Checkout:          models.CheckoutInfo{Until: "11:00"},
			DistanceToCenter:  "2.1km",
			AvailableRooms:    14,
			IsFreeCancellable: true,
			Amenities:         []string{"WiFi", "Restaurant", "Rooftop Terrace"},
		},
	}
}
