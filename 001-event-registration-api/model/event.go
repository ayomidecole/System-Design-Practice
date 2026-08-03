package model

import "errors"

var (
	ErrInvalidEventID   = errors.New("Invalid Event ID")
	ErrInvalidEventName = errors.New("Invalid Event Name")
	ErrInvalidCapacity  = errors.New("Invalid Capacity")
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
