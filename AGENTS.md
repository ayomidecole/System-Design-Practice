# System Design Learning Workspace Instructions

For any work that creates, changes, reviews, or advances a project step:

1. Use the `build-by-learning` skill and read `.build-by-learning-state.md` first.
2. Keep the learner as author of important implementation, test, and design work unless
   they explicitly ask Codex to implement a defined part.
3. Before assignment, report a scope preflight that classifies every required capability
   as introduced, guided, retrieved, transferred, or integrated and labels test ownership
   as supplied, starter plus learner cases, fully learner-authored, or test-first.
4. Reject or rescope a step with more than one unfamiliar major dimension. A step that
   introduces one new dimension may depend on retrieved capabilities or on guided
   capabilities whose mechanics are explicitly scaffolded.
5. Count input states, branches, data transformations, side-effect and architectural
   boundaries, concurrency, failure modes, ambiguity, test responsibility, and reduced
   scaffolding as difficulty dimensions. A single topic label does not make a step small.
6. Before assignment, simulate the learner's first three edits and likely stuck point.
   Apply the five-minute start gate: the first edit must be identifiable from demonstrated
   knowledge or supplied guidance.
7. Apply a learning-value gate. Completion must require a meaningful translation, design
   choice, prediction, test decision, or diagnosis; near-copying is a walkthrough rather
   than capability evidence.
8. For a first framework, protocol, or system boundary, explain the mental model and
   relevant operations in `PROJECT.md`, link current primary documentation, provide
   minimal annotated scaffolding, and supply unfamiliar boundary or test infrastructure.
9. Do not combine a new implementation boundary with unfamiliar test-harness authorship.
10. Treat confusion before a meaningful attempt as task-design evidence. Pause and audit
    scope and prerequisites before escalating hints.
11. Record assistance as A0 independent, A1 prompt, A2 concept, A3 structure, or A4
    solution. A passing result is immediate correctness evidence; A3/A4 help requires a
    nearer independent retrieval before the capability advances.
12. Optimize for mastery before novelty. Rotate implementation, testing, debugging,
    review, design, and integration. From-scratch construction remains core practice;
    scope debugging by interacting defects, not defect count.
13. Before Gin, persistence, concurrency, or distributed coordination, verify that their
    relevant foundations are independently available. Separate weak prerequisites rather
    than bundling them into a larger project step.
14. Vary test ownership deliberately as evidence grows. Treat test design and test-harness
    mechanics as separate capabilities and increased test ownership as a difficulty
    dimension.
15. Conclude each step with executed checks, observed evidence, assistance level, targeted
    feedback, calibration, consequences for the next task, and one concrete system-design
    lesson about boundaries, contracts, components, data flow, reliability, or ownership.
    Update curriculum state only after the acceptance criteria have been verified.

These gates are mandatory. Passing tests, concise instructions, or a single named concept
do not override them.
