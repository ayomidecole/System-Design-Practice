# Project 001: Event Registration API

## Goal

Build a small, runnable Go API for creating events and registering attendees. The project
is the first complete-system practice: you will author its models, services, tests, Gin
handlers, and application wiring one step at a time.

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

Go organizes encapsulation primarily by package; files within one folder compile together
as that package. We will still keep cohesive concepts in clearly named individual files:

```text
model/event.go                    Event and its construction rules
model/registration.go             Registration data
service/registration_service.go   Registration workflow and store coordination
handler/event_handler.go          Event HTTP translation
handler/registration_handler.go   Registration HTTP translation
main.go                           Dependency construction and server startup
```

`NewEvent` belongs beside `Event` because it creates one valid model and protects that
model's construction invariant. A service will coordinate a use case across models and
dependencies—for example, loading an event, detecting a duplicate registration, checking
capacity, and saving the registration. We will not use catch-all files such as `models.go`
or `services.go`.

## Project behavior

The completed API will:

- create an event with a fixed attendee capacity;
- retrieve an event;
- register an attendee for an event;
- reject invalid events, missing events, duplicate registrations, and full events;
- expose documented JSON and HTTP contracts;
- run locally and have automated service and handler tests.

PostgreSQL, authentication, payments, queues, caching, and distributed coordination are
not part of this project.

## Project steps

1. Define and validate the `Event` model.
2. Define the `Registration` model in its own file.
3. Implement the registration service in its own package and file.
4. Strengthen the service test suite.
5. Expose the behavior through Gin handlers.
6. Register routes and wire the runnable application.
7. Verify the complete system and review its design.

Only the current step is assigned in detail. This file will be updated after each review.

---

## Current step: Define the Event model

### Concept

Create a stable business type and protect its construction rules at the model boundary.

Go has no special constructor syntax. A function named `NewEvent` is a convention that
lets callers request a valid `Event` while receiving an error when construction fails.
It is model construction, not an application service: it neither coordinates a workflow
nor calls another component.

### Why it matters

If every handler or service constructs events differently, invalid state can enter the
system through multiple paths. A single constructor gives the system one contract for a
valid event without coupling that rule to HTTP or storage.

### Your task

Work only in `model/event.go`.

Define these exported errors with `errors.New`:

- `ErrInvalidEventID`
- `ErrInvalidEventName`
- `ErrInvalidCapacity`

Define an exported `Event` struct with:

- `ID string`
- `Name string`
- `Capacity int`

Implement:

```go
func NewEvent(id string, name string, capacity int) (Event, error)
```

Apply this contract:

| Input | Result |
|---|---|
| empty `id` | `Event{}` and `ErrInvalidEventID` |
| empty `name` | `Event{}` and `ErrInvalidEventName` |
| `capacity <= 0` | `Event{}` and `ErrInvalidCapacity` |
| all fields valid | populated `Event` and `nil` |

Assume IDs and names containing non-empty text are otherwise valid. Trimming, length
limits, generated IDs, and timestamps are deferred.

### Scope preflight

- **Demonstrated:** Go structs, exported fields, branches, early error returns, multiple
  return values, error comparison, and zero values.
- **Being retrieved:** translate a validation contract into a constructor and return a
  complete struct only after validation succeeds.
- **New responsibility:** the model package owns stable business data and construction
  invariants while remaining independent of HTTP and storage.
- **Tests:** supplied because this is the first boundary in the new workspace. You will
  take increasing test ownership in later steps.
- **Deferred:** registration rules, stores, interfaces, Gin, JSON, concurrency,
  persistence, configuration, and server startup.

Decision: **pass**. The package-ownership lesson is the only new dimension; the Go
operations are established.

### Start here

The first three edits are:

1. Import `errors` and declare the three error values.
2. Declare the `Event` struct.
3. Add `NewEvent`, validate one condition at a time, then construct the successful value.

Run the supplied tests from the workspace root
(`/Users/Ruffio/Desktop/System Design`) before and after implementing the model:

```sh
go -C 001-event-registration-api test ./model -v
```

The initial compile failure is expected because the test describes code you have not
written yet.

### Documentation

- [A Tour of Go: structs](https://go.dev/tour/moretypes/2)
- [A Tour of Go: multiple results](https://go.dev/tour/basics/6)
- [`errors.New`](https://pkg.go.dev/errors#New)
- [Go: organizing a module](https://go.dev/doc/modules/layout)

### Completion checks

Run from the workspace root (`/Users/Ruffio/Desktop/System Design`):

```sh
gofmt -w 001-event-registration-api/model/event.go
go -C 001-event-registration-api test ./model -v
go -C 001-event-registration-api test ./...
go -C 001-event-registration-api vet ./...
```

The step is complete when:

- all invalid inputs return the documented named error and `Event{}`;
- a valid input returns every field and a `nil` error;
- the model has no Gin, JSON, HTTP, or storage dependency;
- all completion commands pass.

When finished, ask for a code review and disclose any hints or solution help used. During
review, be ready to explain why HTTP request tags do not belong on this model yet.
