package request

type SearchAdministrativeAreasRequest struct {
	Search string `form:"search" binding:"omitempty,max=100"`
	Limit  int    `form:"limit" binding:"omitempty,gt=0"`
	Page   int    `form:"page" binding:"omitempty,gt=0"`
}
