package wrappers

type PagedResult[T any] struct {
	Items        []T    `json:"items"`
	TotalItems   int32  `json:"total_items"`
	CurrentPage  int32  `json:"current_page"`
	TotalPages   int32  `json:"total_pages"`
	Success      bool   `json:"success"`
	ErrorMessage string `json:"error_message,omitempty"`
}
