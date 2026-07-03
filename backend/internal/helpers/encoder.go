package helpers

import (
	"encoding/json"
	"fmt"
	"net/http"
)


func Encode[T any](w http.ResponseWriter, status int, v T) error {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(v); err != nil {
		return fmt.Errorf("encoding response error: %w", err)
	}
	return nil
}