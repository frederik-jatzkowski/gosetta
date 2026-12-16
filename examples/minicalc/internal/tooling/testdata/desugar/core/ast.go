package core

import "github.com/frederik-jatzkowski/go-lean/pkg/lean"

type Expr struct{ Payload any }
type Value struct{ Value int64 }

func (n Value) UseValue() int64 { return n.Value }

type Not struct{ Value Expr }
type If struct{ Condition, Body, Otherwise Expr }
type Empty struct{}

func MakeValue(value int64) Expr                  { return Expr{Value{value}} }
func MakeNot(value Expr) Expr                     { return Expr{Not{value}} }
func MakeIf(condition, body, otherwise Expr) Expr { return Expr{If{condition, body, otherwise}} }
func MakeEmpty() Expr                             { return Expr{Empty{}} }

type Block struct{ Items lean.List[Expr] }

func MakeBlock(items lean.List[Expr]) Expr { return Expr{Block{items}} }
