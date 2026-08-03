package service

import (
	"errors"
	"testing"

	"example.com/event-registration-api/model"
)

// fakeRegistrationStore records the service's interaction with its store dependency.
// It is test infrastructure, not the in-memory store the application will eventually use.
type fakeRegistrationStore struct {
	existingRegistrations map[model.Registration]struct{}
	existsCalls           int
	saveCalls             int
	savedRegistration     model.Registration
	saveErr               error
}

func (s *fakeRegistrationStore) RegistrationExists(eventID string, attendeeID string) bool {
	s.existsCalls++
	registration := model.Registration{EventID: eventID, AttendeeID: attendeeID}
	_, exists := s.existingRegistrations[registration]
	return exists
}

func (s *fakeRegistrationStore) SaveRegistration(registration model.Registration) error {
	s.saveCalls++
	s.savedRegistration = registration
	return s.saveErr
}

func registrationStoreContaining(registration model.Registration) *fakeRegistrationStore {
	return &fakeRegistrationStore{
		existingRegistrations: map[model.Registration]struct{}{registration: {}},
	}
}

// fakeEventStore records event lookups and returns events configured by each test.
type fakeEventStore struct {
	events    map[string]model.Event
	findCalls int
}

func (s *fakeEventStore) FindEvent(eventID string) (model.Event, bool) {
	s.findCalls++
	event, found := s.events[eventID]
	return event, found
}

func eventStoreContaining(event model.Event) *fakeEventStore {
	return &fakeEventStore{
		events: map[string]model.Event{event.ID: event},
	}
}

func TestRegisterSavesValidRegistration(t *testing.T) {
	eventStore := eventStoreContaining(model.Event{ID: "event-101", Name: "Go Workshop", Capacity: 25})
	registrationStore := &fakeRegistrationStore{}
	service := NewRegistrationService(eventStore, registrationStore)

	registration, err := service.Register("event-101", "attendee-42")

	if err != nil {
		t.Fatalf("Register() error = %v; want nil", err)
	}
	want := model.Registration{EventID: "event-101", AttendeeID: "attendee-42"}
	if registration != want {
		t.Fatalf("Register() registration = %+v; want %+v", registration, want)
	}
	if eventStore.findCalls != 1 {
		t.Fatalf("FindEvent() calls = %d; want 1", eventStore.findCalls)
	}
	if registrationStore.existsCalls != 1 {
		t.Fatalf("RegistrationExists() calls = %d; want 1", registrationStore.existsCalls)
	}
	if registrationStore.saveCalls != 1 {
		t.Fatalf("SaveRegistration() calls = %d; want 1", registrationStore.saveCalls)
	}
	if registrationStore.savedRegistration != want {
		t.Fatalf("SaveRegistration() registration = %+v; want %+v", registrationStore.savedRegistration, want)
	}
}

func TestRegisterRejectsInvalidRegistrationWithoutSaving(t *testing.T) {
	eventStore := &fakeEventStore{}
	registrationStore := &fakeRegistrationStore{}
	service := NewRegistrationService(eventStore, registrationStore)

	registration, err := service.Register("event-101", "")

	if !errors.Is(err, model.ErrInvalidAttendeeID) {
		t.Fatalf("Register() error = %v; want ErrInvalidAttendeeID", err)
	}
	if registration != (model.Registration{}) {
		t.Fatalf("Register() registration = %+v; want zero value", registration)
	}
	if eventStore.findCalls != 0 {
		t.Fatalf("FindEvent() calls = %d; want 0", eventStore.findCalls)
	}
	if registrationStore.existsCalls != 0 {
		t.Fatalf("RegistrationExists() calls = %d; want 0", registrationStore.existsCalls)
	}
	if registrationStore.saveCalls != 0 {
		t.Fatalf("SaveRegistration() calls = %d; want 0", registrationStore.saveCalls)
	}
}

func TestRegisterRejectsMissingEventWithoutSaving(t *testing.T) {
	eventStore := &fakeEventStore{}
	registrationStore := &fakeRegistrationStore{}
	service := NewRegistrationService(eventStore, registrationStore)

	registration, err := service.Register("missing-event", "attendee-42")

	if !errors.Is(err, ErrEventNotFound) {
		t.Fatalf("Register() error = %v; want ErrEventNotFound", err)
	}
	if registration != (model.Registration{}) {
		t.Fatalf("Register() registration = %+v; want zero value", registration)
	}
	if eventStore.findCalls != 1 {
		t.Fatalf("FindEvent() calls = %d; want 1", eventStore.findCalls)
	}
	if registrationStore.existsCalls != 0 {
		t.Fatalf("RegistrationExists() calls = %d; want 0", registrationStore.existsCalls)
	}
	if registrationStore.saveCalls != 0 {
		t.Fatalf("SaveRegistration() calls = %d; want 0", registrationStore.saveCalls)
	}
}

func TestRegisterRejectsDuplicateRegistrationWithoutSaving(t *testing.T) {
	eventStore := eventStoreContaining(model.Event{ID: "event-101", Name: "Go Workshop", Capacity: 25})
	existing := model.Registration{EventID: "event-101", AttendeeID: "attendee-42"}
	registrationStore := registrationStoreContaining(existing)
	service := NewRegistrationService(eventStore, registrationStore)

	registration, err := service.Register("event-101", "attendee-42")

	if !errors.Is(err, ErrAlreadyRegistered) {
		t.Fatalf("Register() error = %v; want ErrAlreadyRegistered", err)
	}
	if registration != (model.Registration{}) {
		t.Fatalf("Register() registration = %+v; want zero value", registration)
	}
	if eventStore.findCalls != 1 {
		t.Fatalf("FindEvent() calls = %d; want 1", eventStore.findCalls)
	}
	if registrationStore.existsCalls != 1 {
		t.Fatalf("RegistrationExists() calls = %d; want 1", registrationStore.existsCalls)
	}
	if registrationStore.saveCalls != 0 {
		t.Fatalf("SaveRegistration() calls = %d; want 0", registrationStore.saveCalls)
	}
}

func TestRegisterReturnsSaveFailure(t *testing.T) {
	errSave := errors.New("save registration")
	eventStore := eventStoreContaining(model.Event{ID: "event-101", Name: "Go Workshop", Capacity: 25})
	registrationStore := &fakeRegistrationStore{saveErr: errSave}
	service := NewRegistrationService(eventStore, registrationStore)

	registration, err := service.Register("event-101", "attendee-42")

	if !errors.Is(err, errSave) {
		t.Fatalf("Register() error = %v; want save error", err)
	}
	if registration != (model.Registration{}) {
		t.Fatalf("Register() registration = %+v; want zero value", registration)
	}
	if eventStore.findCalls != 1 {
		t.Fatalf("FindEvent() calls = %d; want 1", eventStore.findCalls)
	}
	if registrationStore.existsCalls != 1 {
		t.Fatalf("RegistrationExists() calls = %d; want 1", registrationStore.existsCalls)
	}
	if registrationStore.saveCalls != 1 {
		t.Fatalf("SaveRegistration() calls = %d; want 1", registrationStore.saveCalls)
	}
	wantSaved := model.Registration{EventID: "event-101", AttendeeID: "attendee-42"}
	if registrationStore.savedRegistration != wantSaved {
		t.Fatalf("SaveRegistration() registration = %+v; want %+v", registrationStore.savedRegistration, wantSaved)
	}
}
