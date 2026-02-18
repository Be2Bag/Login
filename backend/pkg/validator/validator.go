package validator

import "github.com/go-playground/validator/v10"

type Validator struct {
	v *validator.Validate
}

func New() *Validator {
	return &Validator{v: validator.New()}
}

func (val *Validator) ValidateStruct(s interface{}) map[string]string {
	err := val.v.Struct(s)
	if err == nil {
		return nil
	}

	errs := make(map[string]string)

	for _, e := range err.(validator.ValidationErrors) { //nolint:errorlint // ValidationErrors เป็น concrete type เสมอในกรณีนี้
		errs[e.Field()] = e.Tag()
	}

	return errs
}
