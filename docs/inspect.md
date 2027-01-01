# Inspect a compilation

Gosetta can show the result of every pass, as a web page or as text. This helps
to find the pass that breaks a program.

## Record a compilation

For every pipeline, `gosetta generate` also writes a package `inspect` below it.
Its `Run` returns the same result as the `Run` of the pipeline, and passes the
result of each step to an observer. No spec is needed.

`inspect.Record` from `pkg/inspect` runs a compilation and collects the results:

```go
import (
	"github.com/frederik-jatzkowski/gosetta/pkg/inspect"
	compilerinspect "example.com/compiler/internal/compiler/inspect"
)

recording := inspect.Record(path, func(observe inspect.Observer) {
	compilerinspect.Run(settings, lean.ByteArrayFromBytes(source), observe)
})
```

Generated passes never change their input, so the recording keeps every result
without copying it. Memory use grows with the number of passes.

## Read it

| Method | Output |
| --- | --- |
| `Serve(ctx, address)` | A web page, for example on `localhost:7777`, until `ctx` ends |
| `WriteSteps(w)` | All steps with their outcome, and the errors |
| `WriteStep(w, n)` | The full result of step `n` |
| `WriteDiff(w, n)` | What step `n` changed |
| `WriteTrace(w)` | What every pass changed |

The page also works
while the compiler is running, so it shows a pass that does not end. The arrow
keys go to the previous and next step.

Click on the source, or on a position in a tree, to follow it through the
compiler. A click on the source selects the smallest node around it. The selection
stays when you go to another step, and the nodes with the same span are
highlighted. If there are none, the page highlights the smallest node around it.
On a failed step, the position of the first error is selected.

A node is written on one line, with its values in the order of the fields. If it
is too long, its last fields move to their own rows until the rest fits:

```
Function "sum" Parameters [(Variable "p" (ScalarType 1))] Locals []
  0 Block "entry"
    8 items
      0 Instruction (RegisterWrite "r1" RefType) (MemPtr "p" [])
      ...
    Return
```

A field shows its name only if it is next to a field of the same type, or if it
has changed. Move the mouse over a value to see the name, or use "show names" to
see all of them.

The list of steps shows how many values and subtrees a step added, removed or
changed.

The text methods wait until the compilation has ended. Their output is made for
`grep`, which suits scripts and coding agents. Except in the list of steps, every
line contains the step, an event, the path of a node, its contents, and the
position of the closest node that has one:

```
11 core/addressed added Code[1].Address=1 in Literal @3:3
```

In a trace, `grep '@3:'` follows line 3 of the source through all passes, and
`grep ' error '` finds the errors. The events are `result`, `index`, `input`,
`added`, `removed`, `changed`, `unchanged`, `error` and `panic`. A pass that builds
a new type reports its whole result, and one that failed reports its input.

A panic is recorded at the pass that caused it. A stack overflow still ends the
program, because Go cannot recover from it.

The page contains the source code and has no login. On `localhost`, it rejects
requests for other host names. On any other address, everyone who can reach it can
read the source.

## What it shows

- Trees show exported fields, the current variant of an enum, and the contents of
  the `lean` types. A type with a `String` method is shown with it.
- Attribute passes, validations and transforms are compared with their input. For
  other passes, the input and the result are shown next to each other.
- A changed span alone does not count as a change.
- If the pipeline starts with a `lean.ByteArray`, the page shows it as the source
  and links nodes to it by their `Span`.

## Write your own observer

An `inspect.Observer` receives an event when a step starts, finishes, fails or is
skipped. Steps are nested: The events of a pipeline enclose those of its passes,
and a fixed point has a step for each round. The compiler waits until the observer
returns, so an observer can also pause it.

## Lean

The `inspect` packages are ordinary Go. go-lean ignores them, and proofs are about
the normal pipelines. Nothing in a pipeline imports its `inspect` package, so
programs without an inspector do not contain it.

Each `inspect` package imports its pipeline. A Go function that uses both, for example to
offer `Compile` and `Inspect` side by side, must therefore be in another package than the
pipeline's spec.

A test in the package of a pipeline must use the external test package, such as
`compiler_test`, to import its `inspect` package.
