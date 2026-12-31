//go:build gosetta

// Package gosetta defines the public API for compiler stage specifications.
//
// The gosetta command reads specs and never runs them. The functions of this
// package only have types and documentation, and panic when called.
package gosetta

// internal/generator holds a counterpart with the same name for each function.
const notRun = "gosetta specs are read, not run"

// treeSpec is a spec that provides a tree.
type treeSpec interface{ treeSpec() }

// indexProducer is a pass that publishes an index.
type indexProducer interface{ indexProducer() }

// pipelineStep is a pass or a nested pipeline.
type pipelineStep interface{ pipelineStep() }

// compilerBinding is a value with compiler types.
type compilerBinding interface{ compilerBinding() }

// PipelineFactories provides factories for pipeline specs.
type PipelineFactories struct{}

// Pipelines groups factories for pipeline specs.
func Pipelines() PipelineFactories { panic(notRun) }

// SyntaxFactories provides factories for lexer and grammar specs.
type SyntaxFactories struct{}

// Syntax groups factories for lexer and grammar specs.
func Syntax() SyntaxFactories { panic(notRun) }

// GraphFactories provides factories for graph schemas, projections, and analyses.
type GraphFactories struct{}

// Graphs groups factories for graph schemas, projections, and analyses.
func Graphs() GraphFactories { panic(notRun) }

// AttributeFactories provides factories for attribute trees and passes.
type AttributeFactories struct{}

// Attributes groups factories for attribute trees and passes.
func Attributes() AttributeFactories { panic(notRun) }

// PassFactories provides factories for definition, validation, and transform passes.
type PassFactories struct{}

// Passes groups factories for definition, validation, and transform passes.
func Passes() PassFactories { panic(notRun) }

// IRFactories provides factories for IR schemas and lowering passes.
type IRFactories struct{}

// IR groups factories for IR schemas and lowering passes.
func IR() IRFactories { panic(notRun) }
