package service

import "fmt"

// ErrNotFound is returned when a room cannot be located.
type ErrNotFound struct {
	RoomID string
}

func (e *ErrNotFound) Error() string {
	return fmt.Sprintf("room %s not found", e.RoomID)
}

// ErrVersionConflict is returned when optimistic locking fails.
type ErrVersionConflict struct {
	RoomID string
}

func (e *ErrVersionConflict) Error() string {
	return fmt.Sprintf("room %s has been modified; retry", e.RoomID)
}

// IsNotFound reports whether err is an ErrNotFound.
func IsNotFound(err error) bool {
	_, ok := err.(*ErrNotFound)
	return ok
}

// IsVersionConflict reports whether err is an ErrVersionConflict.
func IsVersionConflict(err error) bool {
	_, ok := err.(*ErrVersionConflict)
	return ok
}
