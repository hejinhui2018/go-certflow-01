package domain

import "errors"

var (
	ErrInvalidCommand   = errors.New("invalid command")
	ErrNotFound         = errors.New("certificate not found")
	ErrInvalidTransition = errors.New("invalid state transition")
	ErrInvalidPayload   = errors.New("invalid event payload")
	ErrStoreCorrupt     = errors.New("store data is corrupt")
)

