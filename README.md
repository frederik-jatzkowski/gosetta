# gosetta

**Gosetta is a prototype tool suite for building end-to-end compilers from
typed Go specifications.** Describe tokens, grammar, name binding, analysis,
validation, and lowering. A generator executable in your own project
composes those specs into ordinary Go packages.

MiniCalc demonstrates the whole path from source text to a generated stack
IR and a running program. Gosetta generates the compiler stages and target
IR. The example supplies the driver, VM, and language-specific helpers.
Selected generated models and laws can be checked in Lean with go-lean.

With [Go 1.27.1 or later](docs/quickstart.md), try the reference program:

```console
task gosetta:generate
go run ./examples/minicalc/cmd/minicalc ./examples/minicalc/testdata/reference.mc
60
```

Follow the [compiler walkthrough](docs/minicalc.md) for the actual specs.
The [stack-machine compiler walkthrough](docs/stack-machine-compiler.md)
shows how to resolve `U8` and `Bool` types and lower to a typed stack IR.
See the [roadmap](docs/roadmap.md) and [current limitations](docs/limitations.md)
before choosing Gosetta for a larger language.
