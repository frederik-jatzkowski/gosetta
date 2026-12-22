# SAP-1 compiler example specification

## Compiler milestones

Run the prototype from the module root.

```console
task gosetta:generate
go run ./examples/sap1_compiler/cmd/sap1-compiler ./examples/sap1_compiler/testdata/reference.sap
```

The prototype emits symbolic SAP-1 assembly with code labels and a
data section for every valid source program, including programs that exceed
16 bytes. Memory operands and jump targets can refer to symbols before
physical addresses are assigned.

A later hardware fit check validates that an assembled program can be loaded
into the target's shared RAM. Subsequent optimizations reduce instruction
count so more complex programs can fit. The unoptimized SSA pipeline provides
the baseline for measuring those reductions. The example below emits 95
instructions and 30 data bytes.

## Compiler pipeline

- `internal/frontend` generates lexing and parsing. `internal/semantics`
  resolves bindings and lowers to a checked, typed tree.
- `internal/middle` assigns structural positions using a subtree-width
  attribute and lowers the whole program into the generated SSA schema.
  Blocks and registers derive their identities from source positions and
  roles. Block parameters convey binding values across joins and loop
  backedges. A generated CFG projection and dominance analysis supply facts
  for validating SSA definitions and edge arguments.
- `internal/backend` lowers SSA blocks into a generated SAP-1 IR with typed
  labels and slots. Each SSA definition gets a slot. Edge arguments pass
  through scratch slots before the destination slots are written, preserving
  parallel-copy semantics. The assembly package renders the finished
  symbolic program.

The SSA and machine lowering helpers use immutable inputs and results.
Gosetta generates Go and Lean drivers for both stages. The reference
program's behavior is checked by interpreting the emitted assembly.

## Source language

### Types and tokens

- `U8` is an unsigned 8-bit integer in the range 0–255. Addition and
  subtraction wrap modulo 256.
- `Bool` is `true` or `false`. Comparisons produce Boolean values.
- Keywords are `func`, `main`, `let`, `if`, `else`, `while`, `return`,
  `print`, `true`, and `false`.
- Identifiers match `[a-zA-Z_][a-zA-Z_0-9]*`. Decimal integer literals match
  `[0-9]+` and are range-checked during type inference.
- Operators and punctuation are `=`, `+`, `-`, `==`, `!=`, `<`, `&&`,
  `!`, `(`, `)`, `{`, `}`, and `;`.
- Skip `//` comments to end of line and whitespace matching `[ \t\r\n]+`.

### Grammar

```text
Program   ::= "func" "main" "(" ")" Block

Block     ::= "{" Stmts "}"
Stmts     ::= /* empty */
            | Stmt Stmts

Stmt      ::= "let" Ident "=" Expr ";"
            | Ident "=" Expr ";"
            | "print" "(" Expr ")" ";"
            | "if" "(" Expr ")" Block
            | "if" "(" Expr ")" Block "else" Block
            | "while" "(" Expr ")" Block
            | "return" ";"

Expr      ::= AndExpr
AndExpr   ::= CmpExpr
            | AndExpr "&&" CmpExpr
CmpExpr   ::= AddExpr
            | AddExpr "==" AddExpr
            | AddExpr "!=" AddExpr
            | AddExpr "<" AddExpr
AddExpr   ::= UnaryExpr
            | AddExpr "+" UnaryExpr
            | AddExpr "-" UnaryExpr
UnaryExpr ::= "!" UnaryExpr
            | Primary
Primary   ::= IntLit
            | "true"
            | "false"
            | Ident
            | "(" Expr ")"
```

### Typing and static semantics

| Construct | Required types | Result or effect |
|---|---|---|
| Integer literal | Value in 0–255 | `U8` |
| `true`, `false` | | `Bool` |
| `e1 + e2`, `e1 - e2` | Both operands `U8` | `U8` |
| `e1 == e2`, `e1 != e2`, `e1 < e2` | Both operands `U8` | `Bool` |
| `e1 && e2` | Both operands `Bool` | `Bool` |
| `!e` | Operand `Bool` | `Bool` |
| `let x = e;` | `e` has type `T` | Binds `x` with type `T` |
| `x = e;` | Existing `x` and `e` have the same type | Updates `x` |
| `print(e);` | `e` has type `U8` | Emits the value |
| `if (c)`, `while (c)` | `c` has type `Bool` | Controls execution |
| `return;` | | Halts execution |

The program consists of one parameterless `func main()`. A bare `return;`
lowers directly to `HLT`. Falling through the end of `main` also halts via an
appended `HLT`.

A `let` binding is scoped to its enclosing block and becomes visible after
its initializer completes. Same-block redeclaration is an error. A nested
block may shadow an outer binding. The initializer can read the outer
binding before the new one becomes visible. A self-reference without an
outer binding is an unresolved name.

Parse `print(e);` directly into a `PrintStmt` AST node. The statement has no
symbol entry, `DefKey`, or RAM slot of its own. Code generation evaluates
`e` into A and emits `OUT`.

### Example

```text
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

## Target machine

The target architecture and microcode are based on
[Dominik Kuenkele's 8-bit breadboard computer](https://gitlab.dominik-kuenkele.de/Dominik/8bit-breadboard).

The SAP-1 target is an 8-bit accumulator CPU with a shared bus and 16 bytes
of shared code and data RAM at addresses `0x0`–`0xF`. Each instruction and
each data variable or constant occupies one byte.

| Register | Signals | Role |
|---|---|---|
| A | AI, AO | Accumulator, ALU left operand, and source for output |
| B | BI, BO | ALU right operand |
| MAR | MI | Memory address |
| IR | II, IO | 4-bit opcode and 4-bit address or immediate |
| PC | CO, CE, J | Program counter |
| OUT | OI | Write-only 8-bit output register |
| Flags | SO | Carry (C) and zero (Z), latched by ADD and SUB |

The 3-bit step counter provides eight slots per opcode (`N_STEPS = 8`).
Fetch uses two slots (`N_FETCH = 2`).

| Step | Control signals | Effect |
|---|---|---|
| 0 | `MI\|CO` | Load PC into MAR |
| 1 | `RO\|II\|CE` | Load the instruction into IR and increment PC |

Execution uses steps 2–4 (`N_INSTR = 3`). Steps 5–7 have a control word of
`0x0000`.

### EEPROM addressing and control word

The 16-bit control word is active-high and split across two 8-bit EEPROMs.

| EEPROM address bits | Meaning |
|---|---|
| A0–A2 | Step counter |
| A3–A6 | Opcode |
| A7 | Carry flag (C) |
| A8–A10 | Unused, tied to ground |
| A11 | Byte select, 0 for high byte (left), 1 for low byte (right) |
| A12 | Zero flag (Z) |

| Bit | Signal | Effect |
|---|---|---|
| 15 | HLT | Halt clock |
| 14 | MI | MAR in |
| 13 | RO | RAM out |
| 12 | RI | RAM in |
| 11 | AI | A in |
| 10 | AO | A out |
| 9 | II | IR in |
| 8 | IO | IR operand out |
| 7 | OI | Output register in |
| 6 | BI | B in |
| 5 | BO | B out |
| 4 | SU | ALU subtract mode |
| 3 | SO | ALU result out and latch C and Z |
| 2 | J | PC in |
| 1 | CO | PC out |
| 0 | CE | Increment PC |

### Instruction set

| Opcode | Mnemonic | Operand | Steps 2, 3, 4 | Effect |
|---|---|---|---|---|
| `0000` | NOP | — | `0`, `0`, `0` | No operation |
| `0001` | LAM | Address | `MI\|IO`, `RO\|AI`, `0` | A = RAM[addr] |
| `0010` | LAI | Immediate | `IO\|AI`, `0`, `0` | A = imm |
| `0011` | LBM | Address | `MI\|IO`, `RO\|BI`, `0` | B = RAM[addr] |
| `0100` | LBI | Immediate | `IO\|BI`, `0`, `0` | B = imm |
| `0101` | ADD | Address | `MI\|IO`, `RO\|BI`, `AI\|SO` | B = RAM[addr], A = (A + B) modulo 256, update C and Z |
| `0110` | SUB | Address | `MI\|IO`, `RO\|BI`, `AI\|SO\|SU` | B = RAM[addr], A = (A − B) modulo 256, update C and Z |
| `0111` | STA | Address | `MI\|IO`, `RI\|AO`, `0` | RAM[addr] = A |
| `1000` | STB | Address | `MI\|IO`, `RI\|BO`, `0` | RAM[addr] = B |
| `1001` | JZ | Address | `IO\|J` if Z is set, otherwise `0`; then `0`, `0` | PC = addr if Z is set |
| `1010` | JC | Address | `IO\|J` if C is set, otherwise `0`; then `0`, `0` | PC = addr if C is set |
| `1011` | JMP | Address | `IO\|J`, `0`, `0` | PC = addr |
| `1100` | NOP | — | `0`, `0`, `0` | Unused opcode, no operation |
| `1101` | NOP | — | `0`, `0`, `0` | Unused opcode, no operation |
| `1110` | OUT | — | `AO\|OI`, `0`, `0` | OUT = A |
| `1111` | HLT | — | `HLT`, `0`, `0` | Halt execution |

The prototype assumes C is set when there is no borrow, as with the raw
carry-out of `A + ~B + 1`. Unsigned `A < B` therefore takes the carry-clear
path after subtraction. If the latched bit indicates borrow, the compiler's
unsigned comparison must take the carry-set path. A hardware check with
`0 - 1` and `1 - 0` distinguishes the conventions.

### Backend constraints and hardware fit

- Variables use fixed RAM slots or registers A/B. The instruction set has
  no stack, call/return instructions, or indirect addressing.
- ADD and SUB fetch the right operand from RAM. An immediate or a value
  already in B cannot serve as the encoded right operand.
- Only ADD and SUB update C and Z. Loads preserve the flags. Lower a flag
  comparison with an arithmetic operation immediately before its JZ or JC.
- The target has no JNZ or JNC. Use a conditional jump followed by an
  unconditional jump to express a branch on a clear flag.

The hardware fit check requires all of the following.

- `len(Insts) + len(Data) <= 16`.
- Every encoded operand and jump target fits in four bits (`0x0`–`0xF`).
- Code and data occupy disjoint addresses, and jump targets point to code.
- Every instruction uses one of the defined opcodes.
- The instruction segment ends in HLT or JMP so execution cannot fall
  through into data.
