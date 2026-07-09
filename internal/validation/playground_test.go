package validation_test

import (
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/require"

	"github.com/chronowheel/gateway/internal/validation"
)

type UserTestStruct struct {
	Name  string `validate:"required"`
	Email string `validate:"required,email"`
	Age   int    `validate:"gte=18"`
}

func TestPlayground_Validate(t *testing.T) {
	vEngine := validator.New()

	cv := &validation.Playground{
		Validator: vEngine,
	}

	t.Run("success - fully valid structural payload passes validation", func(t *testing.T) {
		validData := UserTestStruct{
			Name:  "Alex",
			Email: "alex@chronowheel.com",
			Age:   25,
		}

		err := cv.Validate(validData)
		require.NoError(t, err)
	})

	t.Run("failure - missing or invalid fields trigger structural errors", func(t *testing.T) {
		invalidData := UserTestStruct{
			Name:  "",                  // Fails 'required'
			Email: "not-an-email-addr", // Fails 'email'
			Age:   16,                  // Fails 'gte=18'
		}

		err := cv.Validate(invalidData)

		require.Error(t, err)
		require.Contains(t, err.Error(), "validation error:")

		var validationErrors validator.ValidationErrors
		require.ErrorAs(t, err, &validationErrors)
		require.Len(t, validationErrors, 3, "Expected exactly 3 structural field errors")
	})
}
