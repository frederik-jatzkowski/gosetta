# Generation and rollback

Put a top-level `Spec` function in a Go file enabled by the `gosetta`
build tag. The file can start with this build constraint and use the public
gosetta package to declare its output.

~~~go
//go:build gosetta

package example

import "github.com/frederik-jatzkowski/gosetta/pkg/gosetta"

func Spec() ([]gosetta.SourceFile, error) {
	return []gosetta.SourceFile{{
		Filename: "example_gen.go",
		Source:   "package example\n\nconst Example = true\n",
	}}, nil
}
~~~

## Commands

| Command | Behavior |
| --- | --- |
| `gosetta gen <pkg>` | Generate one importable Go package with a tagged `Spec`. |
| `gosetta build <pattern>` | Generate stages in the tagged, same-module import graph in dependency order, then run ordinary `go build` on the pattern. |

`Spec` returns the complete set of owned files in its package directory.
Use local filenames ending in `_gen.go` and put generated Go in the
same package as `Spec`. Emitted files can import other compiler stages and
must have zero imports from the gosetta generator. A `Spec` can print diagnostics normally because its
result is transferred separately.

## Ownership and rollback

Generation temporarily moves the stage's existing `_gen.go` files into a
`.gosetta-lock` directory. All proposed files are validated and formatted
before installation. If the operation fails, gosetta restores the prior files.
A successful run removes old generated files that `Spec` no longer returns.

The stage package must compile with the generation tag while its own outputs
are hidden. Put handwritten files that consume those outputs behind
`//go:build !gosetta`, or keep the consumers in another package. A stage can
import outputs from upstream stages.

Stage updates are isolated by package. If a later stage fails, earlier
successful stages have already installed their outputs. A failed final
`go build` also happens after the stage updates have completed.

If a process is terminated abruptly, a later run reports the existing lock.
After confirming that no generator is running, inspect
`.gosetta-lock/backup` before removing the lock. Restore any prior files
from that backup that are needed to recover an interrupted update.
