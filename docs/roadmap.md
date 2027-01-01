# Roadmap

Gosetta covers the path from source text to target code in four compilers:

- [MiniCalc](minicalc.md), the baseline
- the [stack-machine compiler](stack-machine-compiler.md), with a proven constant folder
- the [SAP-1 compiler](sap1-compiler.md), with SSA and machine optimization
- the HVIL compiler of [Havel](https://github.com/frederik-jatzkowski/havel), which is
  developed in its own repository. It has several namespaces and a typed IR, allocates
  registers and generates bytecode.

These directions describe proposed work beyond them. Changes to the spec API are
designed and approved one by one.

| Direction | Next milestone |
| --- | --- |
| Reproducible setup | Exercise generation, tests, and verification from a clean checkout in CI. At the moment, CI only builds the documentation. |
| Namespaces | Support several namespaces in one definition pass. Today, each needs its own definition pass, analysis pipeline, and attribute pass. |
| Independent analyses | Let several analyses of one group read the same tree, so that they don't need a pipeline each. |
| Attributes of variable length | Allow lists as attributes, for example for the registers that a call saves. Today, this needs a lowering to another IR. |
| Several errors per compilation | Recover from syntax errors, and let name resolution and lowering report more than the first error. |
| Broader verification | Use the assumed laws of parsers, graphs, and analyses to prove properties of whole compilers. Then assess what it takes to verify these laws. |

The [limitations](limitations.md) describe what the prototype cannot do yet.
