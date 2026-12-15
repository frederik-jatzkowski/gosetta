import examples.stack_machine_compiler.internal.syntax.syntax

namespace GoLean.«github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/syntax»

@[simp] theorem AddExpr.left_smaller (node : AddExpr) :
    sizeOf node.«field:Left» < 1 + sizeOf node := by
  have := AddExpr.«field_size:Left» node
  omega

@[simp] theorem AddExpr.right_smaller (node : AddExpr) :
    sizeOf node.«field:Right» < 1 + sizeOf node := by
  have := AddExpr.«field_size:Right» node
  omega

@[simp] theorem SubExpr.left_smaller (node : SubExpr) :
    sizeOf node.«field:Left» < 1 + sizeOf node := by
  have := SubExpr.«field_size:Left» node
  omega

@[simp] theorem SubExpr.right_smaller (node : SubExpr) :
    sizeOf node.«field:Right» < 1 + sizeOf node := by
  have := SubExpr.«field_size:Right» node
  omega

@[simp] theorem EqExpr.left_smaller (node : EqExpr) :
    sizeOf node.«field:Left» < 1 + sizeOf node := by
  have := EqExpr.«field_size:Left» node
  omega

@[simp] theorem EqExpr.right_smaller (node : EqExpr) :
    sizeOf node.«field:Right» < 1 + sizeOf node := by
  have := EqExpr.«field_size:Right» node
  omega

@[simp] theorem LtExpr.left_smaller (node : LtExpr) :
    sizeOf node.«field:Left» < 1 + sizeOf node := by
  have := LtExpr.«field_size:Left» node
  omega

@[simp] theorem LtExpr.right_smaller (node : LtExpr) :
    sizeOf node.«field:Right» < 1 + sizeOf node := by
  have := LtExpr.«field_size:Right» node
  omega

@[simp] theorem AndExpr.left_smaller (node : AndExpr) :
    sizeOf node.«field:Left» < 1 + sizeOf node := by
  have := AndExpr.«field_size:Left» node
  omega

@[simp] theorem AndExpr.right_smaller (node : AndExpr) :
    sizeOf node.«field:Right» < 1 + sizeOf node := by
  have := AndExpr.«field_size:Right» node
  omega

@[simp] theorem NotExpr.operand_smaller (node : NotExpr) :
    sizeOf node.«field:Operand» < 1 + sizeOf node := by
  have := NotExpr.«field_size:Operand» node
  omega

end GoLean.«github.com/frederik-jatzkowski/gosetta/examples/stack_machine_compiler/internal/syntax»
