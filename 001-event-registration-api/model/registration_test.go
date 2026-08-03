package model

import (
	"errors"
	"testing"
)

func TestNewRegistrationReturnsValidRegistration(t *testing.T) {
	registration, err := NewRegistration("event-101", "attendee-42")

	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if registration.EventID != "event-101" {
		t.Errorf("expected event ID event-101, got %q", registration.EventID)
	}
	if registration.AttendeeID != "attendee-42" {
		t.Errorf("expected attendee ID attendee-42, got %q", registration.AttendeeID)
	}
}


func TestEmptyEventIDReturnsInvalidRegistration(t *testing.T) {
	registration, err := NewRegistration("", "attendee-42")

	if !errors.Is(err, ErrInvalidEventID) {
		t.Fatalf("expected ErrInvalidEventID, got %v", err)
	}

	if registration != (Registration{}) {
		t.Fatalf("expected an empty registration, got %+v", registration)
	}
	
}
func TestEmptyAttendeeIDReturnsInvalidRegistration(t *testing.T) {
	registration, err := NewRegistration("event-101", "")

	if !errors.Is(err, ErrInvalidAttendeeID) {
		t.Fatalf("expected ErrInvalidAttendeeID, got %v", err)
	}

	if registration != (Registration{}) {
		t.Fatalf("expected an empty registration, got %+v", registration)
	}
	
}
