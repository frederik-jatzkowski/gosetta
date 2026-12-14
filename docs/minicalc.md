# MiniCalc

MiniCalc starts as a single stage in `examples/minicalc`. Its tagged spec
emits `minicalc_gen.go` with an exported `Bootstrap` constant. The
generated marker can be built with the default tags.

~~~console
go run ./cmd/gosetta gen ./examples/minicalc
go run ./cmd/gosetta build ./examples/minicalc/...
~~~

The walkthrough will grow with tokenization, parsing, resolution, declaration
types, type inference, and bytecode generation.
