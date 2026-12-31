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

See [Generate passes and pipelines](generation.md) for the generation command and composing recursive pipelines.

## Install the Gosetta agent skill

Run these commands from the root of your compiler project.

~~~console
go install github.com/frederik-jatzkowski/gosetta/cmd/gosetta@latest
gosetta skills install
~~~

The CLI must be on your PATH. The command installs the skill and its full
spec API reference under `.agents/skills/gosetta/` in the current directory.
Run it again to update them. It overwrites local changes. From the
Gosetta module root, build the local version with `go install ./cmd/gosetta`.

To [verify passes in Lean](generation.md#work-without-verification-first), run
`gosetta skills install --lean`. It also installs the add-on skill `gosetta-lean`.

## Work on the docs

~~~console
python -m pip install -r requirements-docs.txt
python -m mkdocs serve
python -m mkdocs build --strict
~~~

Update the relevant reference or guide and the [MiniCalc walkthrough](minicalc.md)
in the same change that adds a stage.
