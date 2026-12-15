# Roadmap

The [MiniCalc pipeline](minicalc.md) is the baseline. It compiles one file
from source through generated stack IR and executes that IR in a VM. These
directions describe proposed work beyond that example.

| Direction | Next milestone |
| --- | --- |
| Reproducible setup | Exercise generation and verification from a clean checkout in CI using the pinned tool dependencies. |
| Source diagnostics | Carry source spans from tokens into AST nodes and preserve them through analysis and lowering. Use those spans in CLI errors before exploring recovery and multiple diagnostics. |
| A second language | Exercise nested scopes, several declaration kinds, and a typed desugaring pass in a complete example. Use the resulting specs to refine the public API. |
| Transform Pass | Rewrite an AST or IR while keeping its existing types and schema. Let rules replace nodes with values of the same sort so several rewrites can run over one representation. Use constant folding as the first example. |
| Stateful lowering | Design explicit, typed lowering state for fresh temporaries and labels. Test evaluation order and single evaluation on a rewrite that requires both. |
| Broader verification | Work with go-lean on typed parser abstraction. Use it to state downstream properties over a parser contract, then assess what it would take to verify that contract. |

The [limitations](limitations.md) distinguish the working prototype from
these milestones.
