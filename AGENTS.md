# Gosetta contributor instructions

## Gosetta skill maintenance

- Keep the [Gosetta skill](.agents/skills/gosetta/SKILL.md), its [spec API reference](.agents/skills/gosetta/references/spec-api.md), and the [Lean add-on](.agents/skills/gosetta-lean/SKILL.md) up to date with every project change. The Gosetta skill must work for projects without Lean, so put everything about Lean into the add-on. It should still encourage helpers that go-lean can model, as a preference. Review them when making a change and update any affected guidance, examples, or API details in the same change.

## Pre-v1 compatibility

- Prefer the simplest coherent design for v1. Propose breaking changes when they improve the API, spec eDSL, or generated code. Add compatibility flags, shims, or parallel call patterns only when a human engineer explicitly requests them.
- Obtain explicit confirmation from a human engineer before implementing any breaking change, even before v1. Show what breaks and how affected callers or specs would change.

## Public API and spec eDSL approval

- Obtain explicit approval from a human engineer before implementing any addition, removal, or change to the public API of `pkg/gosetta`. This includes changes to signatures, required call patterns, and observable behavior.
- Obtain explicit approval for the complete affected spec eDSL surface. Show the proposed signatures and representative Go spec snippets that cover every new or changed call pattern. Approval for a goal or implementation plan alone does not approve unspecified eDSL details.
- If implementation requires any deviation from the approved eDSL, stop and ask the human engineer for direction before continuing implementation. Explain which part of the approved design is blocked, why it is blocked, and what API change would resolve it. Wait for explicit approval of the revised surface.

## Spec eDSL design

- Keep specs readable and the public surface small. Prefer established Go conventions and a consistent calling convention across related builders.
- Give each spec eDSL feature or method one rule a reader needs to learn. Apply it consistently to every supported form. Avoid special cases based on which function is passed or how it was declared.
- Prefer concrete types, typed selectors, and generic constraints. Use `any` only where a stricter signature cannot express the supported use cases. Keep that use narrow and validate it at the boundary with a clear diagnostic.

- Expose spec construction through package-level `New…Factory` functions. Put symbolic references, dependency handles, and rule constructors on factory receivers. Use typed receivers and inferable method parameters where they make the spec easier to read.
- Express hierarchical structure through nested arguments. Group separate parts of a spec into named blocks such as `Productions` and `Precedence`. Use a fluent modifier such as `IndexBy` for an option on a single rule.
- In public eDSL proposals, show representative calls with both inferred and explicit type arguments where applicable.
