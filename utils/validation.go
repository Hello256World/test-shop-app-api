package utils

import (
	"regexp"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

func phoneValidation(fl validator.FieldLevel) bool {
	phone := fl.Field().String()
	regex := `^(\+?\d{1,3}[-. ]?)?(\(?\d{3}\)?[-. ]?)?\d{3}[-. ]?\d{4}$`
	matched, _ := regexp.MatchString(regex, phone)
	return matched
}

func Validation() {
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		v.RegisterValidation("phone", phoneValidation)
	}
}
