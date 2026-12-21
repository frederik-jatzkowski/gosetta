# CLI quickstart

Use Go 1.27.1 or later. The module pins go-lean and go-harness as Go tools,
so a standalone checkout can use `go tool go-lean` and
`go tool go-harness`. Use a Go workspace if you need to test local changes
in a sibling tool checkout.

Run the aggregate task from the Gosetta module root.

~~~console
task gosetta:generate
go build ./examples/minicalc/...
go test ./...
go test -tags=gosetta ./...
~~~

See [spec-owned generation](generation.md) for running one generator and composing recursive pipelines.

## Work on the docs

~~~console
python -m pip install -r requirements-docs.txt
python -m mkdocs serve
python -m mkdocs build --strict
~~~

Update the relevant reference or guide and the [MiniCalc walkthrough](minicalc.md)
in the same change that adds a stage.
