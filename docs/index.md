# gosetta

Gosetta is a prototype tool suite for generating compilers from typed Go
specifications. A project composes its own generators for lexing, parsing,
name binding, analysis, validation, [tree rewrites](transform.md), and
lowering to a target IR.

Follow [MiniCalc](minicalc.md) from source to execution, or walk through
expression type checking and byte arithmetic in the
[stack-machine compiler](stack-machine-compiler.md).
The [SAP-1 compiler](sap1-compiler.md) walks through an imperative language
and the optimizations that fit its reference program into 16 bytes.
The [quickstart](quickstart.md) covers workspace setup and
regeneration. See the [roadmap](roadmap.md) and [limitations](limitations.md)
for the prototype's current scope.
