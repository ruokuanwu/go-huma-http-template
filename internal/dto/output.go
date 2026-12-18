package dto

type Output[T any] struct {
	Body struct {
		Data    T      `json:"data"`
		Code    int    `json:"code"`
		Message string `json:"message"`
	}
}
