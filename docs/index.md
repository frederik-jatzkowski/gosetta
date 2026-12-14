# gosetta

Gosetta turns tagged Go specifications into ordinary Go packages. Each compiler
stage lives in its own package and can be generated independently.

The bootstrap runs stage specifications and builds their outputs. Follow the
[CLI quickstart](quickstart.md) to generate the
[MiniCalc scaffold](minicalc.md), or read how
[generation handles existing outputs and failures](generation.md).
