package helpers

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strings"

	"github.com/gorilla/schema"
)

type MalformedRequest struct {
	Status int
	Msg    string
}

func (mr *MalformedRequest) Error() string {
	return mr.Msg
}

var decoder = schema.NewDecoder()

func DecodeJSONBody[T any](w http.ResponseWriter, r *http.Request, dst *T) error {
	ct := r.Header.Get("Content-Type")

	if ct != "" {
		mediaType := strings.ToLower(strings.TrimSpace(strings.Split(ct, ";")[0]))

		switch mediaType {
		case "application/json":
			r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
			dec := json.NewDecoder(r.Body)
			dec.DisallowUnknownFields()

			err := dec.Decode(&dst)
			if err != nil {
				var syntaxError *json.SyntaxError
				var unmarshalTypeError *json.UnmarshalTypeError
				var maxBytesError *http.MaxBytesError

				switch {
				case errors.As(err, &syntaxError):
					Msg := fmt.Sprintf("Request body contains badly formed JSON (at position %d)", syntaxError.Offset)
					return &MalformedRequest{Status: http.StatusBadRequest, Msg: Msg}

				case errors.Is(err, io.ErrUnexpectedEOF):
					Msg := "Request body contains badly-formed JSON"
					return &MalformedRequest{Status: http.StatusRequestEntityTooLarge, Msg: Msg}

				case errors.As(err, &unmarshalTypeError):
					fieldName := unmarshalTypeError.Field
					var expected string
					switch unmarshalTypeError.Type.Kind() {
					case reflect.Float64,
						reflect.Float32,
						reflect.Int64,
						reflect.Int32,
						reflect.Int:
						expected = "number"
					default:
						expected = unmarshalTypeError.Type.String()
					}

					Msg := fmt.Sprintf("Invalid type for %s, expects %s", fieldName, expected)
					return &MalformedRequest{Status: http.StatusBadRequest, Msg: Msg}

				case strings.HasPrefix(err.Error(), "json: unknown field"):
					fieldName := strings.TrimPrefix(err.Error(), "json: unknown field")
					Msg := fmt.Sprintf("Request body contains unknown field: %s", strings.ReplaceAll(fieldName, `"`, ""))
					return &MalformedRequest{Status: http.StatusBadRequest, Msg: Msg}
				case errors.Is(err, io.EOF):
					message := "Request body must not be empty"
					return &MalformedRequest{Status: http.StatusBadRequest, Msg: message}
				case errors.As(err, &maxBytesError):
					Msg := fmt.Sprintf("Request body must not be larger than %d bytes", maxBytesError.Limit)
					return &MalformedRequest{Status: http.StatusRequestEntityTooLarge, Msg: Msg}
				default:
					return err
				}
			}

			if err = dec.Decode(&struct{}{}); err != nil && !errors.Is(err, io.EOF) {
				Msg := "Request body must only contain a single JSON object"
				return &MalformedRequest{Status: http.StatusBadRequest, Msg: Msg}
			}
		case "multipart/form-data":
			http.MaxBytesReader(w, r.Body, 5<<20)
			r.ParseMultipartForm(5 << 20)

			decoder.IgnoreUnknownKeys(true)
			err := decoder.Decode(dst, r.PostForm)

			if err != nil {
				if multiErr, ok := errors.AsType[schema.MultiError](err); ok {
					for field, fieldErr := range multiErr {
						if e, ok := errors.AsType[schema.ConversionError](fieldErr); ok {
							expectedType := e.Type
							isExpectingNumberType := strings.Contains(expectedType.Name(), "int") || strings.Contains(expectedType.Name(), "float")
							if isExpectingNumberType {
								return &MalformedRequest{Status: http.StatusUnprocessableEntity, Msg: fmt.Sprintf("%s should be a number", field)}
							}
							isExpectingBooleanType := strings.Contains(expectedType.Name(), "bool")
							if isExpectingBooleanType {
								return &MalformedRequest{Status: http.StatusUnprocessableEntity, Msg: fmt.Sprintf("%s should be a boolean value", field)}
							}
						}

					}
				}
				return &MalformedRequest{Status: http.StatusInternalServerError, Msg: "Something went wrong"}
			}

		default:
			Msg := "Invalid media type specified."
			return &MalformedRequest{Status: http.StatusUnsupportedMediaType, Msg: Msg}

		}
	} else {
		Msg := "Content-Type not specified"
		return &MalformedRequest{Status: http.StatusUnsupportedMediaType, Msg: Msg}
	}

	return nil
}
