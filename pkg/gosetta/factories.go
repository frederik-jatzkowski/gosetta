//go:build gosetta

package gosetta

// PipelineFactories provides factories for pipeline specs.
type PipelineFactories struct{}

// Pipelines groups factories for pipeline specs.
func Pipelines() PipelineFactories { return PipelineFactories{} }

// SyntaxFactories provides factories for lexer and grammar specs.
type SyntaxFactories struct{}

// Syntax groups factories for lexer and grammar specs.
func Syntax() SyntaxFactories { return SyntaxFactories{} }

// GraphFactories provides factories for graph schemas, projections, and analyses.
type GraphFactories struct{}

// Graphs groups factories for graph schemas, projections, and analyses.
func Graphs() GraphFactories { return GraphFactories{} }

// AttributeFactories provides factories for attribute trees and passes.
type AttributeFactories struct{}

// Attributes groups factories for attribute trees and passes.
func Attributes() AttributeFactories { return AttributeFactories{} }

// PassFactories provides factories for definition, validation, and transform passes.
type PassFactories struct{}

// Passes groups factories for definition, validation, and transform passes.
func Passes() PassFactories { return PassFactories{} }

// IRFactories provides factories for IR schemas and lowering passes.
type IRFactories struct{}

// IR groups factories for IR schemas and lowering passes.
func IR() IRFactories { return IRFactories{} }
