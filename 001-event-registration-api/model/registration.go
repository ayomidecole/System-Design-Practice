package model

import "errors"

var ErrInvalidAttendeeID = errors.New("invalid attendee ID")

type Registration struct {
	EventID    string
	AttendeeID string
}

func NewRegistration(eventID string, attendeeID string) (Registration, error) {
	if eventID == "" {
		return Registration{}, ErrInvalidEventID
	}

	if attendeeID == "" {
		return Registration{}, ErrInvalidAttendeeID
	}

	return Registration{
		EventID:    eventID,
		AttendeeID: attendeeID,
	}, nil
}
