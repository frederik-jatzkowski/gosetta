// Package gosetta bundles assets for the Gosetta CLI.
package gosetta

import "embed"

// Skills contains the project skill and its supporting references.
//
//go:embed .agents/skills/gosetta
var Skills embed.FS
