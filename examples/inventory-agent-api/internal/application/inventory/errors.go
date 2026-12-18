package inventory

import "errors"

var (
	ErrInvalidAgentID  = errors.New("invalid agent id")
	ErrInvalidCategory = errors.New("invalid inventory category")
	ErrEmptyPayload    = errors.New("inventory payload is empty")
)
