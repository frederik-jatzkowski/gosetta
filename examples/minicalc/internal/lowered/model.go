//golean:verify:import examples.minicalc.internal.validation.Termination
//golean:verify lowerIntegerLiteral : ∀ value typ suffix,
//golean:verify+ «lowerExpr» (_root_.GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/inferred».Expr.IntLit (_root_.GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/inferred».IntLit.mk value typ)) suffix «EmptyContext».mk
//golean:verify+ = Except.ok (_root_.GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/ir».Op.Push (_root_.GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/ir».Push.mk value) :: suffix)
package lowered
