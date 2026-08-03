package service

import (
	"errors"

	"example.com/event-registration-api/model"
)

var ErrEventNotFound = errors.New("event not found")

type RegistrationStore interface {
	SaveRegistration(registration model.Registration) error
}

type EventStore interface {
	FindEvent(eventID string) (model.Event, bool)
}

type RegistrationService struct {
	eventStore        EventStore
	registrationStore RegistrationStore
}

func NewRegistrationService(eventStore EventStore, registrationStore RegistrationStore) *RegistrationService {
	return &RegistrationService{
		eventStore:        eventStore,
		registrationStore: registrationStore,
	}
}

func (s *RegistrationService) Register(
	eventID string,
	attendeeID string,
) (model.Registration, error) {
	registration, err := model.NewRegistration(eventID, attendeeID)
	if err != nil {
		return model.Registration{}, err
	}

	_, found := s.eventStore.FindEvent(eventID)
	if !found {
		return model.Registration{}, ErrEventNotFound
	}

	saveErr := s.registrationStore.SaveRegistration(registration)
	if saveErr != nil {
		return model.Registration{}, saveErr
	}

	return registration, nil
}
