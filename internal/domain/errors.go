package domain

import "errors"

var (
	ErrItemNotFound    = errors.New("Item not found in history")
	ErrClipboardAccess = errors.New("Cannot access clipboard")
	ErrInvalidIndex    = errors.New("Invalid index")
)
