package dto

type Output[T any] struct {
	Body struct {
		Data    T      `json:"data"`
		Code    string `json:"code"`
		Message string `json:"message"`
	}
}

func Success[T any](data T) *Output[T] {
	out := &Output[T]{}
	out.Body.Code = "success"
	out.Body.Data = data
	return out
}
