import examples.minicalc.internal.inferred.model.inferredmodel

namespace GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/inferred/model»

@[simp] theorem AddExpr.projection_left_smaller (node : AddExpr) :
    sizeOf node.«field:Left» < 1 + sizeOf node := by
  have := AddExpr.«field_size:Left» node
  omega

@[simp] theorem AddExpr.projection_right_smaller (node : AddExpr) :
    sizeOf node.«field:Right» < 1 + sizeOf node := by
  have := AddExpr.«field_size:Right» node
  omega

@[simp] theorem MulExpr.projection_left_smaller (node : MulExpr) :
    sizeOf node.«field:Left» < 1 + sizeOf node := by
  have := MulExpr.«field_size:Left» node
  omega

@[simp] theorem MulExpr.projection_right_smaller (node : MulExpr) :
    sizeOf node.«field:Right» < 1 + sizeOf node := by
  have := MulExpr.«field_size:Right» node
  omega

@[simp] theorem GroupExpr.projection_inner_smaller (node : GroupExpr) :
    sizeOf node.«field:Inner» < 1 + sizeOf node := by
  have := GroupExpr.«field_size:Inner» node
  omega

end GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/inferred/model»
