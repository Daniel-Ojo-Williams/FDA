package helpers

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
)

var Validate = validator.New(validator.WithRequiredStructEnabled())

func ValidateRequestBody(s any) error {
	Validate.RegisterTagNameFunc(func(field reflect.StructField) string {
		name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		if name == "-" {
			return ""
		}
		return name
	})

	if err := Validate.Struct(s); err != nil {
		if e := FormatErrors(err.(validator.ValidationErrors)); e != "" {
			return errors.New(e)
		}
	}

	return nil
}

func FormatErrors(e validator.ValidationErrors) string {

	var errString strings.Builder
	for i, e := range e {
		if i > 0 {
			fmt.Fprintf(&errString, ", ")
		}
		fmt.Println(e.Tag(), e.ActualTag(), e.Param(), e.Field(), e.Value())
		switch e.Tag() {
		case "required":
			fmt.Fprintf(&errString, "%s is required", e.Field())
		case "len":
			fmt.Fprintf(&errString, "%s must be %s characters long", e.Field(), e.Param())
		case "gt":
			fmt.Fprintf(&errString, "%s must be greater than %s", e.Field(), e.Param())
		case "lte":
			fmt.Fprintf(&errString, "%s must be less than or equal to %s", e.Field(), e.Param())
		case "oneof":
			fmt.Fprintf(&errString, "%s must be one of %s", e.Field(), strings.Join(strings.Split(e.Param(), " "), ", "))
		default:
			fmt.Fprintf(&errString, "%s is invalid", e.Field())
		}
	}

	return errString.String()
}