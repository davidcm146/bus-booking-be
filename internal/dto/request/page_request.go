package request

// PageRequest is the paging part of a list query string.
type PageRequest struct {
	Limit int `form:"limit" binding:"omitempty,gt=0"`
	Page  int `form:"page" binding:"omitempty,gt=0"`
}
