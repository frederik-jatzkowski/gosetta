# Generation and rollback

Compose a generator executable from Go specs. Run it from the Go module root.
The composer joins the output base with each stage name. For example, with
`internal` as the base, `syntax/parser` writes to `internal/syntax/parser`.

~~~go
//go:build gosetta

package main

import (
    "fmt"
    "os"

    "github.com/frederik-jatzkowski/gosetta/pkg/gosetta"
)

func main() {
    composer := gosetta.NewComposerFactory().Composer(".", "internal")
    tokens := gosetta.NewTokenFactory()
    err := composer.Register(gosetta.Stage{
        Name:    "tokens",
        Package: "tokens",
        Builder: tokens.Spec(tokens.Symbol("Plus", "+")),
    })
    if err != nil {
        fmt.Fprintln(os.Stderr, err)
        os.Exit(1)
    }
    os.Exit(composer.RunCLI(os.Args[1:], os.Stdout, os.Stderr))
}
~~~

Declare prerequisite stage names in `DependsOn`. The composer checks the
registered graph for unknown dependencies and cycles before writing. Run the
executable without arguments to generate every registered stage, or pass
`-through <stage>` to generate one stage and its prerequisites. From Go, call
`composer.Generate("")` for all stages or pass a stage name.

Put tagged stage declarations in `stage.go`. Use `pass.go` for pass specs, `ir.go` for IR schemas, and `spec.go` for syntax specs.
The composer supplies each builder with its Go package name, output directory,
import path, and the locations of its direct dependencies.

Keep generated Go in version control. If a downstream spec uses generated
Go types, generate the upstream package before compiling a tool that imports
that spec. Keep an upstream-only executable available for this step.

## Compose passes over an IR

Register each IR schema as a stage. Gosetta generates Go backing files when
the schema declares enums. A lowering stage depends on both its source tree package and
its target IR package, plus any definition tables or indexes it reads.
Definition, attribute, and validation stages can use that IR schema as their
source too.

```go
lower := gosetta.NewLowerPassFactory[Context, CompileError](clight.Spec(), cminor.Spec())
gosetta.Stage{
    Name:      "clight2cminor",
    Package:   "clight2cminor",
    Builder:   lower.Pass(rules...),
    DependsOn: []string{"clight", "cminor"},
}
```

`DependsOn` controls generation order and imports. The compiler driver calls
each generated `Run` and passes its output to the next stage. See
[chained lowering](lowering.md#chain-ir-passes) for list traversal and
pass-local errors.

## Lean pass models

Definition, attribute, validation, lowering, and parser stages generate
spec-level Lean models automatically. The Go driver still calls `Run` in the
stage package, or `Parse` for a parser.

Put modeled types and named rule helpers in `<pass>/model`, with package name
`<pass>model`. Mark each helper used by a rule with `//golean:export`. Specs
refer directly to the helper and to the package that owns each modeled type.

Gosetta writes `pass_gen.go` and `pass_gen.lean` beside `pass.go`. The parser uses `parser_gen.go` and `spec_gen.lean`. IR schemas generate `ir_gen.go`. Run
`go tool go-lean transpile` on the model package to translate its Go types and
helpers. Gosetta registers the spec-level Lean module in its own managed block
in the Lake workspace. Handwritten proof roots are listed explicitly. A modeled caller imports that module with
`//golean:verify:import` and names the runtime call in `//golean:abstract`.
The generated `//golean:assume` makes the caller's proof conditional on the Go
pass satisfying its Lean model. The definition model preserves the input AST
in its observation and leaves the table contents and outcome open. The parser
model specifies the allowed error stages and leaves the successful AST open.

## Ownership and rollback

Each registered stage owns its directory's `*_gen.go` files. A builder returns
the complete set of files to keep. A stage that declares enums also owns
go-lean's `lean.gen.go` backing file. Emitted files can import other compiler
stages and must be free of Gosetta generator imports.

For modeled stages, the same transaction includes the generated Lean model and
the generated Go files in the stage's model directory. Model helpers and
proof files are handwritten inputs.

The writer creates a `.gosetta-lock` directory and prepares all formatted
replacements before moving the old generated files into the lock's backup.
If installation fails, the writer restores the old files. Successful
generation removes any generated file that the builder no longer emits.
Earlier stages keep their installed output when a later stage fails.

If a process stops abruptly, a later run reports the existing lock. After
confirming that generation has stopped, inspect the lock's `backup` directory
and recover the prior files before removing the lock.
