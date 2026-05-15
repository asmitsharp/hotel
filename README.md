
# Hotel Search Engine

A REST API service in Go that lets users search for hotels across suppliers.

## How to Run

**Without Docker:**
```bash
go run cmd/main.go
```

**With Docker:**
```bash
docker-compose up
```

Runs on port 8000 by default.

## Project Structure

```
hotel-search/
├── cmd/main.go                       # entry point
├── config/config.go                  # environment config
├── internal/
│   ├── handler/
│   │   ├── router.go                 # routes
│   │   └── hotel.go          # handles http requests
│   ├── supplier/
│   │   ├── supplier.go               # supplier interface
│   │   └── mock_supplier.go          # mock implementation
│   ├── service/hotel_service.go      # business logic and caching
│   └── models/hotel.go              # data structures
├── Dockerfile
└── docker-compose.yml
```

## Architecture

I split the code into three layers — handler, service, supplier  because each
solves a separate part of the problem.

Handler deals with HTTP parsing request params, validating input, writing responses.
Service has the business logic caching, deciding when to call the supplier.
Supplier fetches the actual hotel data.

I defined the supplier as a Go interface with three methods. The service only talks
to the interface, not to any concrete implementation. This means if we want to add
a new supplier or swap booking.com for something else, we just implement those three
methods. Nothing changes in the handler or service layer.

## Why Mock Supplier

I looked into both Booking.com and Goibibo.

Booking.com requires you to apply as an official Affiliate or Connectivity Partner
before getting API access. You cannot just sign up and start using it.

Goibibo is similar — their API is a commercial B2B product for travel agents and
enterprise partners, not available for open development use.

Since neither was accessible, I mocked the supplier response following the
Booking.com response structure. The mock simulates realistic behavior network
latency so the service layer handles it the same way it
would handle a real supplier. Swapping the mock for a real implementation only
requires writing a new struct that implements the Supplier interface.

## API Endpoints

### Health Check
```bash
GET /health
```

### Search Hotels
```bash
GET /api/v1/hotels/search?city=Mumbai&checkin=2026-05-20&checkout=2026-05-22&guests=2
```

Optional filters: `min_price`, `max_price`, `star_rating`

### Get Hotel by ID
```bash
GET /api/v1/hotels/1001
```

### Top Rated Hotels
```bash
GET /api/v1/hotels/top-rated?city=Goa&limit=3
```

Available cities: Mumbai, Delhi, Bangalore, Goa, Jaipur

## Testing the APIs Locally

### Health Check
curl -X GET "http://localhost:8000/health"

### Search Hotels
curl -X GET "http://localhost:8000/api/v1/hotels/search?city=Mumbai&checkin=2026-05-20&checkout=2026-05-22&guests=2"

### Search Hotels with Filters
curl -X GET "http://localhost:8000/api/v1/hotels/search?city=Goa&checkin=2026-05-20&checkout=2026-05-22&guests=2&min_price=1000&max_price=20000&star_rating=5"

### Get Hotel by ID
curl -X GET "http://localhost:8000/api/v1/hotels/1001"

### Get Top Rated Hotels
curl -X GET "http://localhost:8000/api/v1/hotels/top-rated?city=Goa&limit=3"


## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| PORT | 8000 | Server port |
| GIN_MODE | debug | debug or release |
| CACHE_TTL_MINS | 15 | Cache expiry in minutes |

## What I Would Add Next

pagination for large result sets, rate limiting on the search endpoint, and unit tests for the service layer since the layered architecture makes each
component independently testable.
