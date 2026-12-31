package build

import "github.com/frederik-jatzkowski/go-lean/pkg/lean"

type Settings struct {
	DisableStaticOperands              bool
	DisableConstantExpressionFolding   bool
	DisableStaticInitializerPromotion  bool
	DisableRedundantStoreElimination   bool
	DisableDeadStoreElimination        bool
	DisableBranchCompaction            bool
	OptimizationLevel                  uint
	DisableCopyPropagation             bool
	DisableCompareBranchFusion         bool
	DisableEdgeTransferOptimization    bool
	DisableSlotAllocation              bool
	DisableAccumulatorOptimization     bool
	DisableDeadAccumulatorElimination  bool
	DisableConstantBranchFolding       bool
	DisableUnreachableBlockElimination bool
}

//golean:export
func (s Settings) ShouldAllocateSlots() bool {
	return s.OptimizationLevel >= 1 && !s.DisableSlotAllocation
}

//golean:export
func (s Settings) ShouldFuseCompareBranches() bool {
	return s.OptimizationLevel >= 1 && !s.DisableCompareBranchFusion
}

//golean:export
func (s Settings) ShouldOptimizeEdgeTransfers() bool {
	return s.OptimizationLevel >= 1 && !s.DisableEdgeTransferOptimization
}

//golean:export
func (s Settings) ShouldPropagateCopies() bool {
	return s.OptimizationLevel >= 1 && !s.DisableCopyPropagation
}

//golean:export
func (s Settings) ShouldFoldConstantBranches() bool {
	return s.OptimizationLevel >= 1 && !s.DisableConstantBranchFolding
}

//golean:export
func (s Settings) ShouldEliminateUnreachableBlocks() bool {
	return s.OptimizationLevel >= 1 && !s.DisableUnreachableBlockElimination
}

// ShouldCheckSSA reports whether every block is reachable after optimization.
// Branch folding can leave unreachable blocks until a cleanup pass runs.
//
//golean:export
func (s Settings) ShouldCheckSSA() bool {
	return !s.ShouldFoldConstantBranches() || s.ShouldEliminateUnreachableBlocks()
}

//golean:export
func (s Settings) MaxOptimizationIterations() uint {
	if s.OptimizationLevel == 0 {
		return 0
	}
	if s.OptimizationLevel == 1 {
		return 1
	}
	return 6
}

type SourceSpan struct {
	Path  string
	Start uint
	End   uint
}

type Diagnostic struct {
	Stage   string
	Code    string
	Message string
	Span    lean.Option[SourceSpan]
}

type Diagnostics = lean.List[Diagnostic]

//golean:export
func NewDiagnostic(stage, code, message string, span lean.Option[SourceSpan]) Diagnostic {
	return Diagnostic{Stage: stage, Code: code, Message: message, Span: span}
}

//golean:export
func (s Settings) ShouldOptimizeAccumulator() bool {
	return s.OptimizationLevel >= 1 && !s.DisableAccumulatorOptimization
}

//golean:export
func (s Settings) ShouldEliminateDeadAccumulatorWrites() bool {
	return s.OptimizationLevel >= 1 && !s.DisableDeadAccumulatorElimination
}

//golean:export
func (s Settings) ShouldCompactBranches() bool {
	return s.OptimizationLevel >= 1 && !s.DisableBranchCompaction
}

//golean:export
func (s Settings) ShouldEliminateDeadStores() bool {
	return s.OptimizationLevel >= 1 && !s.DisableDeadStoreElimination
}

//golean:export
func (s Settings) ShouldEliminateRedundantStores() bool {
	return s.OptimizationLevel >= 1 && !s.DisableRedundantStoreElimination
}

//golean:export
func (s Settings) ShouldPromoteStaticInitializers() bool {
	return s.OptimizationLevel >= 1 && !s.DisableStaticInitializerPromotion
}

//golean:export
func (s Settings) ShouldFoldConstantExpressions() bool {
	return s.OptimizationLevel >= 1 && !s.DisableConstantExpressionFolding
}

//golean:export
func (s Settings) ShouldUseStaticOperands() bool {
	return s.OptimizationLevel >= 1 && !s.DisableStaticOperands
}

//golean:export
func (s Settings) ShouldReallocateStaticOperandSlots() bool {
	return s.ShouldUseStaticOperands() && s.ShouldAllocateSlots()
}
