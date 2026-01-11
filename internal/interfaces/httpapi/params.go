package httpapi

import (
	"errors"
	"strconv"
)

var ErrInvalidParam = errors.New("invalid parameter")

func ParsePositiveIntParam(value string) (int, error) {
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, ErrInvalidParam
	}
	if parsed <= 0 {
		return 0, ErrInvalidParam
	}

	return parsed, nil
}
