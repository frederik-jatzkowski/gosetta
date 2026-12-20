import examples.minicalc.internal.optir.optir

namespace GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/optir»

@[simp] theorem Plus.projection_left_smaller (node : Plus) :
    sizeOf node.«field:Left» < 1 + sizeOf node := by
  have := Plus.«field_size:Left» node
  omega

@[simp] theorem Plus.projection_right_smaller (node : Plus) :
    sizeOf node.«field:Right» < 1 + sizeOf node := by
  have := Plus.«field_size:Right» node
  omega

@[simp] theorem Times.projection_left_smaller (node : Times) :
    sizeOf node.«field:Left» < 1 + sizeOf node := by
  have := Times.«field_size:Left» node
  omega

@[simp] theorem Times.projection_right_smaller (node : Times) :
    sizeOf node.«field:Right» < 1 + sizeOf node := by
  have := Times.«field_size:Right» node
  omega

end GoLean.«github.com/frederik-jatzkowski/gosetta/examples/minicalc/internal/optir»
