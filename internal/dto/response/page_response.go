package response

// Page is one page of a list; Page and Limit are the values actually used.
type Page[T any] struct {
	Items []T
	Total int64
	Page  int
	Limit int
}
