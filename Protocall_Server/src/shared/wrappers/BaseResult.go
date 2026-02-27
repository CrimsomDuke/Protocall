package wrappers

type BaseResult[T any] struct {
	Success      bool   `json:"success"`
	ErrorMessage string `json:"error_message,omitempty"`
	Result       T      `json:"result,omitempty"`
}
