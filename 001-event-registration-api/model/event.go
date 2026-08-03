package model

import "errors"

var (
	ErrInvalidEventID   = errors.New("invalid event ID")
	ErrInvalidEventName = errors.New("invalid event name")
	ErrInvalidCapacity  = errors.New("invalid capacity")
)

type Event struct {
	ID       string
	Name     string
	Capacity int
}

func NewEvent(id string, name string, capacity int) (Event, error) {
	if id == "" {
		return Event{}, ErrInvalidEventID
	}

	if name == "" {
		return Event{}, ErrInvalidEventName
	}

	if capacity <= 0 {
		return Event{}, ErrInvalidCapacity
	}

	return Event{
		ID:       id,
		Name:     name,
		Capacity: capacity,
	}, nil
}
