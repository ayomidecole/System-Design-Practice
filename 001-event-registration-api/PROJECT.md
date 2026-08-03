# Project 001: Event Registration API

## Goal

Build a small, runnable Go API for creating events and registering attendees. This is
the first complete-system practice project: models, services, tests, Gin handlers, and
application wiring will be added in deliberately small steps.

Detailed instructions for the active step remain in this file. Documentation links and
supplemental teaching explanations are provided in the Codex chat for easier access.

## System mental model

```text
HTTP request
    ↓
handler       translates HTTP and JSON
    ↓
service       coordinates the use case and applies registration rules
    ↓
store         owns saved events and registrations
    ↓
model         defines stable business data and invariants
```

Dependencies point toward business concepts. The model package must not know about Gin,
JSON requests, HTTP status codes, or storage details.

## Code organization

Go organizes encapsulation primarily by package; files within one folder compile
together. Cohesive responsibilities still get clearly named files:

```text
model/event.go                    Event and its construction rules
model/registration.go             Registration and its construction rules
service/registration_service.go   Registration workflow and store coordination
handler/event_handler.go          Event HTTP translation
handler/registration_handler.go   Registration HTTP translation
main.go                           Dependency construction and server startup
```

Model constructors protect model invariants. Services coordinate workflows across
models and dependencies. Handlers translate transport-specific inputs and outputs.

## Project behavior

The completed API will:

- create and retrieve an event with a fixed attendee capacity;
- register an attendee for an event;
- reject invalid events, missing events, duplicate registrations, and full events;
- expose documented JSON and HTTP contracts;
- run locally with automated service and handler tests.

PostgreSQL, authentication, payments, queues, caching, and distributed coordination are
outside this project's scope.

## Model contracts

`NewEvent` rejects an empty ID, empty name, or non-positive capacity. `NewRegistration`
rejects an empty event ID or attendee ID. Construction failures return the model's zero
value and a named error.

A registration stores `EventID` rather than embedding an `Event`. The event owns its
name and capacity; the registration owns the relationship between stable identities.

## Progress

- [x] Step 1: Define and validate the `Event` model.
- [x] Step 2: Define and validate the `Registration` model.
- [x] Step 3: Introduce the registration service and save boundary.
- [x] Step 4: Require an existing event before registration.
- [ ] Step 5: Add duplicate and capacity rules in bounded increments.
- [ ] Step 6: Strengthen the service test suite.
- [ ] Step 7: Expose behavior through Gin handlers.
- [ ] Step 8: Register routes and wire the runnable application.
- [ ] Step 9: Verify the complete system and review its design.

## Completed step 3: Registration service and save boundary

`RegistrationService` now receives a narrow `RegistrationStore`, constructs registrations
through the model, avoids storage after invalid input, saves valid data exactly once, and
returns the zero value when saving fails. The supplied focused/full/race/vet/format checks
passed. Interface wiring and workflow implementation required solution-level guidance,
so both are reinforced immediately rather than treated as mastered.

## Completed step 4: Require an existing event

### Mental model

```text
event ID + attendee ID
          ↓
model.NewRegistration
          ↓ valid input
EventStore.FindEvent
          ↓ event exists
RegistrationStore.SaveRegistration
```

The model still owns input validity. The service now coordinates two dependency roles: an
event reader and a registration writer. A registration must not be persisted for an event
that does not exist.

### Why it matters

References between records need integrity. Without the existence check, the system could
store registrations pointing to events that were never created. Separate narrow reader
and writer contracts keep the service independent of their eventual implementations.

### Scope preflight

- **Retrieved:** model construction, named errors, early returns, and multiple results.
- **Being retrieved:** interface satisfaction, constructor injection, dependency calls,
  and failure-first service sequencing after A4 guidance in Step 3.
- **Introduced with scaffolding:** event lookup through a supplied fake and tests.
- **New major dimension:** one missing-event branch.
- **Test ownership:** **supplied** to isolate implementation retrieval from test design.
- **Deferred:** duplicate detection, capacity, lookup infrastructure failures, context,
  concurrency, persistence, Gin, HTTP, and learner-authored service cases.

Decision: **pass**. It repeats the weak boundary pattern while adding only one rule.

### Your task

Work only in `service/registration_service.go`.

1. Define `ErrEventNotFound` with the lowercase message `"event not found"`.
2. Add this second consumer-owned interface:

```go
type EventStore interface {
	FindEvent(eventID string) (model.Event, bool)
}
```

3. Make `RegistrationService` store both an `EventStore` and a `RegistrationStore`.
4. Change its constructor to receive both dependencies in that order.
5. After successful model construction but before saving, call `FindEvent(eventID)`.

| Situation | Returned value | Store interaction |
|---|---|---|
| model construction fails | zero value and model error | neither lookup nor save |
| event is missing | zero value and `ErrEventNotFound` | one lookup; no save |
| event exists | preserve Step 3 behavior | one lookup before one save attempt |

Do not change the supplied tests. Do not combine the interfaces or implement a concrete
store. Ignore the returned event value for now; Step 5 will use its capacity.

### Start here

The first three edits are:

1. Import `errors`, add `ErrEventNotFound`, and define `EventStore`.
2. Add the event-store field and constructor parameter by recalling Step 3's wiring.
3. Insert the `FindEvent` call and missing-event early return before saving.

The likely stuck point is constructor wiring: the event store and registration store are
different roles even if one future concrete type implements both.

Run the supplied tests before implementation. Constructor-argument compile failures are
expected until both dependencies are wired:

```sh
go -C 001-event-registration-api test ./service -v
```

### Completion checks

Run from `/Users/Ruffio/Desktop/System Design`:

```sh
gofmt -w 001-event-registration-api/service/registration_service.go
go -C 001-event-registration-api test ./service -v
go -C 001-event-registration-api test ./...
go -C 001-event-registration-api test -race ./...
go -C 001-event-registration-api vet ./...
```

The step is complete when invalid input causes no dependency calls, a missing event causes
one lookup and no save, existing events preserve the success/save-failure behavior, and
all checks pass. Request review and disclose any assistance used.

Checkpoint: why are `EventStore` and `RegistrationStore` two roles even if one future
in-memory store implements both?

## Standard checks

Run commands from `/Users/Ruffio/Desktop/System Design`:

```sh
gofmt -w 001-event-registration-api/model/*.go
go -C 001-event-registration-api test ./...
go -C 001-event-registration-api test -race ./...
go -C 001-event-registration-api vet ./...
```

## Working agreement

You write the important implementation, tests, and design decisions. Codex scopes each
exercise in this file, provides current documentation links and supplemental teaching in
chat, reviews the result, and adjusts the next step based on demonstrated evidence.
Passing once proves immediate correctness; later retrieval and transfer establish
mastery.
