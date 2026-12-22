# gosetta

Gosetta is a prototype tool suite for generating compilers from typed Go
specifications. A project composes its own generators for lexing, parsing,
name binding, analysis, validation, [tree rewrites](transform.md), and
lowering to a target IR.

Follow [MiniCalc](minicalc.md) from source to execution, or walk through
expression type checking and byte arithmetic in the
[stack-machine compiler](stack-machine-compiler.md).
The [SAP-1 compiler walkthrough](sap1-compiler.md) follows an
imperative program through SSA and machine optimization to fit a
16-byte target.
The [quickstart](quickstart.md) covers workspace setup and
regeneration. See the [roadmap](roadmap.md) and [limitations](limitations.md)
for the prototype's current scope.
