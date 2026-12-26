package response

import "github.com/davidcm146/bus-booking-be/internal/model"

// SeatResponse is one seat of a trip's seat map.
type SeatResponse struct {
	SeatNo string           `json:"seatNo"`
	Floor  *int             `json:"floor"`
	Row    *int             `json:"row"`
	Column *int             `json:"column"`
	Type   *string          `json:"type"`
	Price  int64            `json:"price"`
	Status model.SeatStatus `json:"status"`
}

func ToSeatResponses(seats []model.SeatInventory) []SeatResponse {
	res := make([]SeatResponse, len(seats))
	for i, s := range seats {
		res[i] = SeatResponse{SeatNo: s.SeatNo, Floor: s.Floor, Row: s.RowNo, Column: s.ColumnNo, Type: s.Type, Price: s.Price, Status: s.Status}
	}
	return res
}
