package request

// SearchTripsRequest is the inbound DTO for searching trips (query string).
// OriginID / DestinationID are administrative area ids (province or ward);
// DepartureDate is the local departure date in Asia/Ho_Chi_Minh.
type SearchTripsRequest struct {
	OriginID       int      `form:"originId" binding:"omitempty,gt=0"`
	DestinationID  int      `form:"destinationId" binding:"omitempty,gt=0,nefield=OriginID"`
	DepartureDate  string   `form:"departureDate" binding:"omitempty,datetime=2006-01-02"`
	ArrivalDate    string   `form:"arrivalDate" binding:"omitempty,datetime=2006-01-02"`
	OperatorIDs    []int    `form:"operatorId" binding:"omitempty,max=20,dive,gt=0"`
	VehicleTypes   []string `form:"vehicleType" binding:"omitempty,max=10,dive,oneof=seat sleeper limousine"`
	Amenities      []string `form:"amenity" binding:"omitempty,max=10,dive,oneof=wifi toilet water blanket tv usb_charger air_conditioner"`
	DepartureSlots []string `form:"departureSlot" binding:"omitempty,max=5,dive,oneof=morning midday afternoon evening night"`
	MinPrice       int64    `form:"minPrice" binding:"omitempty,gte=0"`
	MaxPrice       int64    `form:"maxPrice" binding:"omitempty,gtefield=MinPrice"`
	Passengers     int      `form:"passengers" binding:"omitempty,gt=0,max=10"`
	Sort           string   `form:"sort" binding:"omitempty,oneof=departure_asc departure_desc price_asc price_desc"`
	Limit          int      `form:"limit" binding:"omitempty,gt=0"`
	Page           int      `form:"page" binding:"omitempty,gt=0"`
}

// TripFiltersRequest asks which filters apply to one route on one local day.
type TripFiltersRequest struct {
	OriginID      int    `form:"originId" binding:"required,gt=0"`
	DestinationID int    `form:"destinationId" binding:"required,gt=0,nefield=OriginID"`
	DepartureDate string `form:"departureDate" binding:"required,datetime=2006-01-02"`
}
