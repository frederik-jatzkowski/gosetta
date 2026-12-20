# CLI quickstart

Use Go 1.27.1 or later. The module pins go-lean and go-harness as Go tools,
so a standalone checkout can use `go tool go-lean` and
`go tool go-harness`. Use a Go workspace if you need to test local changes
in a sibling tool checkout.

Run the tools from the Gosetta module root. The lexer tool regenerates
only the tokens. The syntax tool also regenerates the AST and parser.

~~~console
go run -tags=gosetta ./examples/minicalc/tools/tokensgen
go run -tags=gosetta ./examples/minicalc/tools/syntaxgen
go run -tags=gosetta ./examples/minicalc/tools/validationgen
go run -tags=gosetta ./examples/minicalc/tools/irgen
go run -tags=gosetta ./examples/minicalc/tools/graphgen
go run -tags=gosetta ./examples/minicalc/tools/lowergen
go build ./examples/minicalc/...
go test ./...
go test -tags=gosetta ./...
~~~

`validationgen` regenerates the pipeline through initializer validation.
`irgen` generates the structured and stack IR schemas. `graphgen` generates
the binding dependency graph schema. Run them before `lowergen` so the
projection, analysis, transform, and lowering specs can import the generated
types and constructors.

To set up a generator in another project, use the
[composer and CLI handler](generation.md) in your own executable.

## Work on the docs

~~~console
python -m pip install -r requirements-docs.txt
python -m mkdocs serve
python -m mkdocs build --strict
~~~

Update the relevant reference or guide and the [MiniCalc walkthrough](minicalc.md)
in the same change that adds a stage.
