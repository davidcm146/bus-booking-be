package service

import (
	"context"
	"time"

	"github.com/davidcm146/bus-booking-be/internal/dto/request"
	"github.com/davidcm146/bus-booking-be/internal/dto/response"
	"github.com/davidcm146/bus-booking-be/internal/repository"
	"github.com/davidcm146/bus-booking-be/internal/shared/constant"
	"github.com/davidcm146/bus-booking-be/internal/utils"
)

type tripServiceImpl struct {
	tripRepo repository.TripRepository
	seatRepo repository.SeatInventoryRepository
	now      func() time.Time
}

func NewTripService(tripRepo repository.TripRepository, seatRepo repository.SeatInventoryRepository) TripService {
	return &tripServiceImpl{tripRepo: tripRepo, seatRepo: seatRepo, now: time.Now}
}

func (s *tripServiceImpl) SearchTrips(ctx context.Context, req request.SearchTripsRequest) (*response.Page[response.TripResponse], error) {
	now := s.now()
	limit, offset := utils.Paginate(req.Page, req.Limit, constant.DefaultTripPageSize, constant.MaxTripPageSize)
	filter := repository.TripSearchFilter{
		OriginAreaID:      req.OriginID,
		DestinationAreaID: req.DestinationID,
		DepartureFrom:     now,
		OperatorIDs:       req.OperatorIDs,
		VehicleTypes:      req.VehicleTypes,
		Amenities:         req.Amenities,
		DepartureHours:    slotHours(req.DepartureSlots),
		MinPrice:          req.MinPrice,
		MaxPrice:          req.MaxPrice,
		MinSeats:          req.Passengers,
		Sort:              req.Sort,
		Limit:             limit,
		Offset:            offset,
	}

	page := &response.Page[response.TripResponse]{Items: []response.TripResponse{}, Page: max(req.Page, 1), Limit: limit}

	if req.DepartureDate != "" {
		var err error
		filter.DepartureFrom, filter.DepartureTo, err = departureWindow(req.DepartureDate, now)
		if err != nil {
			return nil, err
		}
		if !filter.DepartureFrom.Before(filter.DepartureTo) {
			return page, nil
		}
	}

	if req.ArrivalDate != "" {
		day, err := utils.ParseLocalDay(req.ArrivalDate)
		if err != nil {
			return nil, err
		}
		filter.ArrivalFrom, filter.ArrivalTo = day, day.AddDate(0, 0, 1)
		if !now.Before(filter.ArrivalTo) {
			return page, nil
		}
	}

	trips, err := s.tripRepo.Search(ctx, filter)
	if err != nil {
		return nil, err
	}

	page.Items = response.ToTripResponses(trips)

	page.Total, err = s.tripRepo.Count(ctx, filter)
	if err != nil {
		return nil, err
	}
	return page, nil
}

func (s *tripServiceImpl) GetTripByID(ctx context.Context, id int) (*response.TripResponse, error) {
	trip, err := s.tripRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	resp := response.ToTripResponse(trip)
	return &resp, nil
}

func (s *tripServiceImpl) GetTripSeats(ctx context.Context, id int) ([]response.SeatResponse, error) {
	if _, err := s.tripRepo.FindByID(ctx, id); err != nil {
		return nil, err
	}
	seats, err := s.seatRepo.FindByTrip(ctx, id)
	if err != nil {
		return nil, err
	}
	return response.ToSeatResponses(seats), nil
}

// departureWindow is the part of the local day that has not departed yet; it is empty for past days.
func departureWindow(date string, now time.Time) (from, to time.Time, err error) {
	day, err := utils.ParseLocalDay(date)
	if err != nil {
		return from, to, err
	}
	return utils.Later(day, now), day.AddDate(0, 0, 1), nil
}
