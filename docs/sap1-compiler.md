# From an imperative language to SAP-1 assembly

The SAP-1 example compiles a small imperative language with local variables,
assignment, conditionals, and loops. Its target has **16 bytes of shared code
and data RAM**. The reference program starts at 46 bytes with straightforward
lowering and reaches 14 bytes with optimization. The same source passes
through the same generated frontend at every optimization level.

## 1. Compile the reference program

From the repository root, generate the compiler and run it with each level.

```console
task gosetta:generate
go run ./examples/sap1_compiler/cmd/sap1-compiler -O0 ./examples/sap1_compiler/testdata/reference.sap
go run ./examples/sap1_compiler/cmd/sap1-compiler -O1 ./examples/sap1_compiler/testdata/reference.sap
go run ./examples/sap1_compiler/cmd/sap1-compiler -O2 ./examples/sap1_compiler/testdata/reference.sap
```

The listing goes to stdout. An explicit `-O` flag reports size and whether
the total is at most 16 bytes on stderr. Omitting the flag gives the
`-O0` listing alone on a successful run. Oversized programs still get a
listing, which lets you compare the effect of each pass.

| Level | Instruction bytes | Data bytes | Total bytes | Within budget |
|---|---:|---:|---:|---|
| `-O0` | 37 | 9 | 46 | No |
| `-O1` | 29 | 8 | 37 | No |
| `-O2` | 11 | 3 | 14 | Yes |

The reference source exercises state, wraparound, and a branch inside a loop.

```go
func main() {
  let x = 0;
  let step = 1;

  while (true) {
    print(x);
    x = x + step;
    if (x == 0) {
      step = 0 - step;
    }
  }
}
```

The program prints 0 through 255, wraps to 0, and then prints 255, 254, and
so on. The increment reverses each time `x` returns to zero. On an 8-bit
machine, `0 - 1` wraps to 255, so adding it decrements `x`.

## 2. Define source behavior before choosing instructions

The language has one parameterless `main` and two types. `U8` holds
values from 0 to 255 with wrapping addition and subtraction. `Bool`
holds `true` or `false`. Comparisons take two `U8` operands and yield
`Bool`. Conditions, `&&`, and `!` require `Bool`, while `print`
requires `U8`. A `return;` halts the program, as does falling through
the end of `main`. See the [complete language and target specification](https://github.com/frederik-jatzkowski/gosetta/blob/main/examples/sap1_compiler/spec.md).

**Lexing and parsing.** The token spec gives keywords and operators exact
spellings and uses pattern rules for identifiers and decimal literals.
Longest match lets an identifier such as `printer` win over the keyword
`print`, while declaration order resolves the equal-length match for
`print` itself. The comment rule uses a negated byte class:

```go
f.Skip("LineComment", `//[^\r\n]*`)
```

That class came out of this example. It lets the generated lexer skip
UTF-8 comment bytes and leave line endings to the whitespace rule, with
diagnostic offsets measured in the original source. Oversized decimal
tokens reach type checking through a separate token variant, so even a
literal too large for Go's integer parser gets a `U8` range diagnostic.
The LALR grammar encodes precedence in separate expression tiers and gives
`print` a dedicated `PrintStmt` variant. See the [lexer guide](lexer.md) and
[parser guide](parser.md).

**Name resolution.** A `let` becomes visible after its initializer. Each
block allows shadowing of outer bindings and rejects duplicate declarations
within the block. The core rule is expressed in the definition spec:

```go
f.Declare(syntax.LetStmt.UseName, f.VisibleAfter[syntax.LetStmt]())
```

Anchoring visibility to the declaration's exit is important in a
right-recursive statement list. The enclosing list node exits after its
tail, when subsequent statements have already been visited. A separate
attribute pass attaches a stable `DefKey` to each declaration, read, and
assignment target. In an inner `let x = x + 1;`, the initializer therefore
reads the outer `x`, while the declaration gets a new identity. The backend
uses those identities to select storage. See the [definition rules](definitions.md)
and [attribute passes](attributes.md).

**Types and structured IR.** A generated attribute pass records the
result type fixed by each literal or operator, or the binding identity on
which a reference's type depends. Parentheses and grammar wrappers carry
that information upward. Generated typed lowering walks statements in
order. It checks each initializer and extends the binding-type environment
only for the tail. Independent Go helpers encode the rules for operators,
assignments, conditions, and printing. The checked IR keeps expressions
and control flow structured, with lists of statements for blocks and loop
bodies. See the [lowering guide](lowering.md).

## 3. Generate the frontend and specialize the backend

The compiler spec composes the existing stage specs:

```go
return gosetta.Pipelines().PipelineFactory(build.Types()).Pipeline(
    parser.Spec(),
    bindings.Spec(),
    resolved.Spec(),
    hints.Spec(),
    typed.Spec(),
)
```

This keeps language rules in typed Go specs and small helpers. Gosetta
generates the lexer, parser, definition collector, attribute traversals,
IR types, lowering driver, and the glue that passes results between them.
The handwritten backend takes a checked `typedir.Program` and makes the
decisions specific to SAP-1, including where values live in RAM and which
branch can fall through. All three optimization levels share that interface.

The list representation was a useful test of the modeling boundary.
Initially, recursive statement sequences used explicit empty and cons
variants because the go-lean type checker rejected recursion through
`lean.List[Stmt]`. With recursive list support, the final IR can use
ordinary lists. The lowering pass carries a completed list in a small
`Block` record while building it. Each step prepends in constant time,
avoiding repeated reversal and copying of the tail by the generated Go
driver's list accumulator. This uses the existing Gosetta spec surface.

Gosetta also emits a Lean lowering driver directly from the same spec.
The generated Go and Lean drivers can use different traversal
implementations while expressing the same stage and helper calls. This
lets the typed lowering and recursive IR build in Lean while the
SAP-1-specific backend uses ordinary Go collections and control flow.

## 4. Lower to the accumulator machine

Each instruction occupies one byte. Its high nibble is the opcode and its
low nibble holds an address or immediate where the instruction takes one.
`LAI` can load 0 through 15 directly. Larger literals live in RAM and reach
A through `LAM`. `ADD` and `SUB` take their right operand from RAM.
`OUT` copies A to the display. The machine has no stack or indirect
addressing, so the baseline assigns variables and temporaries symbolic RAM
slots.

The backend uses basic blocks with explicit successors. An equality test
subtracts the operands and uses `JZ` while the flags are current. A negated
condition can swap the true and false destinations, and `&&` branches to
its right operand only when the left operand is true. When a Boolean must
be stored, the two paths materialize 0 or 1. Unsigned `<` uses `JC` with
the provisional convention that subtraction carry set means **no borrow**.
That polarity is isolated in one lowering rule.

Separating blocks and data slots from assembly text lets the same backend
select instructions, analyze data lifetimes, and reorder blocks before
rendering. The size report and the renderer use the same terminator
expansion, so an omitted fallthrough jump also disappears from the byte
count.

## 5. Optimize the shared byte budget

**`-O0` gives a traceable baseline.** It preserves expression intermediates
in dedicated slots, expands a two-way branch into a conditional jump and
an explicit jump, and initializes variables with instructions.

**`-O1` removes work visible locally.** It folds checked expressions with
wrapping byte arithmetic, simplifies Boolean tests, and pools identical
constants. The constant `true` at the loop header becomes an unconditional
edge. Layout follows jump-only blocks, discards unreachable blocks, and
omits jumps to the next emitted block when fallthrough has the same effect.
The reference loop has no reachable end, so the implicit halt can
disappear. Data compaction drops slots with no remaining instruction uses.

**`-O2` selects operands and storage together.** A variable already in a
RAM slot can be the right operand of an arithmetic instruction. Just
before `x = x + step`, the reference program has printed `x`, so A still
holds it. The update needs only `ADD D1` and `STA D0`. The initial
declarations of `x` and `step` are leading constant initializers. Their
values can be placed directly in the data section, removing their startup
instructions. Declarations inside loops still execute when reached.

The storage pass propagates liveness backward over the block graph until
it stabilizes, including loop backedges. It removes stores whose values
will never be read and greedily assigns compatible mutable slots the same
byte. Read-only constants keep their own slots. The backend tries four
combinations of small-literal selection and block ordering, comparing
them with the `-O1` result. It selects the smallest combined instruction
and data size and breaks ties in favor of fewer instructions.

The resulting reference listing is:

```asm
.text
L2:
  LAM D0
  OUT
  ADD D1
  STA D0
  SUB D2
  JZ L4
  JMP L2
L4:
  LAI 0x0
  SUB D1
  STA D1
  JMP L2
.data
D0: .byte 0x00
D1: .byte 0x01
D2: .byte 0x00
```

`D0` and `D1` are `x` and `step`. `D2` is the RAM zero used as the
right operand of the equality test. `LAI 0x0` supplies the left operand
when negating `step`. Those two uses of zero have different instruction
constraints. Counting only the instructions would miss the third data
byte that the comparison requires.

## 6. Check behavior and interpret the size report

The compiler's tests read the emitted listing into a small interpreter.
They compare outputs at all three optimization levels, including the
reference loop's prefix across wraparound and the first reversal. Other
cases cover nested loops, short-circuit conditions, and the size boundary.
One fixture lands exactly at 16 bytes after `-O1`, while another stays
oversized at 17 bytes. The interpreter checks the symbolic program
independently of the compiler's size calculation.

```console
task test
lake build
```

The CLI's fit report checks the total byte budget. The output is symbolic
assembly. Producing a loadable image also requires assigning addresses and
checking operand widths and code/data placement. The Lean build checks
the generated models, and the interpreter tests exercise the backend's
behavior across optimization levels.
