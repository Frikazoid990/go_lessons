package inventory

import "errors"

var ErrInvalidCategory = errors.New("invalid inventory category")

type Category string

const (
	CategorySoftware Category = "software"
	CategoryHardware Category = "hardware"
)

func ParseCategory(value string) (Category, error) {
	category := Category(value)
	switch category {
	case CategorySoftware, CategoryHardware:
		return category, nil
	default:
		return "", ErrInvalidCategory
	}
}
