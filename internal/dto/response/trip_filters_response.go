package response

import "github.com/davidcm146/bus-booking-be/internal/model"

// TripFiltersResponse lists the choices available for one route on one day.
type TripFiltersResponse struct {
	Price          *PriceRange      `json:"price"`
	Operators      []OperatorOption `json:"operators"`
	VehicleTypes   []FilterOption   `json:"vehicleTypes"`
	DepartureSlots []SlotOption     `json:"departureSlots"`
	Amenities      []FilterOption   `json:"amenities"`
}

type PriceRange struct {
	Min int64 `json:"min"`
	Max int64 `json:"max"`
}

type FilterOption struct {
	Value string `json:"value"`
	Count int    `json:"count"`
}

type OperatorOption struct {
	ID    int                 `json:"id"`
	Name  model.LocalizedText `json:"name"`
	Count int                 `json:"count"`
}

type SlotOption struct {
	Value    string `json:"value"`
	FromHour int    `json:"fromHour"`
	ToHour   int    `json:"toHour"`
	Count    int    `json:"count"`
}
