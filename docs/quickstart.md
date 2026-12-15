# CLI quickstart

Use Go 1.27.1 or later. These stages use the local go-lean checkout for
the typed result and enum generator. With the two projects side by side,
run this from their parent directory to add them to the Go workspace.
If you have no workspace, first run `go work init` in that directory.

~~~console
go work use ./go-lean ./gosetta
~~~

Run the tools from the Gosetta module root. The lexer tool regenerates
only the tokens. The syntax tool also regenerates the AST and parser.

~~~console
go run -tags=gosetta ./examples/minicalc/tools/tokensgen
go run -tags=gosetta ./examples/minicalc/tools/syntaxgen
go run -tags=gosetta ./examples/minicalc/tools/validationgen
go build ./examples/minicalc/...
go test ./...
go test -tags=gosetta ./...
~~~

`validationgen` regenerates the pipeline through initializer validation.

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
