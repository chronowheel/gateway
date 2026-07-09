package validation

import (
	"fmt"

	"github.com/go-playground/validator/v10"
)

type Playground struct {
	Validator *validator.Validate
}

func (cv *Playground) Validate(i any) error {
	if err := cv.Validator.Struct(i); err != nil {
		return fmt.Errorf("validation error: %w", err)
	}

	return nil
}
