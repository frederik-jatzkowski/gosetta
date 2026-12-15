import examples.minicalc.internal.syntax.syntax

namespace GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/syntax»

@[simp] theorem MoreStatements.tail_smaller (node : MoreStatements) :
    sizeOf node.«field:Tail» < 1 + sizeOf node := by
  have := MoreStatements.«field_size:Tail» node
  omega

@[simp] theorem AddExpr.left_smaller (node : AddExpr) :
    sizeOf node.«field:Left» < 1 + sizeOf node := by
  have := AddExpr.«field_size:Left» node
  omega

@[simp] theorem AddExpr.right_smaller (node : AddExpr) :
    sizeOf node.«field:Right» < 1 + sizeOf node := by
  have := AddExpr.«field_size:Right» node
  omega

@[simp] theorem MulExpr.left_smaller (node : MulExpr) :
    sizeOf node.«field:Left» < 1 + sizeOf node := by
  have := MulExpr.«field_size:Left» node
  omega

@[simp] theorem MulExpr.right_smaller (node : MulExpr) :
    sizeOf node.«field:Right» < 1 + sizeOf node := by
  have := MulExpr.«field_size:Right» node
  omega

@[simp] theorem GroupExpr.inner_smaller (node : GroupExpr) :
    sizeOf node.«field:Inner» < 1 + sizeOf node := by
  have := GroupExpr.«field_size:Inner» node
  omega

@[simp] theorem SequenceStatements.first_smaller (node : SequenceStatements) :
    sizeOf node.«field:First» < 1 + sizeOf node := by
  have := SequenceStatements.«field_size:First» node
  omega

@[simp] theorem SequenceStatements.second_smaller (node : SequenceStatements) :
    sizeOf node.«field:Second» < 1 + sizeOf node := by
  have := SequenceStatements.«field_size:Second» node
  omega

@[simp] theorem Block.body_smaller (node : Block) :
    sizeOf node.«field:Body» < 1 + sizeOf node := by
  have := Block.«field_size:Body» node
  omega

@[simp] theorem IsolatedBlock.body_smaller (node : IsolatedBlock) :
    sizeOf node.«field:Body» < 1 + sizeOf node := by
  have := IsolatedBlock.«field_size:Body» node
  omega

end GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/syntax»
