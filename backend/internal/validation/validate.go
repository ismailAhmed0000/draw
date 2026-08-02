package validation

import (
	"time"

	"github.com/go-playground/validator/v10"
)

var instance *validator.Validate

func init() {
	instance = validator.New()
	_ = instance.RegisterValidation("iana_tz", func(fl validator.FieldLevel) bool {
		tz := fl.Field().String()
		if tz == "" {
			return true // empty is allowed, callers default it server-side
		}
		_, err := time.LoadLocation(tz)
		return err == nil
	})
}

func Struct(s interface{}) error {
	return instance.Struct(s)
}
