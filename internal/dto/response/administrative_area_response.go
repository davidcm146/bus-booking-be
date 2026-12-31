package response

import "github.com/davidcm146/bus-booking-be/internal/model"

// AdministrativeAreaResponse is the outbound DTO for an administrative area.
type AdministrativeAreaResponse struct {
	ID        int                 `json:"id"`
	Name      model.LocalizedText `json:"name"`
	Code      *string             `json:"code"`
	Latitude  *float64            `json:"latitude"`
	Longitude *float64            `json:"longitude"`
}

// ToAdministrativeAreaResponse maps a domain model to a response DTO.
func ToAdministrativeAreaResponse(a *model.AdministrativeArea) AdministrativeAreaResponse {
	return AdministrativeAreaResponse{
		ID:        a.ID,
		Name:      a.Name.Data,
		Code:      a.Code,
		Latitude:  a.Latitude,
		Longitude: a.Longitude,
	}
}

// ToAdministrativeAreaResponses maps a slice of domain models to response DTOs.
func ToAdministrativeAreaResponses(areas []model.AdministrativeArea) []AdministrativeAreaResponse {
	responses := make([]AdministrativeAreaResponse, len(areas))
	for i := range areas {
		responses[i] = ToAdministrativeAreaResponse(&areas[i])
	}
	return responses
}
