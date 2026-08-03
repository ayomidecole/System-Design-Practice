# Project 001: Event Registration API

## Goal

Build a runnable Go API for creating events and registering attendees. Models, services,
tests, Gin handlers, and application wiring are added through deliberately small steps.

Detailed instructions for the active step remain here. Documentation links and
supplemental explanations are provided in Codex chat.

## System mental model

```text
HTTP request
    ↓
handler       translates HTTP and JSON
    ↓
service       coordinates use cases and business rules
    ↓
store         owns saved events and registrations
    ↓
model         defines stable business data and construction invariants
```

Dependencies point toward business concepts. Models do not know about Gin, JSON, HTTP,
or storage. Services depend on narrow consumer-owned store contracts.

## Code organization

```text
model/event.go                    Event and construction rules
model/registration.go             Registration and construction rules
service/registration_service.go   Registration workflow and store contracts
handler/event_handler.go          Event HTTP translation
handler/registration_handler.go   Registration HTTP translation
main.go                           Dependency construction and server startup
```

## Project behavior

The completed API will create and retrieve events, register attendees, reject invalid or
missing events, prevent duplicate and over-capacity registration, expose documented JSON
and HTTP contracts, and run locally with automated tests.

PostgreSQL, authentication, payments, queues, caching, and distributed coordination are
outside this project's scope.

## Completed contracts

- `NewEvent` rejects an empty ID/name or non-positive capacity.
- `NewRegistration` rejects an empty event ID or attendee ID.
- Construction failures return the model zero value and a named error.
- `RegistrationService` validates before dependency calls, requires an existing event,
  saves valid registrations once, and returns a zero value after failure.
- `EventStore` and `RegistrationStore` are separate consumer-owned roles even if a future
  concrete in-memory store implements both.

## Progress

- [x] Step 1: Define and validate the `Event` model.
- [x] Step 2: Define and validate the `Registration` model.
- [x] Step 3: Introduce the registration service and save boundary.
- [x] Step 4: Require an existing event before registration.
- [ ] Step 5: Reject duplicate registrations.
- [ ] Step 6: Reject registrations when an event is full.
- [ ] Step 7: Strengthen learner-owned service testing.
- [ ] Step 8: Expose behavior through Gin handlers.
- [ ] Step 9: Wire and verify the runnable application.

## Completed service steps

Steps 3–4 established model construction before side effects, a registration writer, an
event reader, error-first control flow, and observable no-save behavior. All focused/full/
race/vet/format checks passed. Interface wiring improved from A4 to guided evidence;
service workflow branches still require a nearer retrieval after A4 help.

## Current step 5: Reject duplicate registrations

### Mental model

```text
model.NewRegistration
        ↓ valid
EventStore.FindEvent
        ↓ exists
RegistrationStore.RegistrationExists
        ↓ false
RegistrationStore.SaveRegistration
```

The service owns the ordering. The registration store owns knowledge of relationships
that have already been persisted.

### Why it matters

Without duplicate protection, one attendee could consume multiple capacity slots for the
same event. The `(eventID, attendeeID)` pair is the business identity of a registration.

### Scope preflight

- **Stable:** model construction and the existing lookup/save path.
- **Guided and being retrieved:** calling and extending an injected interface.
- **Introduced:** one duplicate-registration branch.
- **Test ownership:** **supplied** to isolate service-flow retrieval.
- **Unchanged:** constructor, service fields, and dependency count.
- **Deferred:** capacity, concurrent check/save races, persistence, Gin, and learner-owned
  service cases.

Decision: **pass**. One branch is added while all plumbing remains stable.

### Your task

Work only in `service/registration_service.go`. Do not change the supplied tests.

Define:

```go
var ErrAlreadyRegistered = errors.New("attendee already registered")
```

Add this method to the existing `RegistrationStore` interface:

```go
RegistrationExists(eventID string, attendeeID string) bool
```

After the event-existence check and before saving:

1. Ask `s.registrationStore` whether the `(eventID, attendeeID)` relationship exists.
2. If it exists, return `model.Registration{}` and `ErrAlreadyRegistered`.
3. Otherwise continue into the existing save logic.

Required call order:

| Situation | Find event | Check duplicate | Save |
|---|---:|---:|---:|
| invalid model input | 0 | 0 | 0 |
| missing event | 1 | 0 | 0 |
| duplicate registration | 1 | 1 | 0 |
| new registration | 1 | 1 | 1 attempt |

Do not change the constructor or service fields. Do not add capacity logic or implement a
concrete store.

### Gate 1: Compile the contract

1. Add `ErrAlreadyRegistered`.
2. Add `RegistrationExists` to `RegistrationStore`.
3. Format and run the focused tests.

```sh
gofmt -w 001-event-registration-api/service/registration_service.go
go -C 001-event-registration-api test ./service -v
```

The package should compile. Behavioral failures are expected because `Register` has not
called the new method yet.

### Gate 2: Implement the behavior

Insert the duplicate query and early return between the successful event lookup and
`SaveRegistration`. Rerun the focused tests.

The likely stuck point is dependency ownership: use `s.registrationStore`; the event
store does not own attendee-registration relationships.

### Completion checks

Run from `/Users/Ruffio/Desktop/System Design`:

```sh
gofmt -w 001-event-registration-api/service/registration_service.go
go -C 001-event-registration-api test ./service -v
go -C 001-event-registration-api test ./...
go -C 001-event-registration-api test -race ./...
go -C 001-event-registration-api vet ./...
```

The step is complete when all call counts match the table, duplicates return the named
error and zero value, existing behavior remains intact, and all commands pass. Request
review and disclose any assistance used.

Checkpoint: why does duplicate detection belong to `RegistrationStore` rather than the
model or `EventStore`?

## Standard checks

Run from `/Users/Ruffio/Desktop/System Design`:

```sh
gofmt -w 001-event-registration-api/model/*.go 001-event-registration-api/service/*.go
go -C 001-event-registration-api test ./...
go -C 001-event-registration-api test -race ./...
go -C 001-event-registration-api vet ./...
```

## Working agreement

You write important implementation, tests, and design decisions. Codex supplies scoped
tasks, documentation, unfamiliar infrastructure, review, and calibrated guidance.
Passing once proves immediate correctness; later retrieval and transfer establish mastery.
