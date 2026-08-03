package model

import (
	"errors"
	"testing"
)

func TestNewEventRejectsEmptyID(t *testing.T) {
	event, err := NewEvent("", "Go Workshop", 25)

	if !errors.Is(err, ErrInvalidEventID) {
		t.Fatalf("expected ErrInvalidEventID, got %v", err)
	}
	if event != (Event{}) {
		t.Fatalf("expected an empty event, got %+v", event)
	}
}

func TestNewEventRejectsEmptyName(t *testing.T) {
	event, err := NewEvent("event-101", "", 25)

	if !errors.Is(err, ErrInvalidEventName) {
		t.Fatalf("expected ErrInvalidEventName, got %v", err)
	}
	if event != (Event{}) {
		t.Fatalf("expected an empty event, got %+v", event)
	}
}

func TestNewEventRejectsNonPositiveCapacity(t *testing.T) {
	tests := []struct {
		name     string
		capacity int
	}{
		{name: "zero capacity", capacity: 0},
		{name: "negative capacity", capacity: -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			event, err := NewEvent("event-101", "Go Workshop", tt.capacity)

			if !errors.Is(err, ErrInvalidCapacity) {
				t.Fatalf("expected ErrInvalidCapacity, got %v", err)
			}
			if event != (Event{}) {
				t.Fatalf("expected an empty event, got %+v", event)
			}
		})
	}
}

func TestNewEventReturnsValidEvent(t *testing.T) {
	event, err := NewEvent("event-101", "Go Workshop", 25)

	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if event.ID != "event-101" {
		t.Errorf("expected ID event-101, got %q", event.ID)
	}
	if event.Name != "Go Workshop" {
		t.Errorf("expected name Go Workshop, got %q", event.Name)
	}
	if event.Capacity != 25 {
		t.Errorf("expected capacity 25, got %d", event.Capacity)
	}
}
