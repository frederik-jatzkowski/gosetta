# CLI quickstart

Use Go 1.27.1 or later. Run these commands from the gosetta module root.

~~~console
go run ./cmd/gosetta gen ./examples/minicalc
go run ./cmd/gosetta build ./examples/minicalc/...
go test ./...
go test -tags=gosetta ./...
~~~

If a parent Go workspace omits this module, set `GOWORK=off` for these
commands. For an installed CLI, use `gosetta gen` and `gosetta build`
with the same package arguments.

## Work on the docs

~~~console
python -m pip install -r requirements-docs.txt
python -m mkdocs serve
python -m mkdocs build --strict
~~~

Update the relevant reference or guide and the [MiniCalc walkthrough](minicalc.md)
in the same change that adds a stage.
