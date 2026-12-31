// Package gosetta bundles assets for the Gosetta CLI.
package gosetta

import "embed"

// Skills contains the Gosetta skill with its references and the add-on for Lean.
//
//go:embed .agents/skills/gosetta .agents/skills/gosetta-lean
var Skills embed.FS
