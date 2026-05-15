package models

type Hotel struct {
	HotelID           int          `json:"hotel_id"`
	HotelName         string       `json:"hotel_name"`
	Address           string       `json:"address"`
	City              string       `json:"city"`
	Country           string       `json:"country"`
	StarRating        int          `json:"star_rating"`
	ReviewScore       float64      `json:"review_score"`
	ReviewScoreWord   string       `json:"review_score_word"`
	ReviewCount       int          `json:"review_nr"`
	MinTotalPrice     float64      `json:"min_total_price"`
	CurrencyCode      string       `json:"currency_code"`
	MainPhotoURL      string       `json:"main_photo_url"`
	Checkin           CheckinInfo  `json:"checkin"`
	Checkout          CheckoutInfo `json:"checkout"`
	DistanceToCenter  string       `json:"distance_to_city_center"`
	AvailableRooms    int          `json:"available_rooms"`
	IsFreeCancellable bool         `json:"is_free_cancellable"`
	Amenities         []string     `json:"amenities"`
}

type CheckinInfo struct {
	From string `json:"from"`
	To   string `json:"to"`
}

type CheckoutInfo struct {
	Until string `json:"until"`
}

type SearchParams struct {
	City       string  `form:"city" binding:"required"`
	Checkin    string  `form:"checkin" binding:"required"`
	Checkout   string  `form:"checkout" binding:"required"`
	Guests     int     `form:"guests" binding:"required"`
	MinPrice   float64 `form:"min_price"`
	MaxPrice   float64 `form:"max_price"`
	StarRating int     `form:"star_rating"`
}

type SearchResponse struct {
	Results []Hotel `json:"results"`
	Count   int     `json:"total"`
}

type HotelResponse struct {
	Hotel Hotel `json:"hotel"`
}

type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}
