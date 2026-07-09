package helpers

import "net/http"

type ApiResponse[T any] struct {
	Data     *T        `json:"data,omitempty"`
	Message  string    `json:"message,omitempty"`
	Code     string    `json:"code,omitempty"`
	Metadata *Metadata `json:"metadata,omitempty"`
}

func EmptyResponse(w http.ResponseWriter, message string, status int) error {
	return Response[any](w, message, status, nil)
}

func ErrorResponse(w http.ResponseWriter, message string, status int, code string) error {
	if err := Encode(
		w,
		status,
		ApiResponse[any]{
			Message: message,
			Code:    code,
		},
	); err != nil {
		return NewErrWithStatus(http.StatusInternalServerError, err.Error(), "UNKNOWN_ERROR")
	}

	return nil
}

type Metadata struct {
	Total    int  `json:"total"`
	HasMore  bool `json:"has_more"`
	Page     int  `json:"page"`
	NextPage int  `json:"next_page"`
}

func Response[T any](w http.ResponseWriter, message string, status int, data *T) error {
	if err := Encode(
		w,
		status,
		ApiResponse[T]{
			Message: message,
			Data:    data,
		},
	); err != nil {
		return NewErrWithStatus(http.StatusInternalServerError, err.Error(), "UNKNOWN_ERROR")
	}

	return nil
}

func ResponseWithMetadata[T any](w http.ResponseWriter, message string, status int, data *T, metadata Metadata) error {
	if err := Encode(
		w,
		status,
		ApiResponse[T]{
			Message:  message,
			Data:     data,
			Metadata: &metadata,
		},
	); err != nil {
		return NewErrWithStatus(http.StatusInternalServerError, err.Error(), "UNKNOWN_ERROR")
	}

	return nil
}
