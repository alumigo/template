package template

import (
	"github.com/alumigo/errors"
)

func CallbackFromConversion(
	conversion func(any) (string, bool, error),
) func(any) (string, error) {

	return func(value any) (string, error) {

		result, ok, err := conversion(value)
		if ok || err != nil {
			return result, err
		}

		return "", errors.NewConversionFromValue(value, "")
	}

}
