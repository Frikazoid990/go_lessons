package agent

import (
	"errors"
	"strings"
)

var ErrInvalidID = errors.New("invalid agent id")

type ID string

func ParseID(value string) (ID, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", ErrInvalidID
	}
	return ID(value), nil
}
