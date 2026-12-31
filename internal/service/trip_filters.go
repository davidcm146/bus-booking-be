package service

import (
	"cmp"
	"context"
	"slices"

	"github.com/davidcm146/bus-booking-be/internal/dto/request"
	"github.com/davidcm146/bus-booking-be/internal/dto/response"
	"github.com/davidcm146/bus-booking-be/internal/repository"
	"github.com/davidcm146/bus-booking-be/internal/utils"
)

type departureSlot struct {
	value    string
	from, to int
}

// departureSlots covers all 24 hours; night wraps past midnight.
var departureSlots = []departureSlot{
	{"morning", 6, 11},
	{"midday", 11, 14},
	{"afternoon", 14, 18},
	{"evening", 18, 23},
	{"night", 23, 6},
}

func (s departureSlot) contains(hour int) bool {
	if s.from < s.to {
		return hour >= s.from && hour < s.to
	}
	return hour >= s.from || hour < s.to
}

func (s *tripServiceImpl) GetTripFilters(ctx context.Context, req request.TripFiltersRequest) (*response.TripFiltersResponse, error) {
	from, to, err := departureWindow(req.DepartureDate, s.now())
	if err != nil {
		return nil, err
	}

	var facets []repository.TripFacet
	if from.Before(to) {
		facets, err = s.tripRepo.FindFacets(ctx, repository.TripSearchFilter{
			OriginAreaID:      req.OriginID,
			DestinationAreaID: req.DestinationID,
			DepartureFrom:     from,
			DepartureTo:       to,
		})
		if err != nil {
			return nil, err
		}
	}

	return buildTripFilters(facets), nil
}

func buildTripFilters(facets []repository.TripFacet) *response.TripFiltersResponse {
	res := &response.TripFiltersResponse{DepartureSlots: []response.SlotOption{}}
	operators := map[int]response.OperatorOption{}
	types, amenities, slots := map[string]int{}, map[string]int{}, map[string]int{}

	for _, f := range facets {
		if res.Price == nil {
			res.Price = &response.PriceRange{Min: f.BasePrice, Max: f.BasePrice}
		}
		res.Price.Min = min(res.Price.Min, f.BasePrice)
		res.Price.Max = max(res.Price.Max, f.BasePrice)

		op := operators[f.OperatorID]
		op.ID, op.Name = f.OperatorID, f.OperatorName.Data
		op.Count++
		operators[f.OperatorID] = op

		types[f.VehicleType]++
		for _, name := range f.Amenities.Data.Enabled() {
			amenities[name]++
		}
		hour := f.DepartureTime.In(utils.BusinessLocation).Hour()
		for _, slot := range departureSlots {
			if slot.contains(hour) {
				slots[slot.value]++
			}
		}
	}

	res.Operators = make([]response.OperatorOption, 0, len(operators))
	for _, op := range operators {
		res.Operators = append(res.Operators, op)
	}
	slices.SortFunc(res.Operators, func(a, b response.OperatorOption) int {
		return cmp.Or(cmp.Compare(b.Count, a.Count), cmp.Compare(a.ID, b.ID))
	})
	res.VehicleTypes, res.Amenities = toFilterOptions(types), toFilterOptions(amenities)
	for _, slot := range departureSlots {
		if n := slots[slot.value]; n > 0 {
			res.DepartureSlots = append(res.DepartureSlots, response.SlotOption{Value: slot.value, FromHour: slot.from, ToHour: slot.to, Count: n})
		}
	}
	return res
}

// toFilterOptions orders by count
func toFilterOptions(counts map[string]int) []response.FilterOption {
	options := make([]response.FilterOption, 0, len(counts))
	for value, n := range counts {
		options = append(options, response.FilterOption{Value: value, Count: n})
	}
	slices.SortFunc(options, func(a, b response.FilterOption) int {
		return cmp.Or(cmp.Compare(b.Count, a.Count), cmp.Compare(a.Value, b.Value))
	})
	return options
}

// slotHours expands slot names into local hours, e.g. midday -> 11, 12, 13.
func slotHours(names []string) []int {
	var hours []int
	for hour := range 24 {
		for _, slot := range departureSlots {
			if slot.contains(hour) && slices.Contains(names, slot.value) {
				hours = append(hours, hour)
			}
		}
	}
	return hours
}
