package validator

import (
	"github.com/go-playground/validator/v10"
)

type Validate struct {
	validate *validator.Validate
}

func (v *Validate) ValidateStruct(r any) error {
	return v.validate.Struct(r)
}

func NewValidator() *Validate {
	return &Validate{
		validate: validator.New(),
	}
}
